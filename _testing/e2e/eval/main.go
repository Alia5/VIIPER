package main

import (
	"encoding/csv"
	"fmt"
	"image/color"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/alecthomas/kong"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
)

const plotColumns = 2

type latencyPart struct {
	name  string
	start string
	end   string
}

var parts = []latencyPart{
	{
		name: "submit",
		end:  "t0_end_ns",
	},
	{
		name: "server",
		end:  "server_out_ns",
	},
	{
		name:  "usbip write",
		start: "usbip_write_ns",
		end:   "server_out_ns",
	},
}

type latencySeries struct {
	name      string
	latencies []int64
	average   time.Duration
	median    time.Duration
	summary   string
}

type evalCLI struct {
	CSV    string `arg:"" help:"Samples CSV. Written from --feeder and --reader if given, read otherwise."`
	Plot   string `help:"Plot output file (png, svg or pdf)."`
	Feeder string `and:"merge" help:"Feeder CSV, merged with --reader into CSV."`
	Reader string `and:"merge" help:"Reader CSV, merged with --feeder into CSV."`
}

func addMarker(histogram *plot.Plot, label string, value time.Duration, lineColor color.Color) error {
	points := make(plotter.XYs, 2)
	points[0].X = float64(value) / float64(time.Microsecond)
	points[1].X = points[0].X
	points[1].Y = histogram.Y.Max

	line, err := plotter.NewLine(points)
	if err != nil {
		return err
	}
	line.Color = lineColor
	line.Width = vg.Millimeter

	histogram.Add(line)
	histogram.Legend.Add(fmt.Sprintf("%s %v", label, value), line)
	return nil
}

func plotLatencies(series latencySeries) (*plot.Plot, error) {
	microseconds := make(plotter.Values, len(series.latencies))
	for i, latency := range series.latencies {
		microseconds[i] = float64(latency) / float64(time.Microsecond)
	}
	outliers := len(microseconds) / 1000
	bars, err := plotter.NewHist(microseconds[outliers:len(microseconds)-outliers], 100)
	if err != nil {
		return nil, err
	}

	histogram := plot.New()
	histogram.Title.Text = series.summary
	histogram.X.Label.Text = series.name + " (µs, p0.1 to p99.9)"
	histogram.Y.Label.Text = "samples"
	histogram.Legend.Top = true
	histogram.Add(bars)

	err = addMarker(histogram, "avg", series.average, plotutil.Color(0))
	if err != nil {
		return nil, err
	}
	err = addMarker(histogram, "median", series.median, plotutil.Color(2))
	if err != nil {
		return nil, err
	}
	return histogram, nil
}

func (c *evalCLI) Run() error {
	if c.Feeder != "" {
		feederFile, err := os.Open(c.Feeder)
		if err != nil {
			return err
		}
		feederRows, err := csv.NewReader(feederFile).ReadAll()
		if err != nil {
			return err
		}
		readerFile, err := os.Open(c.Reader)
		if err != nil {
			return err
		}
		readerRows, err := csv.NewReader(readerFile).ReadAll()
		if err != nil {
			return err
		}
		tagColumn := slices.Index(readerRows[0], "tag")
		if tagColumn < 0 {
			return fmt.Errorf("missing column tag in %s", c.Reader)
		}
		feederSamples := feederRows[1:]
		merged := [][]string{slices.Concat(feederRows[0], readerRows[0])}
		for _, readerRow := range readerRows[1:] {
			seq, err := strconv.Atoi(readerRow[tagColumn])
			if err != nil {
				return err
			}
			if seq >= len(feederSamples) {
				return fmt.Errorf("tag %d beyond feeder samples", seq)
			}
			merged = append(merged, slices.Concat(feederSamples[seq], readerRow))
		}

		err = os.MkdirAll(filepath.Dir(c.CSV), 0o755)
		if err != nil {
			return err
		}
		mergedFile, err := os.Create(c.CSV)
		if err != nil {
			return err
		}
		err = csv.NewWriter(mergedFile).WriteAll(merged)
		if err != nil {
			return err
		}
	}

	file, err := os.Open(c.CSV)
	if err != nil {
		return err
	}
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return err
	}

	columns := make(map[string]int)
	for i, name := range rows[0] {
		columns[name] = i
	}
	for _, required := range strings.Fields("seq tag t0_ns t1_ns") {
		_, found := columns[required]
		if !found {
			return fmt.Errorf("missing column %s", required)
		}
	}

	series := make([]latencySeries, 1, len(parts)+2)
	series[0].name = "e2e"
	var presentParts []latencyPart
	for _, part := range parts {
		_, present := columns[part.end]
		if part.start != "" {
			_, present = columns[part.start]
		}
		if present {
			presentParts = append(presentParts, part)
			series = append(series, latencySeries{
				name: part.name,
			})
		}
	}
	series = append(series, latencySeries{
		name: "remaining",
	})

	var nextSeq int64
	var drops []int64
	for i := 1; i < len(rows); i++ {
		row := make([]int64, len(rows[i]))
		for column, field := range rows[i] {
			value, err := strconv.ParseInt(field, 10, 64)
			if err != nil {
				return err
			}
			row[column] = value
		}

		if uint8(row[columns["seq"]]) != uint8(row[columns["tag"]]) {
			return fmt.Errorf("tag mismatch at sample %d", i)
		}
		drops = append(drops, row[columns["seq"]]-nextSeq)
		nextSeq = row[columns["seq"]] + 1
		t0 := row[columns["t0_ns"]]
		t1 := row[columns["t1_ns"]]
		if t1 <= t0 {
			return fmt.Errorf("e2e not positive at sample %d", i)
		}
		series[0].latencies = append(series[0].latencies, t1-t0)

		partStart := t0
		for p, part := range presentParts {
			if part.start != "" {
				series[p+1].latencies = append(series[p+1].latencies, row[columns[part.end]]-row[columns[part.start]])
				continue
			}
			partEnd := min(max(row[columns[part.end]], partStart), t1)
			series[p+1].latencies = append(series[p+1].latencies, partEnd-partStart)
			partStart = partEnd
		}
		series[len(series)-1].latencies = append(series[len(series)-1].latencies, t1-partStart)
	}
	dropped := nextSeq - int64(len(drops))
	dropSummary := fmt.Sprintf("dropped %d out of %d; %.1f%%; max-consecutive: %d",
		dropped, nextSeq, float64(dropped)*100/float64(nextSeq), slices.Max(drops))
	slog.Info(dropSummary)

	for i := range series {
		latencies := series[i].latencies
		slices.Sort(latencies)
		var total int64
		for _, latency := range latencies {
			total += latency
		}
		percentile := func(p float64) time.Duration {
			return time.Duration(latencies[int(math.Ceil(p*float64(len(latencies))))-1])
		}

		series[i].average = time.Duration(total / int64(len(latencies))).Round(100 * time.Nanosecond)
		series[i].median = percentile(.5)
		series[i].summary = fmt.Sprintf("%s: n=%d avg=%v median=%v min=%v p90=%v p99=%v p99.9=%v max=%v",
			series[i].name, len(latencies), series[i].average, series[i].median, time.Duration(latencies[0]),
			percentile(.9), percentile(.99), percentile(.999), percentile(1))
		slog.Info(series[i].summary)
	}

	if c.Plot == "" {
		return nil
	}

	histograms := make([]*plot.Plot, 0, len(series)+1)
	for i := range series {
		histogram, err := plotLatencies(series[i])
		if err != nil {
			return err
		}
		histograms = append(histograms, histogram)
	}

	dropValues := make(plotter.Values, len(drops))
	for i, drop := range drops {
		dropValues[i] = float64(drop)
	}
	dropBars, err := plotter.NewHist(dropValues, int(slices.Max(drops)-slices.Min(drops))+1)
	if err != nil {
		return err
	}

	dropHistogram := plot.New()
	dropHistogram.Title.Text = dropSummary
	dropHistogram.X.Label.Text = "consecutive"
	dropHistogram.Y.Label.Text = "reports"
	dropHistogram.Add(dropBars)
	histograms = append(histograms, dropHistogram)

	plots := make([][]*plot.Plot, (len(histograms)+plotColumns-1)/plotColumns)
	for row := range plots {
		plots[row] = make([]*plot.Plot, plotColumns)
	}
	for i, histogram := range histograms {
		plots[i/plotColumns][i%plotColumns] = histogram
	}

	canvas, err := draw.NewFormattedCanvas(plotColumns*10*vg.Inch, vg.Length(len(plots))*5*vg.Inch, strings.TrimPrefix(filepath.Ext(c.Plot), "."))
	if err != nil {
		return err
	}
	tileCanvases := plot.Align(plots, draw.Tiles{
		Rows: len(plots),
		Cols: plotColumns,
		PadX: 5 * vg.Millimeter,
		PadY: 5 * vg.Millimeter,
	}, draw.New(canvas))
	for i := range histograms {
		plots[i/plotColumns][i%plotColumns].Draw(tileCanvases[i/plotColumns][i%plotColumns])
	}

	err = os.MkdirAll(filepath.Dir(c.Plot), 0o755)
	if err != nil {
		return err
	}
	plotFile, err := os.Create(c.Plot)
	if err != nil {
		return err
	}
	_, err = canvas.WriteTo(plotFile)
	if err != nil {
		return err
	}

	slog.Info("done", "plot", c.Plot)
	return nil
}

func main() {
	var cli evalCLI
	kong.Parse(&cli).FatalIfErrorf(cli.Run())
}
