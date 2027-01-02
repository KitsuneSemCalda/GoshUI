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

func ExampleRangeSliderField() {
	render(ui.RangeSliderField(ui.RangeSliderFieldProps{ID: "price", Name: "price", Label: "Price", Low: 20, High: 80}))
	// Output:
	// <fieldset class="flex flex-col gap-stack-xs" id="price-field"><legend class="gosh-label">Price</legend><div x-data="goshRange" class="flex flex-col gap-stack-xs"><div class="gosh-range"><svg class="gosh-range-track" viewBox="0 0 100 1" preserveAspectRatio="none" aria-hidden="true" focusable="false"><rect class="gosh-range-rail" width="100" height="1"></rect><rect class="gosh-range-fill" x="20" width="60" height="1" x-ref="fill"></rect></svg><input aria-label="Minimum" class="gosh-range-input" id="price-low" max="100" min="0" name="price-low" step="1" type="range" value="20" x-bind="lowInput" x-ref="low"> <input aria-label="Maximum" class="gosh-range-input" id="price-high" max="100" min="0" name="price-high" step="1" type="range" value="80" x-bind="highInput" x-ref="high"></div><p class="flex justify-between gap-2 text-sm"><output for="price-low" x-text="low">20</output> <output for="price-high" x-text="high">80</output></p></div></fieldset>
}

func ExampleAngleSliderField() {
	render(ui.AngleSliderField(ui.AngleSliderFieldProps{ID: "turn", Name: "turn", Label: "Rotation", Value: 90}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="turn-field"><label class="gosh-label" for="turn">Rotation</label><div class="flex items-center gap-3" x-data="goshAngle"><svg class="gosh-dial" viewBox="0 0 36 36" aria-hidden="true" focusable="false" x-bind="dial"><circle cx="18" cy="18" r="16"></circle> <line x1="18" y1="18" x2="18" y2="5" transform="rotate(90 18 18)" x-ref="needle"></line></svg> <input class="gosh-slider" id="turn" max="359" min="0" name="turn" step="1" type="range" value="90" x-bind="input" x-ref="input"> <output class="min-w-10 text-sm" for="turn"><span x-text="value">90</span>&deg;</output></div></div>
}

func ExampleMultiCombobox() {
	render(ui.MultiCombobox(ui.MultiComboboxProps{ID: "teams", Name: "teams", Label: "Teams", Options: []ui.Option{{Value: "web", Label: "Web"}}, Values: []string{"web"}}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" data-name="teams" data-remove-label="Remove" id="teams-field" x-bind="root" x-data="goshMultiCombobox"><label class="gosh-label" for="teams">Teams</label><ul class="flex flex-wrap gap-2 empty:hidden" x-ref="chosen" aria-live="polite"><li class="gosh-tag"><span>Web</span> <input type="hidden" name="teams" value="web"> <button type="button" class="gosh-link gosh-close" aria-label="Remove Web" x-bind="remove" hidden>&times;</button></li></ul><template x-ref="template"><li class="gosh-tag"><span></span> <input type="hidden" name="teams" value=""> <button type="button" class="gosh-link gosh-close" aria-label="Remove " x-bind="remove" hidden>&times;</button></li></template><div class="gosh-combobox"><input aria-autocomplete="list" aria-controls="teams-list" aria-expanded="false" autocomplete="off" class="gosh-input" data-choice-error="Choose an option from the list." id="teams" name="teams-query" role="combobox" type="text" x-bind="input" x-ref="input"><ul x-ref="list" x-bind="list" role="listbox" class="gosh-listbox" id="teams-list" aria-label="Teams" hidden><li role="option" class="gosh-option" id="teams-list-0" data-value="web" aria-selected="false">Web</li></ul><p class="gosh-help text-muted" role="status" x-ref="status" data-text="No results" data-max-text="No more choices allowed."></p></div></div>
}

func ExampleScatterChart() {
	render(ui.ScatterChart(ui.ScatterChartProps{ID: "sizes", Label: "Sizes", XLabel: "Height", YLabel: "Weight", Series: []ui.ScatterSeries{{Name: "Adults", Points: []ui.XY{{X: 170, Y: 65}}}}}))
	// Output:
	// <figure class="gosh-plot" id="sizes"><figcaption class="gosh-label">Sizes</figcaption><ul class="gosh-plot-legend"><li><span class="gosh-plot-name"><svg class="gosh-marker-key text-primary" viewBox="-2 -2 4 4" aria-hidden="true" focusable="false"><path class="gosh-marker" d="M-1.4 0 A1.4 1.4 0 1 0 1.4 0 A1.4 1.4 0 1 0 -1.4 0Z"></path></svg> <span>Adults</span></span></li></ul><p class="gosh-help text-muted" aria-hidden="true">Weight</p><div class="gosh-plot-area gosh-scatter" aria-hidden="true"><div class="gosh-plot-axis"><span>65</span> <span>65</span></div><svg viewBox="0 0 100 60" focusable="false"><path class="gosh-plot-grid" d="M0 3H100M0 57H100"></path> <g class="text-primary" data-gosh-series="1" data-gosh-name="Adults"><title>Adults</title><path class="gosh-marker" d="M48.6 30 A1.4 1.4 0 1 0 51.4 30 A1.4 1.4 0 1 0 48.6 30Z"></path></g></svg><div class="gosh-plot-ends"><span>170</span> <span>Height</span> <span>170</span></div></div><details class="gosh-plot-data"><summary id="sizes-data">Data</summary><div class="gosh-plot-table" role="group" aria-label="Sizes" tabindex="0"><table><caption class="sr-only">Sizes</caption> <thead><tr><th scope="col">Series</th><th scope="col">Height</th><th scope="col">Weight</th></tr></thead> <tbody><tr><th scope="row">Adults</th><td>170</td><td>65</td></tr></tbody></table></div></details></figure>
}

func ExampleRadarChart() {
	render(ui.RadarChart(ui.RadarChartProps{ID: "skills", Label: "Skills", Categories: []string{"Go", "HTML", "CSS"}, Series: []ui.ChartSeries{{Name: "Ana", Values: []float64{9, 7, 5}}}}))
	// Output:
	// <figure class="gosh-plot" id="skills"><figcaption class="gosh-label">Skills</figcaption><ul class="gosh-plot-legend"><li><span class="gosh-plot-name"><svg class="gosh-series-key text-primary gosh-series-1" viewBox="0 0 24 4" aria-hidden="true" focusable="false"><line x1="0" y1="2" x2="24" y2="2"></line></svg> <span>Ana</span></span></li></ul><svg class="gosh-radar" viewBox="-75 -52 150 104" aria-hidden="true" focusable="false"><polygon class="gosh-radar-grid" points="0,-20 17.32,10 -17.32,10"></polygon> <polygon class="gosh-radar-grid" points="0,-40 34.64,20 -34.64,20"></polygon> <path class="gosh-radar-grid" d="M0 0L0 -40"></path> <text x="0" y="-45.6" text-anchor="middle" dominant-baseline="middle">Go</text> <path class="gosh-radar-grid" d="M0 0L34.64 20"></path> <text x="39.49" y="22.8" text-anchor="start" dominant-baseline="middle">HTML</text> <path class="gosh-radar-grid" d="M0 0L-34.64 20"></path> <text x="-39.49" y="22.8" text-anchor="end" dominant-baseline="middle">CSS</text> <g class="text-primary gosh-series-1" data-gosh-series="1" data-gosh-name="Ana"><title>Ana</title><polygon points="0,-40 26.94,15.56 -19.25,11.11"></polygon></g></svg><details class="gosh-plot-data"><summary id="skills-data">Data</summary><div class="gosh-plot-table" role="group" aria-label="Skills" tabindex="0"><table><caption class="sr-only">Skills</caption> <thead><tr><th scope="col">Category</th><th scope="col">Ana</th></tr></thead> <tbody><tr><th scope="row">Go</th><td>9</td></tr><tr><th scope="row">HTML</th><td>7</td></tr><tr><th scope="row">CSS</th><td>5</td></tr></tbody></table></div></details></figure>
}

func ExampleHeatmap() {
	render(ui.Heatmap(ui.HeatmapProps{Label: "Load", Columns: []string{"Mon"}, Rows: []string{"Morning"}, Values: [][]float64{{3}}}))
	// Output:
	// <div class="gosh-heatmap"><div class="gosh-table-scroll" role="group" aria-label="Load" tabindex="0"><table><caption class="gosh-label">Load</caption> <thead><tr><td></td><th scope="col">Mon</th></tr></thead> <tbody><tr><th scope="row">Morning</th><td class="gosh-heat-0">3</td></tr></tbody></table></div></div>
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
	// <figure class="gosh-donut"><figcaption class="gosh-label">Sales</figcaption><svg viewBox="0 0 36 36" aria-hidden="true" focusable="false"><circle class="text-primary" cx="18" cy="18" r="14" pathLength="100" stroke-dasharray="74.2 100" stroke-dashoffset="0" transform="rotate(-90 18 18)"></circle><circle class="text-info" cx="18" cy="18" r="14" pathLength="100" stroke-dasharray="24.2 100" stroke-dashoffset="-75" transform="rotate(-90 18 18)"></circle></svg><ul><li><svg class="gosh-donut-key text-primary" viewBox="0 0 1 1" aria-hidden="true" focusable="false"><rect width="1" height="1"></rect></svg> <span>North</span> <span class="text-muted">3 (75%)</span></li><li><svg class="gosh-donut-key text-info" viewBox="0 0 1 1" aria-hidden="true" focusable="false"><rect width="1" height="1"></rect></svg> <span>South</span> <span class="text-muted">1 (25%)</span></li></ul></figure>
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
