package ui_test

import (
	"github.com/KitsuneSemCalda/GoshUI/ui"
	"github.com/a-h/templ"
)

func ExampleTheme() {
	render(ui.Theme(ui.ThemeProps{Mode: ui.ThemeDark}),
		ui.Text(ui.TextProps{Style: ui.TextStyleOverline}))
	// Output:
	// <div class="gosh-theme" data-theme="dark"><p class="gosh-type-overline text-foreground"></p></div>
}

func ExampleFlex() {
	render(ui.Flex(ui.FlexProps{Wrap: true, Gap: ui.GapSm}), templ.Raw("<p>One</p>"))
	// Output:
	// <div class="flex flex-row flex-wrap gap-stack-sm"><p>One</p></div>
}

func ExampleMark() {
	render(ui.Mark(ui.SlotProps{}), templ.Raw("here"))
	// Output:
	// <mark class="gosh-mark">here</mark>
}

func ExampleEm() {
	render(ui.Em(ui.SlotProps{}), templ.Raw("really"))
	// Output:
	// <em>really</em>
}

func ExampleCheckmark() {
	render(ui.Checkmark(ui.SelectionMarkProps{Checked: true}))
	// Output:
	// <div aria-hidden="true" class="gosh-checkmark size-5" data-state="checked"></div>
}
