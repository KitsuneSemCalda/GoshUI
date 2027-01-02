package ui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// refreshing makes a chart with a Source replace itself with the answer every
// five seconds. It needs a stable ID, which also keeps the focus in place.
func refreshing(attrs templ.Attributes, own templ.Attributes, id, source string) error {
	if source == "" {
		if id == "" {
			return nil
		}
		attrs["id"] = id
		return errors.Join(checkID(id), checkReserved(own, "id"))
	}
	attrs["id"] = id
	addReplacement(attrs, source, "every 5s")
	return errors.Join(checkID(id), checkReserved(own, append([]string{"id"}, replacingAttributes...)...))
}

// checkLabel requires the name of a chart.
func checkLabel(label string) error {
	if strings.TrimSpace(label) == "" {
		return errors.New("Label is required to name the chart")
	}
	return nil
}

// BarListItem is a row of a BarList.
type BarListItem struct {
	Label string
	Value float64
	// Href makes the Label a link.
	Href string
	// External says that Href leads to another site.
	External bool
}

// BarListProps configures a BarList. Label and Items are required.
type BarListProps struct {
	// ID is required with Source.
	ID    string
	Label string
	Items []BarListItem
	// Sorted puts the largest values first.
	Sorted bool
	// Format writes the values.
	Format NumberFormat
	// Source is a URL that answers with the current BarList.
	Source string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

type barRow struct {
	id, label, text, width, href string
	external                     bool
}

// BarList ranks names, such as pages or countries, each with its value and a
// bar as long as its share of the largest one. With Source, HTMX replaces it
// with the answer every five seconds; answer without Source to stop.
func BarList(props BarListProps) templ.Component {
	attrs := styled(props.Attrs, props.Class, "gosh-bar-list")
	errs := []error{checkClass(props.Attrs), checkLabel(props.Label), refreshing(attrs, props.Attrs, props.ID, props.Source)}
	points := make([]ChartPoint, len(props.Items))
	largest := 0.0
	for i, item := range props.Items {
		points[i] = ChartPoint{item.Label, item.Value}
		largest = max(largest, item.Value)
		errs = append(errs, checkExternal(item.Href, item.External))
	}
	errs = append(errs, checkPoints(points))
	items := slices.Clone(props.Items)
	if props.Sorted {
		slices.SortStableFunc(items, func(a, b BarListItem) int {
			switch {
			case a.Value > b.Value:
				return -1
			case a.Value < b.Value:
				return 1
			}
			return 0
		})
	}
	rows := make([]barRow, len(items))
	for i, item := range items {
		width := 0.0
		if largest > 0 {
			width = item.Value / largest * 100
		}
		rows[i] = barRow{label: item.Label, text: FormatNumber(item.Value, props.Format), width: coordinate(width), href: item.Href, external: item.External}
		if props.ID != "" {
			rows[i].id = props.ID + "-item-" + strconv.Itoa(i+1)
		}
	}
	return validated("BarList", errors.Join(errs...), barList(props.Label, attrs, rows))
}

// BarSegmentProps configures a BarSegment. Label and Points are required.
type BarSegmentProps struct {
	// ID is required with Source.
	ID    string
	Label string
	// Points are the parts of a whole, up to six, at least one above zero.
	Points []ChartPoint
	// Format writes the values.
	Format NumberFormat
	// Source is a URL that answers with the current BarSegment.
	Source string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

type segment struct {
	slice
	x, width string
}

// BarSegment draws parts of a whole as one bar, with a legend of names, values
// and shares. With Source, HTMX replaces it with the answer every five seconds;
// answer without Source to stop.
func BarSegment(props BarSegmentProps) templ.Component {
	attrs := styled(props.Attrs, props.Class, "gosh-bar-segment")
	errs := []error{checkClass(props.Attrs), checkLabel(props.Label), refreshing(attrs, props.Attrs, props.ID, props.Source)}
	parts, shares, err := wholeParts(props.Points, props.Format)
	errs = append(errs, err)
	segments := make([]segment, len(parts))
	before := 0.0
	for i, part := range parts {
		// A thin gap separates one part from the next.
		segments[i] = segment{part, coordinate(before), coordinate(max(shares[i]-0.4, 0))}
		before += shares[i]
	}
	return validated("BarSegment", errors.Join(errs...), barSegment(props.Label, attrs, segments))
}

// ChartSeries is a line of a LineChart or an AreaChart.
type ChartSeries struct {
	Name string
	// Values has one value for each of the Categories.
	Values []float64
}

// LineChartProps configures a LineChart or an AreaChart. ID, Label, Categories
// and Series are required.
type LineChartProps struct {
	ID    string
	Label string
	// Categories name the steps of the horizontal axis, at least two.
	Categories []string
	// Series are the lines, up to six, with different names.
	Series []ChartSeries
	// Format writes the values.
	Format NumberFormat
	// Toggle turns the legend into buttons that hide and show each line.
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

// The dashes of each series, set in goshui.css, tell lines apart without color.
const maxSeries = 6

type plotLine struct {
	number, name, class, points, area string
	// marker is the path of the shape of a group of points, instead of a line.
	marker string
}

// head names the columns of the table of values.
func (p plot) head() []string {
	head := []string{p.categoryLabel}
	for _, line := range p.lines {
		head = append(head, line.name)
	}
	return head
}

type plotRow struct {
	category string
	values   []string
}

type plot struct {
	id, label, dataLabel, categoryLabel string
	toggle                              bool
	// Top and bottom are the values of the ends of the vertical axis.
	top, bottom, zero, first, last string
	lines                          []plotLine
	rows                           []plotRow
}

// LineChart draws series over categories as lines, with a legend and a table of
// every value. The vertical axis always includes zero. With Toggle, the legend
// hides lines, which needs Alpine. With Source, HTMX replaces it with the answer
// every five seconds; answer without Source to stop.
func LineChart(props LineChartProps) templ.Component {
	return seriesChart("LineChart", props, false)
}

// AreaChart is a LineChart with the area between each line and zero filled.
func AreaChart(props LineChartProps) templ.Component {
	return seriesChart("AreaChart", props, true)
}

func seriesChart(name string, props LineChartProps, filled bool) templ.Component {
	attrs := styled(props.Attrs, props.Class, "gosh-plot")
	errs := []error{checkClass(props.Attrs), checkLabel(props.Label), checkID(props.ID),
		refreshing(attrs, props.Attrs, props.ID, props.Source)}
	if props.Toggle || props.Source != "" {
		// Alpine keeps what the person chose when the chart is replaced.
		errs = append(errs, checkReserved(props.Attrs, "x-data"))
		attrs["x-data"] = "goshChart"
	}
	view, err := buildPlot(props, filled)
	errs = append(errs, err)
	return validated(name, errors.Join(errs...), seriesPlot(attrs, view))
}

// buildPlot checks the values of a chart and places them in its drawing, 100
// wide and 40 tall.
func buildPlot(props LineChartProps, filled bool) (plot, error) {
	view := plot{
		id:            props.ID,
		label:         props.Label,
		dataLabel:     orDefault(props.DataLabel, "Data"),
		categoryLabel: orDefault(props.CategoryLabel, "Category"),
		toggle:        props.Toggle,
	}
	count := len(props.Categories)
	if count < 2 {
		return view, errors.New("a line needs two Categories")
	}
	if len(props.Series) == 0 || len(props.Series) > maxSeries {
		return view, errors.New("a chart shows one to six Series")
	}
	for _, category := range props.Categories {
		if strings.TrimSpace(category) == "" {
			return view, errors.New("every category needs a name")
		}
	}
	lowest, highest := 0.0, 0.0
	names := map[string]bool{}
	for i, series := range props.Series {
		if strings.TrimSpace(series.Name) == "" || names[series.Name] {
			return view, fmt.Errorf("series %d needs its own Name", i)
		}
		names[series.Name] = true
		if len(series.Values) != count {
			return view, fmt.Errorf("series %d needs one value for each category", i)
		}
		for _, value := range series.Values {
			if !finite(value) {
				return view, errors.New("values must be finite")
			}
			lowest, highest = min(lowest, value), max(highest, value)
		}
	}
	// A series of zeros still needs a height to be placed in.
	if highest == lowest {
		highest = lowest + 1
	}
	if !finite(highest - lowest) {
		return view, errors.New("the values are too far apart to draw")
	}
	height := func(value float64) string { return coordinate(39 - 38*((value-lowest)/(highest-lowest))) }
	view.top, view.bottom = FormatNumber(highest, props.Format), FormatNumber(lowest, props.Format)
	view.zero = height(0)
	view.first, view.last = props.Categories[0], props.Categories[count-1]
	view.rows = make([]plotRow, count)
	for i, category := range props.Categories {
		view.rows[i] = plotRow{category: category}
	}
	for i, series := range props.Series {
		points := make([]string, count)
		for j, value := range series.Values {
			points[j] = coordinate(100*float64(j)/float64(count-1)) + "," + height(value)
			view.rows[j].values = append(view.rows[j].values, FormatNumber(value, props.Format))
		}
		line := plotLine{
			number: strconv.Itoa(i + 1),
			name:   series.Name,
			class:  sliceClasses[i] + " gosh-series-" + strconv.Itoa(i+1),
			points: strings.Join(points, " "),
		}
		if filled {
			line.area = "0," + view.zero + " " + line.points + " 100," + view.zero
		}
		view.lines = append(view.lines, line)
	}
	return view, nil
}
