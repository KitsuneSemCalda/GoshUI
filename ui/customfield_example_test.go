package ui_test

import "github.com/KitsuneSemCalda/GoshUI/ui"

func ExampleIcon() {
	render(ui.Icon(ui.IconProps{Label: "Favorite"}))
	// Output:
	// <svg viewBox="0 0 24 24" focusable="false" aria-label="Favorite" class="gosh-glyph size-5" fill="currentColor" role="img"></svg>
}

func ExampleField() {
	render(ui.Field(ui.FieldProps{ID: "time", Name: "time", Label: "Time"}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="time-field"><label class="gosh-label" for="time">Time</label></div>
}

func ExamplePieChart() {
	render(ui.PieChart(ui.DonutChartProps{Label: "Sales", Points: points}))
	// Output:
	// <figure class="gosh-donut gosh-pie"><figcaption class="gosh-label">Sales</figcaption><svg viewBox="0 0 36 36" aria-hidden="true" focusable="false"><circle class="text-primary" cx="18" cy="18" r="8" pathLength="100" stroke-dasharray="74.2 100" stroke-dashoffset="0" transform="rotate(-90 18 18)"></circle><circle class="text-info" cx="18" cy="18" r="8" pathLength="100" stroke-dasharray="24.2 100" stroke-dashoffset="-75" transform="rotate(-90 18 18)"></circle></svg><ul><li><svg class="gosh-donut-key text-primary" viewBox="0 0 1 1" aria-hidden="true" focusable="false"><rect width="1" height="1"></rect></svg> <span>North</span> <span class="text-muted">3 (75%)</span></li><li><svg class="gosh-donut-key text-info" viewBox="0 0 1 1" aria-hidden="true" focusable="false"><rect width="1" height="1"></rect></svg> <span>South</span> <span class="text-muted">1 (25%)</span></li></ul></figure>
}

func ExampleSelectField_styled() {
	render(ui.SelectField(ui.SelectFieldProps{ID: "plan", Name: "plan", Label: "Plan", Styled: true, Options: []ui.Option{{Value: "free", Label: "Free"}}}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="plan-field"><label class="gosh-label" for="plan">Plan</label> <select class="gosh-input gosh-select" id="plan" name="plan"><option value="free">Free</option></select></div>
}
