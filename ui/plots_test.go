package ui

import (
	"math"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestSeriesCharts(t *testing.T) {
	props := LineChartProps{ID: "sales", Label: "Sales", Categories: []string{"Jan", "Feb", "Mar"},
		Series: []ChartSeries{{"North", []float64{0, 10, 5}}, {"South", []float64{-10, 0, 10}}}}
	assertContains(t, LineChart(props), `id="sales"`, ">Sales</figcaption>", `points="0,20 50,1 100,10.5"`,
		`d="M0 1H100M0 39H100M0 20H100"`, ">Data</summary>", `<th scope="col">Category</th>`, `<th scope="row">Feb</th>`,
		"<td>-10</td>", "gosh-series-2", "<title>South</title>")
	assertContainsNone(t, LineChart(props), "x-data", "<polygon", "<button", "hx-")
	assertContains(t, AreaChart(props), `<polygon points="0,20 0,20 50,1 100,10.5 100,20">`)

	props.Toggle, props.Source = true, "/sales"
	assertContains(t, LineChart(props), `x-data="goshChart"`, `hx-get="/sales"`, `hx-trigger="every 5s"`,
		`hx-swap="outerHTML"`, `id="sales-key-1"`, `aria-pressed="true" x-bind="key" hidden`)

	// A series of zeros is drawn at the bottom.
	assertContains(t, LineChart(LineChartProps{ID: "z", Label: "z", Categories: []string{"a", "b"}, Series: []ChartSeries{{"z", []float64{0, 0}}}}),
		`points="0,39 100,39"`)
}

func TestBarListAndSegment(t *testing.T) {
	list := BarList(BarListProps{ID: "pages", Label: "Pages", Sorted: true, Items: []BarListItem{
		{Label: "Docs", Value: 25}, {Label: "Home", Value: 50, Href: "/"}, {Label: "Site", Value: 0, Href: "https://example.com", External: true}}})
	assertContains(t, list, ">Pages</figcaption>", `href="/" id="pages-item-1">Home</a>`, `width="100"`, `width="50"`,
		`rel="noopener noreferrer"`)
	if got := render(t, list); strings.Index(got, "Home") > strings.Index(got, "Docs") {
		t.Errorf("not sorted: %s", got)
	}
	assertContains(t, BarSegment(BarSegmentProps{ID: "disk", Label: "Disk", Source: "/disk", Points: []ChartPoint{{"A", 3}, {"B", 1}}}),
		`x="0" width="74.6"`, `x="75" width="24.6"`, "3 (75%)", `hx-get="/disk"`)
}

func TestInvalidPlots(t *testing.T) {
	two := []string{"a", "b"}
	line := func(edit func(*LineChartProps)) templ.Component {
		props := LineChartProps{ID: "c", Label: "c", Categories: two, Series: []ChartSeries{{"a", []float64{1, 2}}}}
		edit(&props)
		return LineChart(props)
	}
	series := func(name string, values ...float64) ChartSeries { return ChartSeries{name, values} }
	item := []BarListItem{{Label: "a", Value: 1}}
	assertInvalid(t, map[string]templ.Component{
		"no id":      line(func(p *LineChartProps) { p.ID = "" }),
		"bad id":     line(func(p *LineChartProps) { p.ID = "a b" }),
		"no label":   line(func(p *LineChartProps) { p.Label = " " }),
		"one step":   line(func(p *LineChartProps) { p.Categories = []string{"a"} }),
		"blank step": line(func(p *LineChartProps) { p.Categories = []string{"a", ""} }),
		"no series":  line(func(p *LineChartProps) { p.Series = nil }),
		"short":      line(func(p *LineChartProps) { p.Series = []ChartSeries{series("a", 1)} }),
		"same name":  line(func(p *LineChartProps) { p.Series = []ChartSeries{series("a", 1, 2), series("a", 1, 2)} }),
		"nan":        line(func(p *LineChartProps) { p.Series = []ChartSeries{series("a", 1, math.NaN())} }),
		"too far": line(func(p *LineChartProps) {
			p.Series = []ChartSeries{series("a", -math.MaxFloat64, math.MaxFloat64)}
		}),
		"seven":         line(func(p *LineChartProps) { p.Series = make([]ChartSeries, 7) }),
		"own id":        line(func(p *LineChartProps) { p.Attrs = templ.Attributes{"ID": "x"} }),
		"own data":      line(func(p *LineChartProps) { p.Toggle, p.Attrs = true, templ.Attributes{"x-data": "x"} }),
		"own get":       line(func(p *LineChartProps) { p.Source, p.Attrs = "/c", templ.Attributes{"data-hx-get": "/x"} }),
		"list empty":    BarList(BarListProps{Label: "a"}),
		"list negative": BarList(BarListProps{Label: "a", Items: []BarListItem{{Label: "a", Value: -1}}}),
		"list away":     BarList(BarListProps{Label: "a", Items: []BarListItem{{Label: "a", Value: 1, Href: "//evil.example"}}}),
		"list no id":    BarList(BarListProps{Label: "a", Items: item, Source: "/a"}),
		"segment zero":  BarSegment(BarSegmentProps{Label: "a", Points: []ChartPoint{{"a", 0}}}),
		"segment no id": BarSegment(BarSegmentProps{Label: "a", Source: "/a", Points: []ChartPoint{{"a", 1}}}),
	})
}
