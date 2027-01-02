package ui

import (
	"math"
	"testing"

	"github.com/a-h/templ"
)

func TestScatterChart(t *testing.T) {
	props := ScatterChartProps{ID: "s", Label: "Sizes", XLabel: "Height", YLabel: "Weight",
		Series: []ScatterSeries{{"A", []XY{{0, 10}, {10, 20}}}, {"B", []XY{{5, 15}}}}}
	assertContains(t, ScatterChart(props), ">Sizes</figcaption>", "M1.6 57 A1.4 1.4 0 1 0 4.4 57", "M48.6 28.6L51.4 28.6",
		`<th scope="col">Series</th>`, `<th scope="col">Height</th>`, `<th scope="row">B</th><td>5</td><td>15</td>`, "gosh-marker-key")
	assertContainsNone(t, ScatterChart(props), "x-data", "hx-")
	props.Toggle, props.Source = true, "/s"
	assertContains(t, ScatterChart(props), `x-data="goshChart"`, `hx-get="/s"`, `id="s-key-2"`)
}

func TestRadarChart(t *testing.T) {
	assertContains(t, RadarChart(RadarChartProps{ID: "r", Label: "Skills", Categories: []string{"Speed", "Power", "A very long category", "Wit"},
		Series: []ChartSeries{{"Ana", []float64{10, 5, 0, 10}}}}),
		`points="0,-40 20,0 0,0 -40,0"`, ">A very long…</text>", `<th scope="row">A very long category</th>`, `text-anchor="end"`)
}

func TestHeatmap(t *testing.T) {
	props := HeatmapProps{Label: "Load", Columns: []string{"Mon", "Tue"}, Rows: []string{"Am", "Pm"}, Values: [][]float64{{0, 5}, {8, 10}}}
	assertContains(t, Heatmap(props), `<th scope="col">Mon</th>`, `<th scope="row">Pm</th>`,
		`<td class="gosh-heat-0">0</td>`, `<td class="gosh-heat-2">5</td>`, `<td class="gosh-heat-4">8</td>`, `<td class="gosh-heat-4">10</td>`)
	assertContainsNone(t, Heatmap(props), "hx-", " id=")
	props.ID, props.Source = "load", "/load"
	assertContains(t, Heatmap(props), `id="load-scroll"`, `hx-get="/load"`, `hx-select="#load tbody"`)
}

func TestInvalidGraphs(t *testing.T) {
	scatter := func(edit func(*ScatterChartProps)) templ.Component {
		props := ScatterChartProps{ID: "a", Label: "a", XLabel: "x", YLabel: "y", Series: []ScatterSeries{{"a", []XY{{1, 1}}}}}
		edit(&props)
		return ScatterChart(props)
	}
	radar := func(edit func(*RadarChartProps)) templ.Component {
		props := RadarChartProps{ID: "a", Label: "a", Categories: []string{"a", "b", "c"}, Series: []ChartSeries{{"a", []float64{1, 2, 3}}}}
		edit(&props)
		return RadarChart(props)
	}
	heat := func(edit func(*HeatmapProps)) templ.Component {
		props := HeatmapProps{Label: "a", Columns: []string{"a"}, Rows: []string{"a"}, Values: [][]float64{{1}}}
		edit(&props)
		return Heatmap(props)
	}
	assertInvalid(t, map[string]templ.Component{
		"no axis":     scatter(func(p *ScatterChartProps) { p.XLabel = "" }),
		"no points":   scatter(func(p *ScatterChartProps) { p.Series[0].Points = nil }),
		"infinite":    scatter(func(p *ScatterChartProps) { p.Series[0].Points = []XY{{math.Inf(1), 0}} }),
		"far":         scatter(func(p *ScatterChartProps) { p.Series[0].Points = []XY{{-math.MaxFloat64, 0}, {math.MaxFloat64, 0}} }),
		"own data":    scatter(func(p *ScatterChartProps) { p.Toggle, p.Attrs = true, templ.Attributes{"x-data": "a"} }),
		"two axes":    radar(func(p *RadarChartProps) { p.Categories = []string{"a", "b"} }),
		"negative":    radar(func(p *RadarChartProps) { p.Series[0].Values = []float64{-1, 0, 0} }),
		"over max":    radar(func(p *RadarChartProps) { p.Max = 2 }),
		"short":       radar(func(p *RadarChartProps) { p.Series[0].Values = []float64{1} }),
		"uneven":      heat(func(p *HeatmapProps) { p.Values = [][]float64{{1, 2}} }),
		"missing row": heat(func(p *HeatmapProps) { p.Values = nil }),
		"nan":         heat(func(p *HeatmapProps) { p.Values = [][]float64{{math.NaN()}} }),
		"no id":       heat(func(p *HeatmapProps) { p.Source = "/a" }),
		"bad id":      heat(func(p *HeatmapProps) { p.ID = "a,body" }),
	})
}
