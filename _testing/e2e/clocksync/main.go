package main

import (
	"cmp"
	"encoding/binary"
	"encoding/csv"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Alia5/VIIPER/_testing/e2e/nanoclock"
	"github.com/alecthomas/kong"
)

const (
	requestSize     = 8
	replySize       = 24
	receivedOffset  = 8
	repliedOffset   = 16
	replyTimeout    = 250 * time.Millisecond
	maxUnanswered   = 10
	midpointDivisor = 2
)

type exchange struct {
	delay  int64
	offset int64
}

type measurement struct {
	time   int64
	offset int64
}

type serveCmd struct {
	Port int `default:"3250" help:"UDP port."`
}

func (c *serveCmd) Run() error {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{
		Port: c.Port,
	})
	if err != nil {
		return err
	}
	defer conn.Close() //nolint:errcheck
	fmt.Printf("clocksync: listening on %s\n", conn.LocalAddr())

	request := make([]byte, replySize)
	reply := make([]byte, replySize)
	for {
		n, remote, err := conn.ReadFromUDP(request)
		received := nanoclock.Now()
		if err != nil {
			return err
		}
		if n < requestSize {
			continue
		}
		copy(reply, request[:requestSize])
		binary.LittleEndian.PutUint64(reply[receivedOffset:], uint64(received))
		binary.LittleEndian.PutUint64(reply[repliedOffset:], uint64(nanoclock.Now()))
		_, err = conn.WriteToUDP(reply, remote)
		if err != nil {
			return err
		}
	}
}

type measureCmd struct {
	Host  string `arg:"" help:"Host running clocksync serve."`
	Port  int    `default:"3250" help:"UDP port."`
	Count int    `default:"2000" help:"Number of requests."`
	Best  int    `default:"100" help:"Number of fastest exchanges the offset is taken from."`
	Out   string `help:"Append the result line to this file."`
}

func (c *measureCmd) Run() error {
	conn, err := net.Dial("udp", net.JoinHostPort(c.Host, strconv.Itoa(c.Port)))
	if err != nil {
		return err
	}
	defer conn.Close() //nolint:errcheck

	start := nanoclock.Now()
	exchanges := make([]exchange, 0, c.Count)
	request := make([]byte, requestSize)
	reply := make([]byte, replySize)
requests:
	for sentCount := range c.Count {
		if sentCount == maxUnanswered && len(exchanges) == 0 {
			return errors.New("no replies")
		}
		sent := nanoclock.Now()
		binary.LittleEndian.PutUint64(request, uint64(sent))
		_, err = conn.Write(request)
		if err != nil {
			return err
		}
		err = conn.SetReadDeadline(time.Now().Add(replyTimeout))
		if err != nil {
			return err
		}
		for {
			n, err := conn.Read(reply)
			returned := nanoclock.Now()
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				continue requests
			}
			if err != nil {
				return err
			}
			if n < replySize || int64(binary.LittleEndian.Uint64(reply)) != sent {
				continue
			}
			received := int64(binary.LittleEndian.Uint64(reply[receivedOffset:]))
			replied := int64(binary.LittleEndian.Uint64(reply[repliedOffset:]))
			exchanges = append(exchanges, exchange{
				delay:  (returned - sent) - (replied - received),
				offset: ((received - sent) + (replied - returned)) / midpointDivisor,
			})
			continue requests
		}
	}
	if len(exchanges) == 0 {
		return errors.New("no replies")
	}

	slices.SortFunc(exchanges, func(a, b exchange) int {
		return cmp.Compare(a.delay, b.delay)
	})
	fastest := exchanges[:min(c.Best, len(exchanges))]
	offsets := make([]int64, len(fastest))
	for i, fast := range fastest {
		offsets[i] = fast.offset
	}
	slices.Sort(offsets)
	line := fmt.Sprintf("clocksync: time_ns=%d offset_ns=%d min_delay_ns=%d best_delay_ns=%d offset_spread_ns=%d replies=%d/%d",
		(start+nanoclock.Now())/midpointDivisor,
		offsets[len(offsets)/midpointDivisor],
		fastest[0].delay,
		fastest[len(fastest)-1].delay,
		offsets[len(offsets)-1]-offsets[0],
		len(exchanges), c.Count,
	)
	fmt.Println(line)
	if c.Out == "" {
		return nil
	}

	err = os.MkdirAll(filepath.Dir(c.Out), 0o755)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(c.Out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(file, line)
	if err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

type shiftCmd struct {
	In      string `arg:"" help:"CSV with timestamps on this host's clock."`
	Out     string `arg:"" help:"CSV with timestamps shifted onto the server's clock."`
	Results string `required:"" help:"File with the clocksync measure result lines from before and after the run."`
}

func (c *shiftCmd) Run() error {
	resultText, err := os.ReadFile(c.Results)
	if err != nil {
		return err
	}
	var results []measurement
	for line := range strings.Lines(string(resultText)) {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "clocksync:" {
			continue
		}
		var result measurement
		for _, field := range fields[1:] {
			key, value, _ := strings.Cut(field, "=")
			switch key {
			case "time_ns":
				result.time, err = strconv.ParseInt(value, 10, 64)
			case "offset_ns":
				result.offset, err = strconv.ParseInt(value, 10, 64)
			}
			if err != nil {
				return fmt.Errorf("malformed clocksync result field %s: %w", field, err)
			}
		}
		results = append(results, result)
	}
	if len(results) == 0 {
		return errors.New("no clocksync result lines")
	}
	first, last := results[0], results[len(results)-1]
	var drift float64
	if last.time != first.time {
		drift = float64(last.offset-first.offset) / float64(last.time-first.time)
	}

	in, err := os.Open(c.In)
	if err != nil {
		return err
	}
	rows, err := csv.NewReader(in).ReadAll()
	_ = in.Close()
	if err != nil {
		return err
	}
	for _, row := range rows[1:] {
		for column, name := range rows[0] {
			if !strings.HasSuffix(name, "_ns") {
				continue
			}
			t, err := strconv.ParseInt(row[column], 10, 64)
			if err != nil {
				return err
			}
			row[column] = strconv.FormatInt(t+first.offset+int64(drift*float64(t-first.time)), 10)
		}
	}

	err = os.MkdirAll(filepath.Dir(c.Out), 0o755)
	if err != nil {
		return err
	}
	out, err := os.Create(c.Out)
	if err != nil {
		return err
	}
	err = csv.NewWriter(out).WriteAll(rows)
	if err != nil {
		_ = out.Close()
		return err
	}
	fmt.Printf("clocksync: shifted %d rows, offset_ns=%d drift_ppm=%.2f\n", len(rows)-1, first.offset, drift*1_000_000)
	return out.Close()
}

type cli struct {
	Serve   serveCmd   `cmd:"" help:"Answer clock requests."`
	Measure measureCmd `cmd:"" help:"Measure how far a clocksync server's clock is ahead of this host's clock."`
	Shift   shiftCmd   `cmd:"" help:"Shift the *_ns columns of a CSV from this host's clock onto the server's clock."`
}

func main() {
	var c cli
	ctx := kong.Parse(&c, kong.Description("NTP-style clock offset measurement over UDP, for benchmarks that span two hosts."))
	ctx.FatalIfErrorf(ctx.Run())
}
