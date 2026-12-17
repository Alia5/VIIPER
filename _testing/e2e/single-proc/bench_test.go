package singleproc_test

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alecthomas/kong"

	"github.com/Alia5/VIIPER/_testing/e2e/nanoclock"
	"github.com/Alia5/VIIPER/device/dualsense"
	dualsensefull "github.com/Alia5/VIIPER/device/dualsense/full"
	"github.com/Alia5/VIIPER/internal/cmd"
	"github.com/Alia5/VIIPER/internal/server/api"
	"github.com/Alia5/VIIPER/internal/server/api/handler"
	"github.com/Alia5/VIIPER/internal/server/usb"
	"github.com/Alia5/VIIPER/viiperclient"
)

var (
	outPath      = flag.String("out", "bench.csv", "Output CSV file.")
	gap          = flag.Duration("gap", time.Millisecond, "Time between two samples; 0 sends each sample right after the previous report arrived.")
	reportBuffer = flag.Int("report-buffer", 128, "Input reports the USB server buffers per endpoint until the host polls.")
)

func BenchmarkDualSenseE2E(b *testing.B) {
	if *gap > 0 {
		*gap = max(*gap, minGap)
	}

	var config cmd.Server
	_, err := kong.Must(&config).Parse([]string{
		"--usb.addr=localhost:0",
		"--api.addr=localhost:0",
	})
	if err != nil {
		b.Fatal(err)
	}
	config.USBServerConfig.ConnectionTimeout = config.ConnectionTimeout
	config.USBServerConfig.ReportBuffer = *reportBuffer
	config.APIServerConfig.ConnectionTimeout = config.ConnectionTimeout
	config.USBServerConfig.BusCleanupTimeout = config.APIServerConfig.DeviceHandlerConnectTimeout

	stamps := &usbipStamps{
		written: make(chan struct{}, 1),
		closed:  make(chan struct{}, 1),
	}
	usbListener, err := net.Listen("tcp", config.USBServerConfig.Addr)
	if err != nil {
		b.Fatal(err)
	}
	usbServer := usb.New(config.USBServerConfig, slog.Default(), nil)
	go usbServer.Serve(&usbipListener{
		Listener: usbListener,
		stamps:   stamps,
	})
	<-usbServer.Ready()
	defer usbServer.Close()

	apiServer := api.New(usbServer, config.APIServerConfig.Addr, config.APIServerConfig, slog.Default())
	apiServer.Router().Register("bus/create", handler.BusCreate(usbServer))
	apiServer.Router().Register("bus/{id}/add", handler.BusDeviceAdd(usbServer, apiServer))
	apiServer.Router().Register("bus/{id}/remove", handler.BusDeviceRemove(usbServer))
	apiServer.Router().RegisterStream("bus/{busId}/{deviceid}", api.DeviceStreamHandler(usbServer))
	err = apiServer.Start()
	if err != nil {
		b.Fatal(err)
	}
	defer apiServer.Close()

	client := viiperclient.New(apiServer.Addr())
	bus, err := client.BusCreate(0)
	if err != nil {
		b.Fatal(err)
	}
	stream, device, err := client.AddDeviceAndConnect(b.Context(), bus.BusID, dualsensefull.TypeName, nil)
	if err != nil {
		b.Fatal(err)
	}
	defer stream.Close()

	var dualsenseHID *os.File
	for range hidOpenAttempts {
		<-stamps.written
		dualsenseHID, err = openHID(dualsense.DefaultVID, dualsense.DefaultPIDDS)
		if err == nil {
			break
		}
	}
	if err != nil {
		b.Fatal(err)
	}
	report := make([]byte, dualsense.InputReportSize)
	previous := make([]byte, dualsense.InputReportSize)
	_, err = dualsenseHID.Read(previous)
	if err != nil {
		b.Fatal(err)
	}

	var reads []hidRead
	var lastTag atomic.Int64
	lastTag.Store(noTag)
	readerDone := make(chan error, 1)
	if *gap > 0 {
		go func() {
			for len(reads) == 0 || int64(reads[len(reads)-1].tag) != lastTag.Load() {
				read, changed, err := readReport(dualsenseHID, previous, report)
				if err != nil {
					readerDone <- err
					return
				}
				if changed {
					reads = append(reads, read)
				}
			}
			readerDone <- nil
		}()
	}

	var state dualsense.InputState
	var sends []submitSample
	var nextStart int64
	for b.Loop() {
		seq := len(sends)
		var tag [tagSize]byte
		binary.LittleEndian.PutUint32(tag[:], uint32(seq))
		state.LX, state.LY, state.RX, state.RY = int8(tag[0]), int8(tag[1]), int8(tag[2]), int8(tag[3])
		state.Buttons ^= dualsense.ButtonCross

		for nanoclock.Now() < nextStart {
		}
		t0 := nanoclock.Now()
		err = stream.WriteBinary(&state)
		t0End := nanoclock.Now()
		if err != nil {
			b.Fatal(err)
		}
		nextStart = t0 + gap.Nanoseconds()
		sends = append(sends, submitSample{
			start: t0,
			end:   t0End,
		})

		if *gap > 0 {
			continue
		}
		for {
			read, changed, err := readReport(dualsenseHID, previous, report)
			if err != nil {
				b.Fatal(err)
			}
			if changed {
				reads = append(reads, read)
				break
			}
		}
		if reads[len(reads)-1].tag != uint32(seq) {
			b.Fatalf("tag mismatch at sample %d", seq)
		}
	}
	lastTag.Store(int64(len(sends) - 1))
	if *gap > 0 {
		err = <-readerDone
		if err != nil {
			b.Fatal(err)
		}
	}
	err = dualsenseHID.Close()
	if err != nil {
		b.Fatal(err)
	}
	_, err = client.DeviceRemove(bus.BusID, device.DevID)
	if err != nil {
		b.Fatal(err)
	}
	<-stamps.closed

	serverOut := make([]serverStamp, len(sends))
	stamps.mtx.Lock()
	for _, stamp := range stamps.changed {
		if int(stamp.tag) < len(serverOut) {
			serverOut[stamp.tag] = stamp
		}
	}
	stamps.mtx.Unlock()

	var csv strings.Builder
	csv.WriteString("seq,t0_ns,t0_end_ns,usbip_write_start_ns,usbip_write_end_ns,tag,t1_ns\n")
	var e2eTotal, submitTotal, serverTotal, usbipWriteTotal, remainingTotal int64
	for _, read := range reads {
		send := sends[read.tag]
		written := serverOut[read.tag]
		fmt.Fprintf(&csv, "%d,%d,%d,%d,%d,%d,%d\n", read.tag, send.start, send.end, written.start, written.end, read.tag, read.t1)

		submitEnd := min(send.end, read.t1)
		serverEnd := min(max(written.start, submitEnd), read.t1)
		usbipWriteEnd := min(max(written.end, serverEnd), read.t1)
		e2eTotal += read.t1 - send.start
		submitTotal += submitEnd - send.start
		serverTotal += serverEnd - submitEnd
		usbipWriteTotal += usbipWriteEnd - serverEnd
		remainingTotal += read.t1 - usbipWriteEnd
	}

	delivered := float64(len(reads))
	b.ReportMetric(float64(e2eTotal)/delivered, "ns/op")
	b.ReportMetric(float64(submitTotal)/delivered, "1-submit-ns/op")
	b.ReportMetric(float64(serverTotal)/delivered, "2-server-ns/op")
	b.ReportMetric(float64(usbipWriteTotal)/delivered, "3-usbip-write-ns/op")
	b.ReportMetric(float64(remainingTotal)/delivered, "4-remaining-ns/op")
	b.ReportMetric(float64(len(sends)-len(reads)), "dropped")

	if *outPath == "" {
		return
	}
	err = os.MkdirAll(filepath.Dir(*outPath), 0o755)
	if err != nil {
		b.Fatal(err)
	}
	err = os.WriteFile(*outPath, []byte(csv.String()), 0o644)
	if err != nil {
		b.Fatal(err)
	}
}

const (
	minGap              = 50 * time.Microsecond
	hidOpenAttempts     = 1000
	noTag               = -1
	retSubmitHeaderSize = 0x30
	stickLXOffset       = 1
	tagSize             = 4
	stickCenters        = 0x80808080
	buttonsOffset       = 8
	buttonsEnd          = 11
)

type submitSample struct {
	start int64
	end   int64
}

type hidRead struct {
	tag uint32
	t1  int64
}

func readReport(dev *os.File, previous, report []byte) (hidRead, bool, error) {
	_, err := dev.Read(report)
	t1 := nanoclock.Now()
	if err != nil {
		return hidRead{}, false, err
	}
	if !stickOrButtonsChanged(previous, report) {
		return hidRead{}, false, nil
	}
	copy(previous, report)
	return hidRead{
		tag: binary.LittleEndian.Uint32(report[stickLXOffset:]) ^ stickCenters,
		t1:  t1,
	}, true, nil
}

func stickOrButtonsChanged(previous, report []byte) bool {
	stickChanged := !bytes.Equal(previous[stickLXOffset:stickLXOffset+tagSize], report[stickLXOffset:stickLXOffset+tagSize])
	buttonsChanged := !bytes.Equal(previous[buttonsOffset:buttonsEnd], report[buttonsOffset:buttonsEnd])
	return stickChanged || buttonsChanged
}

type serverStamp struct {
	tag   uint32
	start int64
	end   int64
}

type usbipStamps struct {
	written chan struct{}
	closed  chan struct{}
	mtx     sync.Mutex
	changed []serverStamp
}

type usbipListener struct {
	net.Listener
	stamps *usbipStamps
}

func (l *usbipListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return &usbipConn{
		TCPConn: conn.(*net.TCPConn),
		stamps:  l.stamps,
	}, nil
}

type usbipConn struct {
	*net.TCPConn
	stamps   *usbipStamps
	previous [dualsense.InputReportSize]byte
}

func (c *usbipConn) Write(p []byte) (int, error) {
	writeStart := nanoclock.Now()
	n, err := c.TCPConn.Write(p)
	writeTime := nanoclock.Now()

	if len(p) != retSubmitHeaderSize+dualsense.InputReportSize || p[retSubmitHeaderSize] != dualsense.ReportIDInput {
		return n, err
	}
	select {
	case c.stamps.written <- struct{}{}:
	default:
	}
	report := p[retSubmitHeaderSize:]
	if !stickOrButtonsChanged(c.previous[:], report) {
		return n, err
	}
	copy(c.previous[:], report)
	c.stamps.mtx.Lock()
	c.stamps.changed = append(c.stamps.changed, serverStamp{
		tag:   binary.LittleEndian.Uint32(report[stickLXOffset:]) ^ stickCenters,
		start: writeStart,
		end:   writeTime,
	})
	c.stamps.mtx.Unlock()
	return n, err
}

func (c *usbipConn) Close() error {
	err := c.TCPConn.Close()
	select {
	case c.stamps.closed <- struct{}{}:
	default:
	}
	return err
}
