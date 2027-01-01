package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
)

func on(month time.Month, day int) time.Time {
	return time.Date(2027, month, day, 0, 0, 0, 0, time.UTC)
}

func monthURL(m time.Time) string { return "/calendar?month=" + m.Format("2006-01") }

func TestCalendar(t *testing.T) {
	props := CalendarProps{ID: "due", Name: "due", Label: "Due", Month: on(1, 15), Selected: on(1, 2), Today: on(1, 1), Max: on(1, 20)}
	plain := Calendar(props)
	assertContains(t, plain, `id="due-field"`, `x-data="goshCalendar"`, `January 2027`,
		`aria-label="2 January 2027" checked`, `aria-current="date"`, `id="due-2027-01-31"`, `>Su</th>`)
	assertContainsNone(t, plain, "hx-get", `type="hidden"`)
	got := render(t, plain)
	// 1 January 2027 is a Friday: five empty cells, then 31 days and six more.
	if n := strings.Count(got, "<td>"); n != 42 {
		t.Errorf("%d cells", n)
	}
	if n := strings.Count(got, " disabled"); n != 11 {
		t.Errorf("%d disabled days, want the 11 after Max", n)
	}

	props.URL, props.WeekStart = monthURL, time.Monday
	assertContains(t, Calendar(props), `hx-get="/calendar?month=2026-12"`, `hx-target="#due-field"`, `hx-include="#due-field"`, `<th scope="col" abbr="Monday">Mo</th><`)

	// A day of another month is kept in a hidden input, even when required.
	props.Month, props.Max, props.Required = on(2, 1), time.Time{}, true
	other := Calendar(props)
	assertContains(t, other, `<input type="hidden" name="due" value="2027-01-02">`)
	assertContainsNone(t, other, " required")
}

func TestCalendarRejects(t *testing.T) {
	calendar := func(change func(*CalendarProps)) templ.Component {
		props := CalendarProps{ID: "c", Name: "c", Label: "C", Month: on(1, 1)}
		change(&props)
		return Calendar(props)
	}
	assertInvalid(t, map[string]templ.Component{
		"month":    calendar(func(p *CalendarProps) { p.Month = time.Time{} }),
		"range":    calendar(func(p *CalendarProps) { p.Min, p.Max = on(2, 1), on(1, 1) }),
		"outside":  calendar(func(p *CalendarProps) { p.Max, p.Selected = on(1, 1), on(1, 2) }),
		"weekdays": calendar(func(p *CalendarProps) { p.Weekdays = []string{"a"} }),
		"start":    calendar(func(p *CalendarProps) { p.WeekStart = 7 }),
		"reserved": calendar(func(p *CalendarProps) { p.Attrs = templ.Attributes{"x-data": "a"} }),
	})
}

func TestDatePicker(t *testing.T) {
	native := DatePicker(DatePickerProps{ID: "d", Name: "d", Label: "D", Value: on(1, 2), Min: on(1, 1)})
	assertContains(t, native, `type="date"`, `value="2027-01-02"`, `min="2027-01-01"`)
	assertContainsNone(t, native, "x-data", "popover", "max=")
	assertContains(t, DatePicker(DatePickerProps{ID: "d", Name: "d", Label: "D", CalendarURL: "/c", ValidateURL: "/v"}),
		`x-data="goshDatePicker"`, `popovertarget="d-popover"`, `aria-label="Open calendar"`, `hx-get="/c"`, `hx-post="/v"`)
	assertInvalid(t, map[string]templ.Component{
		"range":    DatePicker(DatePickerProps{ID: "d", Name: "d", Label: "D", Value: on(1, 1), Min: on(1, 2)}),
		"reserved": DatePicker(DatePickerProps{ID: "d", Name: "d", Label: "D", Attrs: templ.Attributes{"type": "text"}}),
	})
}

func TestListbox(t *testing.T) {
	options := []Option{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}
	props := ListboxProps{ID: "l", Name: "l", Label: "L", Options: options, Values: []string{"b"}}
	assertContains(t, Listbox(props), `size="5"`, `<option value="b" selected>B</option>`)
	props.Multiple, props.CountLabel, props.Size = true, "selected", 3
	assertContains(t, Listbox(props), ` multiple`, `size="3"`, `x-data="goshSelected"`, `x-text="chosen"`)
	assertInvalid(t, map[string]templ.Component{
		"unknown": Listbox(ListboxProps{ID: "l", Name: "l", Label: "L", Options: options, Values: []string{"z"}}),
		"many":    Listbox(ListboxProps{ID: "l", Name: "l", Label: "L", Options: options, Values: []string{"a", "b"}}),
		"size":    Listbox(ListboxProps{ID: "l", Name: "l", Label: "L", Options: options, Size: 1}),
		"count":   Listbox(ListboxProps{ID: "l", Name: "l", Label: "L", Options: options, CountLabel: "c"}),
	})
}

func TestTreeView(t *testing.T) {
	tree := TreeView(TreeViewProps{Label: "Files", Nodes: []TreeNode{
		{Label: "src", Open: true, Children: []TreeNode{{Label: "main.go", Href: "/main", Current: true}}},
		{Label: "lazy", Source: "/nodes"},
		{Label: "note"},
	}})
	assertContains(t, tree, `aria-label="Files"`, `<details open>`, `aria-current="page"`, `hx-get="/nodes"`, `x-data="goshLazy"`, `<span class="gosh-tree-item">note</span>`)
	assertContains(t, TreeNodes([]TreeNode{{Label: "a"}}), `<ul><li>`)
	branch := func(node TreeNode) templ.Component {
		return TreeView(TreeViewProps{Label: "t", Nodes: []TreeNode{node}})
	}
	assertInvalid(t, map[string]templ.Component{
		"label":    branch(TreeNode{}),
		"both":     branch(TreeNode{Label: "a", Href: "/a", Source: "/b"}),
		"children": branch(TreeNode{Label: "a", Source: "/b", Children: []TreeNode{{Label: "c"}}}),
		"external": TreeNodes([]TreeNode{{Label: "a", Href: "https://evil.example"}}),
		"deep":     branch(TreeNode{Label: "a", Children: []TreeNode{{}}}),
	})
}

func TestFloating(t *testing.T) {
	card := HoverCard(HoverCardProps{ID: "h", Href: "/u", Source: "/card"})
	assertContains(t, card, `aria-describedby="h"`, `hx-get="/card"`, `focusin from:closest .gosh-hover-card once`)
	// Empty until loaded, so that CSS does not show it.
	assertContains(t, card, `hx-trigger="mouseenter from:closest .gosh-hover-card once, focusin from:closest .gosh-hover-card once" id="h"></span>`)
	assertContains(t, ToggleTip(ToggleTipProps{ID: "tt", Label: "About", Text: "More."}), `popovertarget="tt"`, `popover="auto"`, `aria-label="About"`)
	assertContains(t, ActionBar(ActionBarProps{Name: "row", Label: "Actions"}), `data-name="row"`, `role="region"`, `x-bind="bar"`)
	assertInvalid(t, map[string]templ.Component{
		"content":  HoverCard(HoverCardProps{ID: "h", Href: "/u"}),
		"external": HoverCard(HoverCardProps{ID: "h", Href: "//evil.example", Source: "/c"}),
		"tip":      ToggleTip(ToggleTipProps{ID: "t", Label: "a"}),
		"bar":      ActionBar(ActionBarProps{Label: "a"}),
	})
}

func TestPanels(t *testing.T) {
	content := templ.Raw("c")
	assertContains(t, Carousel(CarouselProps{ID: "c", Label: "Photos", Slides: []Slide{{Label: "One", Content: content}, {Label: "Two", Source: "/s"}}}),
		`aria-roledescription="carousel"`, `aria-label="Two"`, `hx-trigger="intersect once"`, `hx-swap="innerHTML"`)
	swatch := ColorSwatch(ColorSwatchProps{Color: "#005fcc", Label: "Blue"})
	assertContains(t, swatch, `fill="#005fcc"`, `role="img"`, `aria-label="Blue"`)
	assertContainsNone(t, swatch, "style=")
	assertContains(t, ScrollArea(ScrollAreaProps{Label: "Log", Class: "max-h-96", NextURL: "/next"}), `gosh-scroll-area max-h-96`, `tabindex="0"`, `hx-get="/next"`)
	assertContains(t, Splitter(SplitterProps{ID: "s", Label: "Resize", Start: content, End: content, Size: 30, Name: "w", SaveURL: "/w"}),
		`role="separator"`, `aria-valuenow="30"`, `data-size="30"`, `value="30"`, `hx-post="/w"`)
	assertInvalid(t, map[string]templ.Component{
		"slides": Carousel(CarouselProps{ID: "c", Label: "a"}),
		"slide":  Carousel(CarouselProps{ID: "c", Label: "a", Slides: []Slide{{Label: "x"}}}),
		"color":  ColorSwatch(ColorSwatchProps{Color: "red", Label: "a"}),
		"url":    ColorSwatch(ColorSwatchProps{Color: "url(#a)", Label: "a"}),
		"scroll": ScrollArea(ScrollAreaProps{}),
		"more":   ScrollMore(""),
		"size":   Splitter(SplitterProps{ID: "s", Label: "a", Start: content, End: content, Size: 95}),
		"name":   Splitter(SplitterProps{ID: "s", Label: "a", Start: content, End: content, SaveURL: "/w"}),
	})
}
