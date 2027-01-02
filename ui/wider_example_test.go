package ui_test

import "github.com/KitsuneSemCalda/GoshUI/ui"

var points = []ui.ChartPoint{{Label: "North", Value: 3}, {Label: "South", Value: 1}}

func ExampleSparkline() {
	render(ui.Sparkline(ui.SparklineProps{Label: "Visits", Values: []float64{1, 2}}))
	// Output:
	// <svg viewBox="0 0 100 30" preserveAspectRatio="none" aria-label="Visits: 1; 2" class="gosh-sparkline" role="img"><polyline points="0,28 100,2"></polyline></svg>
}

func ExampleLineChart() {
	render(ui.LineChart(ui.LineChartProps{ID: "sales", Label: "Sales", Categories: []string{"Jan", "Feb"}, Series: []ui.ChartSeries{{Name: "North", Values: []float64{1, 2}}}}))
	// Output:
	// <figure class="gosh-plot" id="sales"><figcaption class="gosh-label">Sales</figcaption><ul class="gosh-plot-legend"><li><span class="gosh-plot-name"><svg class="gosh-series-key text-primary gosh-series-1" viewBox="0 0 24 4" aria-hidden="true" focusable="false"><line x1="0" y1="2" x2="24" y2="2"></line></svg> <span>North</span></span></li></ul><div class="gosh-plot-area" aria-hidden="true"><div class="gosh-plot-axis"><span>2</span> <span>0</span></div><svg viewBox="0 0 100 40" preserveAspectRatio="none" focusable="false"><path class="gosh-plot-grid" d="M0 1H100M0 39H100M0 39H100"></path> <g class="text-primary gosh-series-1" data-gosh-series="1" data-gosh-name="North"><title>North</title><polyline points="0,20 100,1"></polyline></g></svg><div class="gosh-plot-ends"><span>Jan</span> <span>Feb</span></div></div><details class="gosh-plot-data"><summary id="sales-data">Data</summary><div class="gosh-plot-table" role="group" aria-label="Sales" tabindex="0"><table><caption class="sr-only">Sales</caption> <thead><tr><th scope="col">Category</th><th scope="col">North</th></tr></thead> <tbody><tr><th scope="row">Jan</th><td>1</td></tr><tr><th scope="row">Feb</th><td>2</td></tr></tbody></table></div></details></figure>
}

func ExampleAreaChart() {
	render(ui.AreaChart(ui.LineChartProps{ID: "visits", Label: "Visits", Categories: []string{"Jan", "Feb"}, Series: []ui.ChartSeries{{Name: "Site", Values: []float64{1, 2}}}}))
	// Output:
	// <figure class="gosh-plot" id="visits"><figcaption class="gosh-label">Visits</figcaption><ul class="gosh-plot-legend"><li><span class="gosh-plot-name"><svg class="gosh-series-key text-primary gosh-series-1" viewBox="0 0 24 4" aria-hidden="true" focusable="false"><line x1="0" y1="2" x2="24" y2="2"></line></svg> <span>Site</span></span></li></ul><div class="gosh-plot-area" aria-hidden="true"><div class="gosh-plot-axis"><span>2</span> <span>0</span></div><svg viewBox="0 0 100 40" preserveAspectRatio="none" focusable="false"><path class="gosh-plot-grid" d="M0 1H100M0 39H100M0 39H100"></path> <g class="text-primary gosh-series-1" data-gosh-series="1" data-gosh-name="Site"><title>Site</title><polygon points="0,39 0,20 100,1 100,39"></polygon> <polyline points="0,20 100,1"></polyline></g></svg><div class="gosh-plot-ends"><span>Jan</span> <span>Feb</span></div></div><details class="gosh-plot-data"><summary id="visits-data">Data</summary><div class="gosh-plot-table" role="group" aria-label="Visits" tabindex="0"><table><caption class="sr-only">Visits</caption> <thead><tr><th scope="col">Category</th><th scope="col">Site</th></tr></thead> <tbody><tr><th scope="row">Jan</th><td>1</td></tr><tr><th scope="row">Feb</th><td>2</td></tr></tbody></table></div></details></figure>
}

func ExampleBarList() {
	render(ui.BarList(ui.BarListProps{Label: "Pages", Items: []ui.BarListItem{{Label: "Home", Value: 2, Href: "/"}}}))
	// Output:
	// <figure class="gosh-bar-list"><figcaption class="gosh-label">Pages</figcaption><ul><li><a class="gosh-bar-name gosh-link underline" href="/">Home</a> <span class="gosh-bar-value">2</span> <svg viewBox="0 0 100 1" preserveAspectRatio="none" aria-hidden="true" focusable="false"><rect width="100" height="1"></rect></svg></li></ul></figure>
}

func ExampleBarSegment() {
	render(ui.BarSegment(ui.BarSegmentProps{Label: "Sales", Points: points}))
	// Output:
	// <figure class="gosh-bar-segment"><figcaption class="gosh-label">Sales</figcaption><svg class="gosh-parts" viewBox="0 0 100 1" preserveAspectRatio="none" aria-hidden="true" focusable="false"><rect class="text-primary" x="0" width="74.6" height="1"></rect><rect class="text-info" x="75" width="24.6" height="1"></rect></svg><ul><li><svg class="gosh-donut-key text-primary" viewBox="0 0 1 1" aria-hidden="true" focusable="false"><rect width="1" height="1"></rect></svg> <span>North</span> <span class="text-muted">3 (75%)</span></li><li><svg class="gosh-donut-key text-info" viewBox="0 0 1 1" aria-hidden="true" focusable="false"><rect width="1" height="1"></rect></svg> <span>South</span> <span class="text-muted">1 (25%)</span></li></ul></figure>
}

func ExampleBarChart() {
	render(ui.BarChart(ui.BarChartProps{Label: "Sales", Points: points}))
	// Output:
	// <table class="gosh-bar-chart"><caption class="gosh-label">Sales</caption> <tbody><tr><th scope="row">North</th><td class="gosh-bar-cell" aria-hidden="true"><svg viewBox="0 0 100 1" preserveAspectRatio="none" focusable="false"><rect width="100" height="1"></rect></svg></td><td class="gosh-bar-value">3</td></tr><tr><th scope="row">South</th><td class="gosh-bar-cell" aria-hidden="true"><svg viewBox="0 0 100 1" preserveAspectRatio="none" focusable="false"><rect width="33.33" height="1"></rect></svg></td><td class="gosh-bar-value">1</td></tr></tbody></table>
}

func ExampleDonutChart() {
	render(ui.DonutChart(ui.DonutChartProps{Label: "Sales", Points: points}))
	// Output:
	// <figure class="gosh-donut"><figcaption class="gosh-label">Sales</figcaption><svg viewBox="0 0 36 36" aria-hidden="true" focusable="false"><circle class="text-primary" cx="18" cy="18" r="14" pathLength="100" stroke-dasharray="74.2 100" stroke-dashoffset="-0" transform="rotate(-90 18 18)"></circle><circle class="text-info" cx="18" cy="18" r="14" pathLength="100" stroke-dasharray="24.2 100" stroke-dashoffset="-75" transform="rotate(-90 18 18)"></circle></svg><ul><li><svg class="gosh-donut-key text-primary" viewBox="0 0 1 1" aria-hidden="true" focusable="false"><rect width="1" height="1"></rect></svg> <span>North</span> <span class="text-muted">3 (75%)</span></li><li><svg class="gosh-donut-key text-info" viewBox="0 0 1 1" aria-hidden="true" focusable="false"><rect width="1" height="1"></rect></svg> <span>South</span> <span class="text-muted">1 (25%)</span></li></ul></figure>
}

func ExampleSimpleGrid() {
	render(ui.SimpleGrid(ui.SimpleGridProps{}))
	// Output:
	// <div class="grid grid-cols-[repeat(auto-fit,minmax(min(12rem,100%),1fr))] gap-stack-md"></div>
}

func ExampleFloat() {
	render(ui.Float(ui.FloatProps{}))
	// Output:
	// <div class="gosh-float gosh-float-top-end"></div>
}

func ExampleSticky() {
	render(ui.Sticky(ui.StickyProps{}))
	// Output:
	// <div class="gosh-sticky"></div>
}

func ExampleBleed() {
	render(ui.Bleed(ui.BleedProps{}))
	// Output:
	// <div class="-mx-stack-md"></div>
}

func ExampleProse() {
	render(ui.Prose(ui.SlotProps{}))
	// Output:
	// <div class="gosh-prose"></div>
}

func ExampleSortHeader() {
	render(ui.SortHeader(ui.SortHeaderProps{ID: "sort-name", Label: "Name", URL: "/users?sort=name"}))
	// Output:
	// <th scope="col" aria-sort="none"><a href="/users?sort=name" class="gosh-sort gosh-link" id="sort-name">Name <span aria-hidden="true">↕</span></a></th>
}

func ExampleSelectCell() {
	render(ui.SelectCell(ui.SelectCellProps{Name: "user", Value: "1", Label: "Select Ana"}))
	// Output:
	// <td><input class="gosh-check" type="checkbox" name="user" value="1" aria-label="Select Ana"></td>
}

func ExampleSelectAllHeader() {
	render(ui.SelectAllHeader("Select all"))
	// Output:
	// <th scope="col"><span class="sr-only">Select all</span> <span x-bind="allRow" hidden><input class="gosh-check" type="checkbox" aria-label="Select all" x-ref="all" x-bind="all"></span></th>
}

func ExampleTour() {
	render(ui.Tour(ui.TourProps{ID: "tour", Label: "Welcome", Steps: []ui.TourStep{{Title: "Menu", Text: "Pages are here."}}}))
	// Output:
	// <div id="tour" popover role="dialog" aria-label="Welcome" x-data="goshTour" x-bind="panel" class="gosh-popover gosh-tour"><div aria-live="polite"><div data-gosh-step=""><p class="font-bold">Menu</p><p>Pages are here.</p></div></div><div class="flex flex-wrap items-center gap-2"><span class="flex flex-wrap items-center gap-2" x-bind="controls" hidden><span class="gosh-help text-muted" x-ref="count"></span> <button type="button" class="gosh-button border-border text-foreground hover:bg-surface min-h-control-sm px-3 text-sm" x-bind="back">Back</button> <button type="button" class="gosh-button border-transparent bg-primary text-on-primary hover:bg-primary-hover min-h-control-sm px-3 text-sm" x-bind="next" data-next="Next" data-done="Done" autofocus>Next</button></span> <button type="button" class="gosh-button border-transparent text-foreground hover:bg-surface min-h-control-sm px-3 text-sm ms-auto" popovertarget="tour" popovertargetaction="hide">Close</button></div></div>
}

func ExampleFloatingPanel() {
	render(ui.FloatingPanel(ui.FloatingPanelProps{ID: "notes", Title: "Notes"}))
	// Output:
	// <div id="notes" popover="manual" role="dialog" aria-labelledby="notes-title" x-data="goshFloating" x-bind="panel" class="gosh-floating"><div class="gosh-floating-header"><p class="font-bold" id="notes-title">Notes</p><button type="button" class="gosh-button border-transparent text-foreground hover:bg-surface min-h-control-sm px-3 text-sm gosh-floating-move ms-auto" aria-label="Move panel" x-bind="handle" hidden>&#10021;</button> <button type="button" class="gosh-button border-transparent text-foreground hover:bg-surface min-h-control-sm px-3 text-sm" aria-label="Close" popovertarget="notes" popovertargetaction="hide" autofocus>&times;</button></div><div></div></div>
}

func ExampleDownloadButton() {
	render(ui.DownloadButton(ui.DownloadButtonProps{Href: "/report.csv"}))
	// Output:
	// <a href="/report.csv" class="gosh-button border-transparent bg-primary text-on-primary hover:bg-primary-hover min-h-control-md px-4 text-sm" download hx-boost="false"></a>
}
