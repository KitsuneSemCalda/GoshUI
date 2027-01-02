package ui_test

import (
	"time"

	"github.com/KitsuneSemCalda/GoshUI/ui"
	"github.com/a-h/templ"
)

func ExampleCalendar() {
	render(ui.Calendar(ui.CalendarProps{
		ID: "due", Name: "due", Label: "Due date",
		Month: time.Date(2027, time.February, 1, 0, 0, 0, 0, time.UTC),
		// Only the first day can be chosen, to keep this short.
		Unavailable: func(d time.Time) bool { return d.Day() > 1 },
	}))
	// Output:
	// <fieldset class="flex flex-col gap-stack-xs gosh-fieldset gosh-calendar" id="due-field" x-bind="grid" x-data="goshCalendar"><legend class="gosh-label">Due date</legend><div class="flex items-center justify-between gap-2"><span class="font-medium" aria-live="polite">February 2027</span> </div><table class="gosh-days"><thead><tr><th scope="col" abbr="Sunday">Su</th><th scope="col" abbr="Monday">Mo</th><th scope="col" abbr="Tuesday">Tu</th><th scope="col" abbr="Wednesday">We</th><th scope="col" abbr="Thursday">Th</th><th scope="col" abbr="Friday">Fr</th><th scope="col" abbr="Saturday">Sa</th></tr></thead> <tbody><tr><td></td><td><label class="gosh-day"><input aria-label="1 February 2027" class="gosh-overlaid" id="due-2027-02-01" name="due" type="radio" value="2027-02-01"> <span aria-hidden="true">1</span></label></td><td><label class="gosh-day"><input aria-label="2 February 2027" class="gosh-overlaid" disabled id="due-2027-02-02" name="due" type="radio" value="2027-02-02"> <span aria-hidden="true">2</span></label></td><td><label class="gosh-day"><input aria-label="3 February 2027" class="gosh-overlaid" disabled id="due-2027-02-03" name="due" type="radio" value="2027-02-03"> <span aria-hidden="true">3</span></label></td><td><label class="gosh-day"><input aria-label="4 February 2027" class="gosh-overlaid" disabled id="due-2027-02-04" name="due" type="radio" value="2027-02-04"> <span aria-hidden="true">4</span></label></td><td><label class="gosh-day"><input aria-label="5 February 2027" class="gosh-overlaid" disabled id="due-2027-02-05" name="due" type="radio" value="2027-02-05"> <span aria-hidden="true">5</span></label></td><td><label class="gosh-day"><input aria-label="6 February 2027" class="gosh-overlaid" disabled id="due-2027-02-06" name="due" type="radio" value="2027-02-06"> <span aria-hidden="true">6</span></label></td></tr><tr><td><label class="gosh-day"><input aria-label="7 February 2027" class="gosh-overlaid" disabled id="due-2027-02-07" name="due" type="radio" value="2027-02-07"> <span aria-hidden="true">7</span></label></td><td><label class="gosh-day"><input aria-label="8 February 2027" class="gosh-overlaid" disabled id="due-2027-02-08" name="due" type="radio" value="2027-02-08"> <span aria-hidden="true">8</span></label></td><td><label class="gosh-day"><input aria-label="9 February 2027" class="gosh-overlaid" disabled id="due-2027-02-09" name="due" type="radio" value="2027-02-09"> <span aria-hidden="true">9</span></label></td><td><label class="gosh-day"><input aria-label="10 February 2027" class="gosh-overlaid" disabled id="due-2027-02-10" name="due" type="radio" value="2027-02-10"> <span aria-hidden="true">10</span></label></td><td><label class="gosh-day"><input aria-label="11 February 2027" class="gosh-overlaid" disabled id="due-2027-02-11" name="due" type="radio" value="2027-02-11"> <span aria-hidden="true">11</span></label></td><td><label class="gosh-day"><input aria-label="12 February 2027" class="gosh-overlaid" disabled id="due-2027-02-12" name="due" type="radio" value="2027-02-12"> <span aria-hidden="true">12</span></label></td><td><label class="gosh-day"><input aria-label="13 February 2027" class="gosh-overlaid" disabled id="due-2027-02-13" name="due" type="radio" value="2027-02-13"> <span aria-hidden="true">13</span></label></td></tr><tr><td><label class="gosh-day"><input aria-label="14 February 2027" class="gosh-overlaid" disabled id="due-2027-02-14" name="due" type="radio" value="2027-02-14"> <span aria-hidden="true">14</span></label></td><td><label class="gosh-day"><input aria-label="15 February 2027" class="gosh-overlaid" disabled id="due-2027-02-15" name="due" type="radio" value="2027-02-15"> <span aria-hidden="true">15</span></label></td><td><label class="gosh-day"><input aria-label="16 February 2027" class="gosh-overlaid" disabled id="due-2027-02-16" name="due" type="radio" value="2027-02-16"> <span aria-hidden="true">16</span></label></td><td><label class="gosh-day"><input aria-label="17 February 2027" class="gosh-overlaid" disabled id="due-2027-02-17" name="due" type="radio" value="2027-02-17"> <span aria-hidden="true">17</span></label></td><td><label class="gosh-day"><input aria-label="18 February 2027" class="gosh-overlaid" disabled id="due-2027-02-18" name="due" type="radio" value="2027-02-18"> <span aria-hidden="true">18</span></label></td><td><label class="gosh-day"><input aria-label="19 February 2027" class="gosh-overlaid" disabled id="due-2027-02-19" name="due" type="radio" value="2027-02-19"> <span aria-hidden="true">19</span></label></td><td><label class="gosh-day"><input aria-label="20 February 2027" class="gosh-overlaid" disabled id="due-2027-02-20" name="due" type="radio" value="2027-02-20"> <span aria-hidden="true">20</span></label></td></tr><tr><td><label class="gosh-day"><input aria-label="21 February 2027" class="gosh-overlaid" disabled id="due-2027-02-21" name="due" type="radio" value="2027-02-21"> <span aria-hidden="true">21</span></label></td><td><label class="gosh-day"><input aria-label="22 February 2027" class="gosh-overlaid" disabled id="due-2027-02-22" name="due" type="radio" value="2027-02-22"> <span aria-hidden="true">22</span></label></td><td><label class="gosh-day"><input aria-label="23 February 2027" class="gosh-overlaid" disabled id="due-2027-02-23" name="due" type="radio" value="2027-02-23"> <span aria-hidden="true">23</span></label></td><td><label class="gosh-day"><input aria-label="24 February 2027" class="gosh-overlaid" disabled id="due-2027-02-24" name="due" type="radio" value="2027-02-24"> <span aria-hidden="true">24</span></label></td><td><label class="gosh-day"><input aria-label="25 February 2027" class="gosh-overlaid" disabled id="due-2027-02-25" name="due" type="radio" value="2027-02-25"> <span aria-hidden="true">25</span></label></td><td><label class="gosh-day"><input aria-label="26 February 2027" class="gosh-overlaid" disabled id="due-2027-02-26" name="due" type="radio" value="2027-02-26"> <span aria-hidden="true">26</span></label></td><td><label class="gosh-day"><input aria-label="27 February 2027" class="gosh-overlaid" disabled id="due-2027-02-27" name="due" type="radio" value="2027-02-27"> <span aria-hidden="true">27</span></label></td></tr><tr><td><label class="gosh-day"><input aria-label="28 February 2027" class="gosh-overlaid" disabled id="due-2027-02-28" name="due" type="radio" value="2027-02-28"> <span aria-hidden="true">28</span></label></td><td></td><td></td><td></td><td></td><td></td><td></td></tr></tbody></table></fieldset>
}

func ExampleDatePicker() {
	render(ui.DatePicker(ui.DatePickerProps{ID: "birth", Name: "birth", Label: "Birth date"}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="birth-field"><label class="gosh-label" for="birth">Birth date</label><div class="flex items-center gap-2"><input class="gosh-input" id="birth" name="birth" type="date"> </div></div>
}

func ExampleListbox() {
	render(ui.Listbox(ui.ListboxProps{
		ID: "team", Name: "team", Label: "Team", Multiple: true,
		Options: []ui.Option{{Value: "core", Label: "Core"}},
	}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="team-field"><label class="gosh-label" for="team">Team</label> <select class="gosh-input gosh-list-select" id="team" multiple name="team" size="5"><option value="core">Core</option></select></div>
}

func ExampleTreeView() {
	render(ui.TreeView(ui.TreeViewProps{Label: "Files", Nodes: []ui.TreeNode{
		{Label: "docs", Children: []ui.TreeNode{{Label: "Guide", Href: "/guide"}}},
	}}))
	// Output:
	// <ul aria-label="Files" class="gosh-tree" x-bind="tree" x-data="goshTree"><li><details><summary class="gosh-tree-item">docs</summary> <ul><li><a class="gosh-tree-item gosh-link" href="/guide">Guide</a></li></ul></details></li></ul>
}

func ExampleTreeNodes() {
	render(ui.TreeNodes([]ui.TreeNode{{Label: "README.md"}}))
	// Output:
	// <ul><li><span class="gosh-tree-item">README.md</span></li></ul>
}

func ExampleHoverCard() {
	render(ui.HoverCard(ui.HoverCardProps{ID: "ana", Href: "/users/ana", Source: "/users/ana/card"}), templ.Raw("Ana"))
	// Output:
	// <span class="gosh-hover-card" x-data="goshTooltip" x-bind="root"><a href="/users/ana" aria-describedby="ana" class="gosh-link underline">Ana</a> <span class="gosh-card-preview" hx-get="/users/ana/card" hx-push-url="false" hx-swap="innerHTML" hx-target="this" hx-trigger="mouseenter from:closest .gosh-hover-card once, focusin from:closest .gosh-hover-card once" id="ana"></span></span>
}

func ExampleToggleTip() {
	render(ui.ToggleTip(ui.ToggleTipProps{ID: "plan-tip", Label: "About plans", Text: "Billed monthly."}))
	// Output:
	// <button aria-label="About plans" class="gosh-button gosh-icon-button border-transparent text-foreground hover:bg-surface min-h-control-sm text-sm min-w-control-sm px-0" popovertarget="plan-tip" type="button"><span class="gosh-icon" aria-hidden="true"><span aria-hidden="true">&#9432;</span></span> </button><div id="plan-tip" class="gosh-popover gosh-toggle-tip" popover="auto">Billed monthly.</div>
}

func ExampleActionBar() {
	render(ui.ActionBar(ui.ActionBarProps{Name: "user", Label: "Selected users"}), templ.Raw("..."))
	// Output:
	// <div x-data="goshActionBar" data-name="user"><span class="sr-only" role="status" x-text="announcement"></span><div aria-label="Selected users" class="gosh-action-bar" role="region" x-bind="bar"><p class="text-sm font-medium" x-bind="counted" hidden><span x-text="count"></span> selected</p>...<button type="button" class="gosh-link underline" x-bind="clear" hidden>Clear</button></div></div>
}

func ExampleCarousel() {
	render(ui.Carousel(ui.CarouselProps{ID: "tour", Label: "Tour", Slides: []ui.Slide{
		{Label: "Welcome", Content: templ.Raw("...")},
	}}))
	// Output:
	// <div aria-label="Tour" aria-roledescription="carousel" class="gosh-carousel" id="tour" role="region" x-data="goshCarousel"><div class="gosh-slides" x-ref="slides" tabindex="0"><div aria-label="Welcome" aria-roledescription="slide" class="gosh-slide" role="group">...</div></div><div class="flex justify-center gap-2" x-bind="controls" hidden><button type="button" class="gosh-button gosh-calendar-move" x-bind="previous" aria-label="Previous slide">&lsaquo;</button> <button type="button" class="gosh-button gosh-calendar-move" x-bind="next" aria-label="Next slide">&rsaquo;</button></div></div>
}

func ExampleColorSwatch() {
	render(ui.ColorSwatch(ui.ColorSwatchProps{Color: "#005fcc", Label: "Blue"}))
	// Output:
	// <span aria-label="Blue" class="gosh-swatch" role="img"><svg viewBox="0 0 1 1" aria-hidden="true" focusable="false"><rect width="1" height="1" fill="#005fcc"></rect></svg> </span>
}

func ExampleScrollArea() {
	render(ui.ScrollArea(ui.ScrollAreaProps{Label: "Activity"}), templ.Raw("..."))
	// Output:
	// <div aria-label="Activity" class="gosh-scroll-area max-h-64" role="region" tabindex="0">...</div>
}

func ExampleScrollMore() {
	render(ui.ScrollMore("/activity?page=2"))
	// Output:
	// <div class="flex justify-center p-2" hx-get="/activity?page=2" hx-push-url="false" hx-swap="outerHTML" hx-target="this" hx-trigger="intersect once"><span role="status"><span class="gosh-spinner" aria-hidden="true"></span> <span class="sr-only">Loading</span></span></div>
}

func ExampleSplitter() {
	render(ui.Splitter(ui.SplitterProps{ID: "mail", Label: "Resize the list", Start: templ.Raw("List"), End: templ.Raw("Message")}))
	// Output:
	// <div class="gosh-splitter" data-size="50" id="mail" x-data="goshSplitter"><div class="gosh-pane" x-ref="start"><div id="mail-start">List</div></div><div class="gosh-handle" role="separator" tabindex="0" aria-orientation="vertical" aria-label="Resize the list" aria-controls="mail-start" aria-valuemin="10" aria-valuemax="90" aria-valuenow="50" x-bind="handle" hidden></div><div class="gosh-pane">Message</div></div>
}
