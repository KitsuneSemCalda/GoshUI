package ui

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// Charts are drawn in SVG on the server. Their values are always there as text
// too, so that nothing depends on seeing shapes or colors.

// ChartPoint is a named value of a BarChart, DonutChart or PieChart.
type ChartPoint struct {
	Label string
	Value float64
}

func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

// checkPoints requires named values that are finite and not negative.
func checkPoints(points []ChartPoint) error {
	if len(points) == 0 {
		return errors.New("Points is required")
	}
	for _, point := range points {
		if strings.TrimSpace(point.Label) == "" {
			return errors.New("every point needs a Label")
		}
		if !finite(point.Value) || point.Value < 0 {
			return errors.New("values must be finite and not negative")
		}
	}
	return nil
}

// coordinate writes a number of an SVG drawing.
func coordinate(value float64) string {
	rounded := math.Round(value*100) / 100
	// What rounds to zero has no sign.
	if rounded == 0 {
		rounded = 0
	}
	return strconv.FormatFloat(rounded, 'f', -1, 64)
}

// SparklineProps configures a Sparkline. Label and two Values are required.
type SparklineProps struct {
	// Label says what the line shows.
	Label  string
	Values []float64
	// Format writes the values for screen readers.
	Format NumberFormat
	// Class adds classes, such as a color with text-success or a size.
	Class string
	Attrs templ.Attributes
}

// Sparkline draws a small line of a series, from its lowest value to its
// highest. Screen readers hear the Label and every value.
func Sparkline(props SparklineProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "role", "aria-label", "viewbox", "preserveaspectratio")}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the chart"))
	}
	if len(props.Values) < 2 {
		errs = append(errs, errors.New("a line needs two Values"))
	}
	lowest, highest := math.Inf(1), math.Inf(-1)
	texts := make([]string, 0, len(props.Values))
	for _, value := range props.Values {
		if !finite(value) {
			errs = append(errs, errors.New("values must be finite"))
			break
		}
		lowest, highest = min(lowest, value), max(highest, value)
		texts = append(texts, FormatNumber(value, props.Format))
	}
	var points []string
	if len(props.Values) > 1 {
		for i, value := range props.Values {
			// A flat series runs through the middle.
			y := 15.0
			if highest > lowest {
				y = 28 - 26*(value-lowest)/(highest-lowest)
			}
			points = append(points, coordinate(100*float64(i)/float64(len(props.Values)-1))+","+coordinate(y))
		}
	}
	attrs := styled(props.Attrs, props.Class, "gosh-sparkline")
	attrs["role"] = "img"
	attrs["aria-label"] = props.Label + ": " + strings.Join(texts, "; ")
	return validated("Sparkline", errors.Join(errs...), sparkline(attrs, strings.Join(points, " ")))
}

// BarChartProps configures a BarChart. Label and Points are required.
type BarChartProps struct {
	// Label is the caption of the chart.
	Label  string
	Points []ChartPoint
	// Max is the value of a full bar. It defaults to the largest value.
	Max float64
	// Format writes the values.
	Format NumberFormat
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

type bar struct{ label, text, width string }

// BarChart is a table of names and values, each with a horizontal bar.
func BarChart(props BarChartProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkPoints(props.Points)}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the chart"))
	}
	if !finite(props.Max) || props.Max < 0 {
		errs = append(errs, errors.New("Max must be finite and not negative"))
	}
	largest := props.Max
	for _, point := range props.Points {
		if props.Max > 0 && point.Value > props.Max {
			errs = append(errs, errors.New("a value is larger than Max"))
			break
		}
		largest = max(largest, point.Value)
	}
	bars := make([]bar, len(props.Points))
	for i, point := range props.Points {
		width := 0.0
		if largest > 0 {
			width = point.Value / largest * 100
		}
		bars[i] = bar{point.Label, FormatNumber(point.Value, props.Format), coordinate(width)}
	}
	attrs := styled(props.Attrs, props.Class, "gosh-bar-chart")
	return validated("BarChart", errors.Join(errs...), barChart(props.Label, attrs, bars))
}

// Colors of the slices of a DonutChart, in order. The legend tells them apart
// by text as well.
var sliceClasses = []string{"text-primary", "text-info", "text-success", "text-warning", "text-danger", "text-muted"}

// DonutChartProps configures a DonutChart or a PieChart. Label and Points are required.
type DonutChartProps struct {
	Label string
	// Points are the parts of a whole, up to six, at least one above zero.
	Points []ChartPoint
	// Format writes the values.
	Format NumberFormat
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

type slice struct{ label, text, color, dash, offset string }

// DonutChart draws parts of a whole as a ring, with a legend of names, values
// and shares.
func DonutChart(props DonutChartProps) templ.Component {
	return wholeChart("DonutChart", "gosh-donut", "14", props)
}

// PieChart is a DonutChart without the hole.
func PieChart(props DonutChartProps) templ.Component {
	// A circle with a stroke as wide as its diameter is a disk.
	return wholeChart("PieChart", "gosh-donut gosh-pie", "8", props)
}

func wholeChart(name, base, radius string, props DonutChartProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkLabel(props.Label)}
	slices, shares, err := wholeParts(props.Points, props.Format)
	errs = append(errs, err)
	before := 0.0
	for i := range slices {
		gap := 0.8
		// A single part has nothing to be told apart from.
		if shares[i] == 100 {
			gap = 0
		}
		slices[i].dash = coordinate(max(shares[i]-gap, 0)) + " 100"
		slices[i].offset = coordinate(-before)
		before += shares[i]
	}
	attrs := styled(props.Attrs, props.Class, base)
	return validated(name, errors.Join(errs...), donutChart(props.Label, attrs, radius, slices))
}

// wholeParts checks the parts of a whole and returns their legend and their
// shares, in percent.
func wholeParts(points []ChartPoint, format NumberFormat) ([]slice, []float64, error) {
	if err := checkPoints(points); err != nil {
		return nil, nil, err
	}
	if len(points) > len(sliceClasses) {
		return nil, nil, errors.New("a whole shows up to six Points; join the smallest")
	}
	total := 0.0
	for _, point := range points {
		total += point.Value
	}
	if total <= 0 || !finite(total) {
		return nil, nil, errors.New("the values must add up to a positive number")
	}
	parts, shares := make([]slice, len(points)), make([]float64, len(points))
	for i, point := range points {
		shares[i] = point.Value / total * 100
		parts[i] = slice{
			label: point.Label,
			text:  FormatNumber(point.Value, format) + " (" + strconv.Itoa(int(math.Round(shares[i]))) + "%)",
			color: sliceClasses[i],
		}
	}
	return parts, shares, nil
}
