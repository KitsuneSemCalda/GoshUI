package ui

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestCharts(t *testing.T) {
	assertContains(t, Sparkline(SparklineProps{Label: "Visits", Values: []float64{1, 3, 2}}),
		`aria-label="Visits: 1; 3; 2"`, `points="0,28 50,2 100,15"`)
	assertContains(t, Sparkline(SparklineProps{Label: "Flat", Values: []float64{5, 5}}), `points="0,15 100,15"`)
	assertContains(t, BarChart(BarChartProps{Label: "Sales", Points: []ChartPoint{{"A", 50}, {"B", 25}, {"C", 0}}}),
		">Sales</caption>", `<th scope="row">A</th>`, `width="100"`, `width="50"`, `width="0"`, ">25</td>")
	assertContains(t, BarChart(BarChartProps{Label: "S", Max: 200, Points: []ChartPoint{{"A", 50}}}), `width="25"`)
	assertContains(t, DonutChart(DonutChartProps{Label: "Disk", Points: []ChartPoint{{"A", 3}, {"B", 1}}}),
		">Disk</figcaption>", `stroke-dasharray="74.2 100"`, `stroke-dashoffset="-75"`, "3 (75%)", "text-info")
}

func TestStructureAndTables(t *testing.T) {
	assertContains(t, SimpleGrid(SimpleGridProps{}), "grid-cols-[repeat(auto-fit,minmax(min(12rem,100%),1fr))]")
	assertContains(t, SimpleGrid(SimpleGridProps{Class: "grid-cols-2"}), `class="grid gap-stack-md grid-cols-2"`)
	assertContains(t, Float(FloatProps{Corner: CornerBottomStart}), "gosh-float-bottom-start")
	assertContains(t, Sticky(StickyProps{Bottom: true}), `class="gosh-sticky gosh-sticky-bottom"`)
	assertContains(t, Bleed(BleedProps{}), `class="-mx-stack-md"`)
	assertContains(t, Prose(SlotProps{}), `class="gosh-prose"`)

	assertContains(t, SortHeader(SortHeaderProps{ID: "s", Label: "Name", URL: "/m?sort=desc", Sort: SortAscending, Target: "m"}),
		`aria-sort="ascending"`, `href="/m?sort=desc"`, `hx-target="#m"`, `hx-boost="true"`)
	assertContainsNone(t, SortHeader(SortHeaderProps{ID: "s", Label: "Name", URL: "/m"}), "hx-")
	assertContains(t, SelectCell(SelectCellProps{Name: "m", Value: "1", Label: "Select Ana", Checked: true}),
		`name="m" value="1" aria-label="Select Ana" checked`)
	assertContains(t, SelectAllHeader("Select all"), `x-ref="all"`, "hidden")
	assertContains(t, Table(TableProps{Caption: "c", Selectable: true}), `x-data="goshChecks"`)
	assertContainsNone(t, Table(TableProps{Caption: "c"}), "x-data")
}

func TestGuides(t *testing.T) {
	assertContains(t, Tour(TourProps{ID: "t", Label: "Welcome", Steps: []TourStep{{Title: "A", Text: "B", Target: "nav"}}}),
		`id="t" popover role="dialog" aria-label="Welcome"`, `data-gosh-step="nav"`, `popovertargetaction="hide"`)
	assertContains(t, FloatingPanel(FloatingPanelProps{ID: "p", Title: "Notes"}),
		`popover="manual"`, `aria-labelledby="p-title"`, `aria-label="Move panel"`, "<p>x</p>")
	assertContains(t, DownloadButton(DownloadButtonProps{Href: "/f", Filename: "a.csv"}), `href="/f"`, `download="a.csv"`, `hx-boost="false"`)
	assertContains(t, DownloadButton(DownloadButtonProps{Href: "/f"}), " download ")
}

func TestInvalidWiderProps(t *testing.T) {
	one := []ChartPoint{{"a", 1}}
	for name, component := range map[string]templ.Component{
		"sparkline short":  Sparkline(SparklineProps{Label: "a", Values: []float64{1}}),
		"sparkline nan":    Sparkline(SparklineProps{Label: "a", Values: []float64{1, math.NaN()}}),
		"bars empty":       BarChart(BarChartProps{Label: "a"}),
		"bars negative":    BarChart(BarChartProps{Label: "a", Points: []ChartPoint{{"a", -1}}}),
		"bars over max":    BarChart(BarChartProps{Label: "a", Max: 0.5, Points: one}),
		"donut zero":       DonutChart(DonutChartProps{Label: "a", Points: []ChartPoint{{"a", 0}}}),
		"donut many":       DonutChart(DonutChartProps{Label: "a", Points: []ChartPoint{{"a", 1}, {"a", 1}, {"a", 1}, {"a", 1}, {"a", 1}, {"a", 1}, {"a", 1}}}),
		"grid width":       SimpleGrid(SimpleGridProps{MinWidth: 9}),
		"corner":           Float(FloatProps{Corner: 9}),
		"bleed":            Bleed(BleedProps{Size: 99}),
		"sort external":    SortHeader(SortHeaderProps{ID: "s", Label: "a", URL: "//evil.example"}),
		"sort target":      SortHeader(SortHeaderProps{ID: "s", Label: "a", URL: "/a", Target: "x,body"}),
		"cell":             SelectCell(SelectCellProps{Name: "a", Value: "a"}),
		"select all":       SelectAllHeader(""),
		"tour steps":       Tour(TourProps{ID: "t", Label: "a"}),
		"tour target":      Tour(TourProps{ID: "t", Label: "a", Steps: []TourStep{{Title: "a", Text: "a", Target: "a b"}}}),
		"floating title":   FloatingPanel(FloatingPanelProps{ID: "p"}),
		"download nowhere": DownloadButton(DownloadButtonProps{}),
		"download path":    DownloadButton(DownloadButtonProps{Href: "/f", Filename: "../x"}),
		"download boost":   DownloadButton(DownloadButtonProps{Href: "/f", Attrs: templ.Attributes{"hx-boost": "true"}}),
	} {
		var out strings.Builder
		if err := component.Render(context.Background(), &out); err == nil || out.Len() != 0 {
			t.Errorf("%s: rendered %q", name, out.String())
		}
	}
}
