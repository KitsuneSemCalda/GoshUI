package ui

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ"
)

// XY is a point of a ScatterChart.
type XY struct{ X, Y float64 }

// ScatterSeries is a group of points of a ScatterChart.
type ScatterSeries struct {
	Name   string
	Points []XY
}

// ScatterChartProps configures a ScatterChart. ID, Label, XLabel, YLabel and
// Series are required.
type ScatterChartProps struct {
	ID    string
	Label string
	// XLabel and YLabel name what each axis measures.
	XLabel, YLabel string
	// Series are the groups, up to six, with different names.
	Series []ScatterSeries
	// XFormat and YFormat write the values of each axis.
	XFormat, YFormat NumberFormat
	// Toggle turns the legend into buttons that hide and show each group.
	Toggle bool
	// Source is a URL that answers with the current chart.
	Source string
	// DataLabel opens the table of values. It defaults to "Data".
	DataLabel string
	// SeriesLabel heads the column of series names. It defaults to "Series".
	SeriesLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// marker draws the shape of a series around a point, so that groups are told
// apart without color: circle, square, triangle, diamond, cross and plus.
func marker(series int, x, y float64) string {
	const r = 1.4
	at := func(dx, dy float64) string { return coordinate(x+dx) + " " + coordinate(y+dy) }
	switch series {
	case 0:
		arc := " A" + coordinate(r) + " " + coordinate(r) + " 0 1 0 "
		return "M" + at(-r, 0) + arc + at(r, 0) + arc + at(-r, 0) + "Z"
	case 1:
		return "M" + at(-r, -r) + "L" + at(r, -r) + "L" + at(r, r) + "L" + at(-r, r) + "Z"
	case 2:
		return "M" + at(0, -r) + "L" + at(r, r) + "L" + at(-r, r) + "Z"
	case 3:
		return "M" + at(0, -r) + "L" + at(r, 0) + "L" + at(0, r) + "L" + at(-r, 0) + "Z"
	case 4:
		return "M" + at(-r, -r) + "L" + at(r, r) + "M" + at(r, -r) + "L" + at(-r, r)
	}
	return "M" + at(-r, 0) + "L" + at(r, 0) + "M" + at(0, -r) + "L" + at(0, r)
}

// extent widens the range of values so far, and fails on what cannot be drawn.
type extent struct{ low, high float64 }

func newExtent() extent { return extent{math.Inf(1), math.Inf(-1)} }

func (e *extent) add(value float64) bool {
	e.low, e.high = min(e.low, value), max(e.high, value)
	return finite(value)
}

// share places value between the ends, from 0 to 1. Equal ends put it halfway.
func (e extent) share(value float64) float64 {
	if e.high == e.low {
		return 0.5
	}
	return (value - e.low) / (e.high - e.low)
}

// seriesName requires each series to have a name of its own.
func seriesName(names map[string]bool, name string, i int) error {
	if strings.TrimSpace(name) == "" || names[name] {
		return fmt.Errorf("series %d needs its own Name", i)
	}
	names[name] = true
	return nil
}

// chartAttributes are those of the figure of a chart with a legend and a table.
func chartAttributes(own templ.Attributes, extra, base, id, source string, alpine bool) (templ.Attributes, error) {
	attrs := styled(own, extra, base)
	errs := []error{checkClass(own), checkID(id), refreshing(attrs, own, id, source)}
	if alpine || source != "" {
		errs = append(errs, checkReserved(own, "x-data"))
		attrs["x-data"] = "goshChart"
	}
	return attrs, errors.Join(errs...)
}

type scatterGroup struct {
	plotLine
	path string
}

type scatter struct {
	plot
	xLabel, yLabel, left, right string
	groups                      []scatterGroup
}

// ScatterChart draws points by two measures, each group with its own shape, with
// a legend and a table of every value. The axes go from the lowest value to the
// highest. With Toggle, the legend hides groups, which needs Alpine. With
// Source, HTMX replaces it with the answer every five seconds; answer without
// Source to stop.
func ScatterChart(props ScatterChartProps) templ.Component {
	attrs, err := chartAttributes(props.Attrs, props.Class, "gosh-plot", props.ID, props.Source, props.Toggle)
	errs := []error{err, checkLabel(props.Label)}
	view, err := buildScatter(props)
	errs = append(errs, err)
	return validated("ScatterChart", errors.Join(errs...), scatterChart(attrs, view))
}

func buildScatter(props ScatterChartProps) (scatter, error) {
	view := scatter{
		plot: plot{id: props.ID, label: props.Label, dataLabel: orDefault(props.DataLabel, "Data"),
			categoryLabel: orDefault(props.SeriesLabel, "Series"), toggle: props.Toggle},
		xLabel: props.XLabel, yLabel: props.YLabel,
	}
	if strings.TrimSpace(props.XLabel) == "" || strings.TrimSpace(props.YLabel) == "" {
		return view, errors.New("XLabel and YLabel are required to name the axes")
	}
	if len(props.Series) == 0 || len(props.Series) > maxSeries {
		return view, errors.New("a chart shows one to six Series")
	}
	xs, ys := newExtent(), newExtent()
	names := map[string]bool{}
	for i, series := range props.Series {
		if err := seriesName(names, series.Name, i); err != nil {
			return view, err
		}
		if len(series.Points) == 0 {
			return view, fmt.Errorf("series %d has no Points", i)
		}
		for _, point := range series.Points {
			if !xs.add(point.X) || !ys.add(point.Y) {
				return view, errors.New("values must be finite")
			}
		}
	}
	if !finite(xs.high-xs.low) || !finite(ys.high-ys.low) {
		return view, errors.New("the values are too far apart to draw")
	}
	view.left, view.right = FormatNumber(xs.low, props.XFormat), FormatNumber(xs.high, props.XFormat)
	view.top, view.bottom = FormatNumber(ys.high, props.YFormat), FormatNumber(ys.low, props.YFormat)
	for i, series := range props.Series {
		var path strings.Builder
		for _, point := range series.Points {
			path.WriteString(marker(i, 3+94*xs.share(point.X), 57-54*ys.share(point.Y)))
			view.rows = append(view.rows, plotRow{category: series.Name,
				values: []string{FormatNumber(point.X, props.XFormat), FormatNumber(point.Y, props.YFormat)}})
		}
		line := plotLine{
			number: strconv.Itoa(i + 1),
			name:   series.Name,
			class:  sliceClasses[i],
			marker: marker(i, 0, 0),
		}
		view.lines = append(view.lines, line)
		view.groups = append(view.groups, scatterGroup{line, path.String()})
	}
	return view, nil
}

// RadarChartProps configures a RadarChart. ID, Label, Categories and Series are
// required.
type RadarChartProps struct {
	ID    string
	Label string
	// Categories name the axes, from three to twelve, clockwise from the top.
	Categories []string
	// Series are the shapes, up to six, with different names. Their values are
	// not negative.
	Series []ChartSeries
	// Max is the value at the edge. It defaults to the largest value.
	Max float64
	// Format writes the values.
	Format NumberFormat
	// Toggle turns the legend into buttons that hide and show each shape.
	Toggle bool
	// Source is a URL that answers with the current chart.
	Source string
	// DataLabel opens the table of values. It defaults to "Data".
	DataLabel string
	// CategoryLabel heads the column of Categories. It defaults to "Category".
	CategoryLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

type radarAxis struct{ x, y, textX, textY, anchor, name string }

type radar struct {
	plot
	axes  []radarAxis
	rings []string
}

// radarRadius is that of the edge, in a drawing centered on zero.
const radarRadius = 40

// radarPoint is the place of value, from 0 to 1, on the axis i of count.
func radarPoint(i, count int, value float64) (float64, float64) {
	turn := 2 * math.Pi * float64(i) / float64(count)
	return radarRadius * value * math.Sin(turn), -radarRadius * value * math.Cos(turn)
}

func radarShape(values []float64) string {
	points := make([]string, len(values))
	for i, value := range values {
		x, y := radarPoint(i, len(values), value)
		points[i] = coordinate(x) + "," + coordinate(y)
	}
	return strings.Join(points, " ")
}

// shortName keeps the name of an axis inside the drawing. The table has it whole.
func shortName(name string) string {
	if utf8.RuneCountInString(name) <= 12 {
		return name
	}
	return string([]rune(name)[:11]) + "…"
}

// RadarChart compares series over several categories as shapes around a center,
// with a legend and a table of every value. With Toggle, the legend hides
// shapes, which needs Alpine. With Source, HTMX replaces it with the answer
// every five seconds; answer without Source to stop.
func RadarChart(props RadarChartProps) templ.Component {
	attrs, err := chartAttributes(props.Attrs, props.Class, "gosh-plot", props.ID, props.Source, props.Toggle)
	errs := []error{err, checkLabel(props.Label)}
	view, err := buildRadar(props)
	errs = append(errs, err)
	return validated("RadarChart", errors.Join(errs...), radarChart(attrs, view))
}

func buildRadar(props RadarChartProps) (radar, error) {
	view := radar{plot: plot{id: props.ID, label: props.Label, dataLabel: orDefault(props.DataLabel, "Data"),
		categoryLabel: orDefault(props.CategoryLabel, "Category"), toggle: props.Toggle}}
	count := len(props.Categories)
	if count < 3 || count > 12 {
		return view, errors.New("a radar has three to twelve Categories")
	}
	if len(props.Series) == 0 || len(props.Series) > maxSeries {
		return view, errors.New("a chart shows one to six Series")
	}
	if !finite(props.Max) || props.Max < 0 {
		return view, errors.New("Max must be finite and not negative")
	}
	largest := props.Max
	names := map[string]bool{}
	for i, series := range props.Series {
		if err := seriesName(names, series.Name, i); err != nil {
			return view, err
		}
		if len(series.Values) != count {
			return view, fmt.Errorf("series %d needs one value for each category", i)
		}
		for _, value := range series.Values {
			if !finite(value) || value < 0 || props.Max > 0 && value > props.Max {
				return view, errors.New("values must be finite, from zero to Max")
			}
			largest = max(largest, value)
		}
	}
	for i, category := range props.Categories {
		if strings.TrimSpace(category) == "" {
			return view, errors.New("every category needs a name")
		}
		x, y := radarPoint(i, count, 1)
		textX, textY := radarPoint(i, count, 1.14)
		anchor := "middle"
		if textX > 1 {
			anchor = "start"
		} else if textX < -1 {
			anchor = "end"
		}
		view.axes = append(view.axes, radarAxis{coordinate(x), coordinate(y), coordinate(textX), coordinate(textY), anchor, shortName(category)})
		view.rows = append(view.rows, plotRow{category: category})
	}
	for _, ring := range []float64{0.5, 1} {
		values := make([]float64, count)
		for i := range values {
			values[i] = ring
		}
		view.rings = append(view.rings, radarShape(values))
	}
	for i, series := range props.Series {
		shares := make([]float64, count)
		for j, value := range series.Values {
			if largest > 0 {
				shares[j] = value / largest
			}
			view.rows[j].values = append(view.rows[j].values, FormatNumber(value, props.Format))
		}
		view.lines = append(view.lines, plotLine{
			number: strconv.Itoa(i + 1),
			name:   series.Name,
			class:  sliceClasses[i] + " gosh-series-" + strconv.Itoa(i+1),
			points: radarShape(shares),
		})
	}
	return view, nil
}

// HeatmapProps configures a Heatmap. Label, Columns, Rows and Values are
// required.
type HeatmapProps struct {
	// ID is required with Source.
	ID    string
	Label string
	// Columns and Rows name the two directions.
	Columns, Rows []string
	// Values has one list for each row, with one value for each column.
	Values [][]float64
	// Format writes the values.
	Format NumberFormat
	// Source is a URL that answers with the current Heatmap.
	Source string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

type heatCell struct{ text, class string }

type heatRow struct {
	name  string
	cells []heatCell
}

// heatClasses are the shades of a Heatmap, from the lowest values.
var heatClasses = []string{"gosh-heat-0", "gosh-heat-1", "gosh-heat-2", "gosh-heat-3", "gosh-heat-4"}

// Heatmap is a table of values shaded from the lowest to the highest. Every cell
// shows its value, so that nothing depends on the shade. With Source, HTMX
// replaces its body with that of the answer every five seconds, keeping the
// scroll position; answer without Source to stop.
func Heatmap(props HeatmapProps) templ.Component {
	attrs := styled(props.Attrs, props.Class, "gosh-heatmap")
	errs := []error{checkClass(props.Attrs), checkLabel(props.Label)}
	body := templ.Attributes{}
	scrollID := ""
	if props.ID != "" || props.Source != "" {
		errs = append(errs, checkID(props.ID), checkReserved(props.Attrs, "id"))
		attrs["id"] = props.ID
		scrollID = props.ID + "-scroll"
	}
	if props.Source != "" {
		addReplacement(body, props.Source, "every 5s")
		body["hx-select"] = "#" + props.ID + " tbody"
	}
	rows, err := heatRows(props)
	errs = append(errs, err)
	return validated("Heatmap", errors.Join(errs...), heatmap(attrs, body, scrollID, props.Label, props.Columns, rows))
}

func heatRows(props HeatmapProps) ([]heatRow, error) {
	if len(props.Columns) == 0 || len(props.Rows) == 0 || len(props.Values) != len(props.Rows) {
		return nil, errors.New("Values needs one list for each of the Rows, and Columns")
	}
	for _, names := range [][]string{props.Columns, props.Rows} {
		for _, name := range names {
			if strings.TrimSpace(name) == "" {
				return nil, errors.New("every row and column needs a name")
			}
		}
	}
	all := newExtent()
	for i, values := range props.Values {
		if len(values) != len(props.Columns) {
			return nil, fmt.Errorf("row %d needs one value for each column", i)
		}
		for _, value := range values {
			if !all.add(value) {
				return nil, errors.New("values must be finite")
			}
		}
	}
	if !finite(all.high - all.low) {
		return nil, errors.New("the values are too far apart to shade")
	}
	rows := make([]heatRow, len(props.Rows))
	for i, values := range props.Values {
		rows[i].name = props.Rows[i]
		for _, value := range values {
			shade := 0
			if all.high > all.low {
				shade = min(int(all.share(value)*float64(len(heatClasses))), len(heatClasses)-1)
			}
			rows[i].cells = append(rows[i].cells, heatCell{FormatNumber(value, props.Format), heatClasses[shade]})
		}
	}
	return rows, nil
}
