package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Alia5/VIIPER/_testing/e2e/nanoclock"
	"github.com/Alia5/VIIPER/device/dualsense"
	dualsensefull "github.com/Alia5/VIIPER/device/dualsense/full"
	"github.com/Alia5/VIIPER/viiperclient"
	"github.com/alecthomas/kong"
)

type submitSample struct {
	start int64
	end   int64
}

type feederCLI struct {
	Out         string        `arg:"" help:"Output CSV file."`
	Samples     int           `default:"10000" help:"Number of samples."`
	Gap         time.Duration `name:"gap" default:"1ms" help:"Time between two samples."`
	Host        string        `default:"localhost" help:"VIIPER API host."`
	Port        int           `default:"3242" help:"VIIPER API port."`
	Password    string        `help:"VIIPER API password."`
	ReportCount int           `default:"100" help:"Report progress every N samples."`
}

const minGap = 50 * time.Microsecond

func (c *feederCLI) Run() error {
	c.Gap = max(c.Gap, minGap)
	client := viiperclient.NewWithPassword(net.JoinHostPort(c.Host, strconv.Itoa(c.Port)), c.Password)
	bus, err := client.BusCreate(0)
	if err != nil {
		return err
	}
	stream, _, err := client.AddDeviceAndConnect(context.Background(), bus.BusID, dualsensefull.TypeName, nil)
	if err != nil {
		return err
	}

	slog.Info("ready, start the reader, then press Enter")
	_, err = fmt.Scanln()
	if err != nil {
		return err
	}

	samples := make([]submitSample, c.Samples)
	var state dualsense.InputState
	var nextStart int64
	for seq := range samples {
		var tag [4]byte
		binary.LittleEndian.PutUint32(tag[:], uint32(seq))
		state.LX, state.LY, state.RX, state.RY = int8(tag[0]), int8(tag[1]), int8(tag[2]), int8(tag[3])
		state.Buttons = 0
		if seq%2 == 0 {
			state.Buttons = dualsense.ButtonCross
		}

		for nanoclock.Now() < nextStart {
		}
		samples[seq].start = nanoclock.Now()
		err = stream.WriteBinary(&state)
		samples[seq].end = nanoclock.Now()
		nextStart = samples[seq].start + c.Gap.Nanoseconds()
		if err != nil {
			return err
		}

		if (seq+1)%c.ReportCount == 0 {
			slog.Info("progress", "samples", seq+1, "of", c.Samples)
		}
	}

	var csv strings.Builder
	csv.WriteString("seq,t0_ns,t0_end_ns\n")
	for seq, sample := range samples {
		fmt.Fprintf(&csv, "%d,%d,%d\n", seq, sample.start, sample.end)
	}

	err = os.MkdirAll(filepath.Dir(c.Out), 0o755)
	if err != nil {
		return err
	}
	err = os.WriteFile(c.Out, []byte(csv.String()), 0o644)
	if err != nil {
		return err
	}

	slog.Info("done", "file", c.Out)
	return nil
}

func main() {
	var cli feederCLI
	kong.Parse(&cli).FatalIfErrorf(cli.Run())
}
