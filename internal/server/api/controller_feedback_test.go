package api_test

import (
	"context"
	"encoding"
	"encoding/binary"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	viiperTesting "github.com/Alia5/VIIPER/_testing"
	"github.com/Alia5/VIIPER/device/dualsense"
	dualsensefull "github.com/Alia5/VIIPER/device/dualsense/full"
	"github.com/Alia5/VIIPER/device/dualshock4"
	"github.com/Alia5/VIIPER/device/ns2pro"
	"github.com/Alia5/VIIPER/device/xbox360"
	"github.com/Alia5/VIIPER/internal/server/api"
	"github.com/Alia5/VIIPER/usb"
	"github.com/Alia5/VIIPER/usbip"
	"github.com/Alia5/VIIPER/virtualbus"
	"github.com/stretchr/testify/require"
)

type feedbackPacket struct {
	output []byte
	wire   []byte
}

type feedbackCase struct {
	deviceType string
	inputEP    uint32
	outputEP   uint32
	input      []byte
	inputSize  uint32
	markerAt   int
	marker     []byte
	packets    []feedbackPacket
}

func mustMarshal(t *testing.T, report encoding.BinaryMarshaler) []byte {
	t.Helper()
	data, err := report.MarshalBinary()
	require.NoError(t, err)
	return data
}

func TestStalledFeedbackReaderDoesNotBlockInput(t *testing.T) {
	rumble := feedbackPacket{[]byte{5, 1, 0, 0, 30, 50, 0, 0, 0, 0, 0}, []byte{1, 30, 50, 0, 0, 0, 0, 0}}
	stop := feedbackPacket{[]byte{5, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0}, []byte{1, 0, 0, 0, 0, 0, 0, 0}}
	lightbar := feedbackPacket{[]byte{5, 2, 0, 0, 0, 0, 11, 22, 33, 0, 0}, []byte{2, 0, 0, 11, 22, 33, 0, 0}}

	ds4Input := dualshock4.NewInputState()
	ds4Input.LX = 25
	ds4 := feedbackCase{
		deviceType: dualshock4.TypeName.Name,
		inputEP:    4, outputEP: 3, input: mustMarshal(t, ds4Input),
		inputSize: dualshock4.InputReportSize, markerAt: 1, marker: []byte{153},
	}
	t.Run("dualshock4/rumble first", func(t *testing.T) {
		ds4.packets = []feedbackPacket{rumble, stop, lightbar}
		checkInputWithUnreadFeedback(t, ds4)
	})
	t.Run("dualshock4/lightbar first", func(t *testing.T) {
		ds4.packets = []feedbackPacket{lightbar, rumble, stop}
		checkInputWithUnreadFeedback(t, ds4)
	})

	dsInput := dualsense.NewInputState()
	dsInput.LX = 25
	ds := feedbackCase{
		inputEP: 4, outputEP: 3, input: mustMarshal(t, dsInput),
		inputSize: dualsense.InputReportSize, markerAt: 1, marker: []byte{153},
	}
	for _, name := range []string{dualsense.TypeName.Name, dualsense.TypeNameEdge.Name, dualsensefull.TypeName.Name, dualsensefull.TypeNameEdge.Name} {
		t.Run(name, func(t *testing.T) {
			ds.deviceType = name
			ds.packets = nil
			for _, feedback := range []dualsense.OutputState{
				{UpdateFlags2: dualsense.UpdateFlag2Led, LedRed: 11, LedGreen: 22, LedBlue: 33},
				{UpdateFlags1: dualsense.UpdateFlag1Rumble, RumbleSmall: 30, RumbleLarge: 50},
				{UpdateFlags1: dualsense.UpdateFlag1Rumble},
			} {
				if name == dualsensefull.TypeName.Name || name == dualsensefull.TypeNameEdge.Name {
					full := dualsensefull.OutputState{OutputState: feedback}
					report := full.OutputReport()
					ds.packets = append(ds.packets, feedbackPacket{report[:], mustMarshal(t, &full)})
				} else {
					report := feedback.OutputReport()
					ds.packets = append(ds.packets, feedbackPacket{report[:], mustMarshal(t, &feedback)})
				}
			}
			checkInputWithUnreadFeedback(t, ds)
		})
	}

	t.Run("xbox360", func(t *testing.T) {
		state := xbox360.InputState{LX: 0x0523}
		checkInputWithUnreadFeedback(t, feedbackCase{
			deviceType: xbox360.TypeName.Name,
			inputEP:    1, outputEP: 1, input: mustMarshal(t, &state),
			inputSize: 20, markerAt: 6, marker: []byte{0x23, 0x05},
			packets: []feedbackPacket{
				{[]byte{0, 8, 0, 30, 50, 0, 0, 0}, []byte{30, 50}},
				{[]byte{0, 8, 0, 0, 0, 0, 0, 0}, []byte{0, 0}},
			},
		})
	})
	t.Run("ns2pro", func(t *testing.T) {
		state := ns2pro.NewInputState()
		state.LX = 0x0523
		test := feedbackCase{
			deviceType: ns2pro.TypeName.Name,
			inputEP:    1, outputEP: 1, input: mustMarshal(t, state),
			inputSize: ns2pro.InputReportSize, markerAt: 6, marker: []byte{0x23},
		}
		for _, amplitude := range []byte{0x20, 0x00} {
			feedback := ns2pro.OutputState{Flags: ns2pro.OutputFlagRumble}
			feedback.LeftRumble[0] = amplitude
			wire := mustMarshal(t, &feedback)
			report := make([]byte, ns2pro.OutputReportSize)
			report[0], report[1] = ns2pro.ReportIDOutput, amplitude
			test.packets = append(test.packets, feedbackPacket{report, wire})
		}
		checkInputWithUnreadFeedback(t, test)
	})
}

func checkInputWithUnreadFeedback(t *testing.T, test feedbackCase) {
	t.Helper()
	cfg := viiperTesting.TestServerConfig(t)
	cfg.Server.USBServerConfig.ReportBuffer = 16
	server := viiperTesting.NewTestServerWithConfig(t, cfg).UsbServer
	defer server.Close() //nolint:errcheck

	bus, err := virtualbus.NewWithBusID(1)
	require.NoError(t, err)
	defer bus.Close() //nolint:errcheck
	require.NoError(t, server.AddBus(bus))

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	dev, err := api.GetRegistration(test.deviceType).CreateDevice(ctx, nil)
	require.NoError(t, err)
	_, err = bus.Add(dev, cancel)
	require.NoError(t, err)

	client := viiperTesting.NewUsbIpClient(t, server.Addr())
	devices, err := client.ListDevices()
	require.NoError(t, err)
	require.Len(t, devices, 1)
	attached, err := client.AttachDevice(devices[0].BusID)
	require.NoError(t, err)
	host := attached.Conn
	defer host.Close() //nolint:errcheck
	if test.deviceType == ns2pro.TypeName.Name {
		selectProReport := []byte{0x03, 0x91, 0, 0x0a, 0, 4, 0, 0, ns2pro.ReportIDPro, 0, 0, 0}
		startReports := []byte{0x03, 0x91, 0, 0x0d, 0, 8, 0, 0, 1, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
		require.NoError(t, client.Submit(host, usbip.DirOut, ns2pro.EndpointBulkOut, selectProReport, nil))
		require.NoError(t, client.Submit(host, usbip.DirOut, ns2pro.EndpointBulkOut, startReports, nil))
	}

	// net.Pipe gives the feeder no receive buffer, so its feedback writes
	// remain blocked until the test explicitly reads them.
	feeder, stream := net.Pipe()
	streamDone := make(chan error, 1)
	go func() {
		streamDone <- api.DeviceStreamHandler(server)(stream, &dev, slog.Default())
	}()
	defer func() {
		_ = feeder.Close()
		select {
		case <-streamDone:
		case <-time.After(time.Second):
			t.Error("device stream did not close")
		}
	}()

	require.NoError(t, feeder.SetWriteDeadline(time.Now().Add(time.Second)))
	_, err = feeder.Write(test.input)
	require.NoError(t, err)
	// A second complete write confirms the first update was processed.
	_, err = feeder.Write(test.input)
	require.NoError(t, err)

	require.NoError(t, host.SetDeadline(time.Now().Add(750*time.Millisecond)))
	submit := func(seq, dir, ep, length uint32) {
		t.Helper()
		req := usbip.CmdSubmit{
			Basic:             usbip.HeaderBasic{Command: usbip.CmdSubmitCode, Seqnum: seq, Dir: dir, Ep: ep},
			TransferBufferLen: length,
		}
		require.NoError(t, req.Write(host))
	}
	// Queue an input request behind the outputs while the feeder leaves them unread.
	for i, packet := range test.packets {
		submit(uint32(i+1), usbip.DirOut, test.outputEP, uint32(len(packet.output)))
		_, err = host.Write(packet.output)
		require.NoError(t, err)
	}
	inputSeq := uint32(len(test.packets) + 1)
	submit(inputSeq, usbip.DirIn, test.inputEP, test.inputSize)
	for seq := uint32(1); seq <= inputSeq; seq++ {
		var reply usbip.RetSubmit
		require.NoError(t, binary.Read(host, binary.BigEndian, &reply),
			"USB/IP request %d stalled while feedback was unread", seq)
		require.EqualValues(t, usbip.RetSubmitCode, reply.Basic.Command)
		require.Equal(t, seq, reply.Basic.Seqnum)
		require.Zero(t, reply.Status)
		if seq == inputSeq {
			require.Equal(t, test.inputSize, reply.ActualLength)
			report := make([]byte, test.inputSize)
			_, err = io.ReadFull(host, report)
			require.NoError(t, err)
			require.Equal(t, test.marker, report[test.markerAt:test.markerAt+len(test.marker)])
		}
	}

	// The feeder receives all updates in order with the original flags.
	require.NoError(t, feeder.SetReadDeadline(time.Now().Add(time.Second)))
	for _, packet := range test.packets {
		feedback := make([]byte, len(packet.wire))
		_, err = io.ReadFull(feeder, feedback)
		require.NoError(t, err)
		require.Equal(t, packet.wire, feedback)
	}
}

// A permanently stalled reader must give up its device stream, even if the
// host stops sending output reports before the feedback queue can fill.
func TestStalledFeedbackReaderClosesStream(t *testing.T) {
	dev, err := dualshock4.New(t.Context(), nil)
	require.NoError(t, err)
	var registered usb.Device = dev

	feeder, stream := net.Pipe()
	streamDone := make(chan struct{})
	go func() {
		defer close(streamDone)
		_ = api.DeviceStreamHandler(nil)(stream, &registered, slog.Default())
	}()
	t.Cleanup(func() {
		_ = feeder.Close()
		select {
		case <-streamDone:
		case <-time.After(time.Second):
			t.Error("device stream did not close")
		}
	})

	input, err := dualshock4.NewInputState().MarshalBinary()
	require.NoError(t, err)
	require.NoError(t, feeder.SetWriteDeadline(time.Now().Add(time.Second)))
	_, err = feeder.Write(input)
	require.NoError(t, err)

	outputDone := make(chan struct{})
	go func() {
		defer close(outputDone)
		rumble := []byte{5, 1, 0, 0, 30, 50, 0, 0, 0, 0, 0}
		dev.HandleTransfer(t.Context(), 3, usbip.DirOut, rumble)
	}()
	select {
	case <-outputDone:
	case <-time.After(750 * time.Millisecond):
		t.Fatal("USB output waited for the unread feedback")
	}
	select {
	case <-streamDone:
	case <-time.After(3 * time.Second):
		t.Fatal("feedback write deadline did not close the stalled stream")
	}
}

func TestFeedbackWriterClosesWhenQueueFills(t *testing.T) {
	peer, stream := net.Pipe()
	defer peer.Close() //nolint:errcheck
	enqueue, stop := api.StartFeedbackWriter(t.Context(), stream, slog.Default())
	defer stop()
	require.NoError(t, peer.SetReadDeadline(time.Now().Add(2*time.Second)))

	accepted := make(chan struct{})
	go func() {
		defer close(accepted)
		for range 64 {
			enqueue([]byte{1})
		}
	}()
	select {
	case <-accepted:
	case <-time.After(time.Second):
		t.Fatal("a full feedback queue blocked the sender")
	}

	// Allow a write already in progress to finish, then expect the stream
	// to close without replaying the remaining queue.
	n, err := io.Copy(io.Discard, peer)
	require.NoError(t, err)
	require.LessOrEqual(t, n, int64(1))
}
