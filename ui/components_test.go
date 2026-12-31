package ui

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func assertContains(t *testing.T, c templ.Component, wants ...string) {
	t.Helper()
	got := render(t, c)
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}

func pageURL(n int) string { return "?page=" + strconv.Itoa(n) }

var options = []Option{{Value: "br", Label: "Brazil"}, {Value: "pt", Label: "Portugal", Disabled: true}}

func TestTypography(t *testing.T) {
	assertContains(t, Heading(HeadingProps{}), `<h2 class="gosh-heading text-xl">`)
	assertContains(t, Heading(HeadingProps{Level: H1, Class: "text-lg"}), `<h1 class="gosh-heading text-lg">`)
	assertContains(t, Text(TextProps{}), `<p class="text-base text-foreground">`)
	assertContains(t, Text(TextProps{As: TextSpan, Size: TextSm, Tone: ToneMuted}), `<span class="text-sm text-muted">`)
	assertContains(t, Link(LinkProps{Href: "/a", Current: true}), `<a href="/a" aria-current="page" class="gosh-link underline">`)
	assertContains(t, ButtonLink(LinkProps{Href: "/a"}, Outline, ButtonSm), `href="/a"`, "gosh-button border-border")
}

func TestUnsafeURLs(t *testing.T) {
	const unsafe = "javascript:alert(1)"
	for name, c := range map[string]templ.Component{
		"link":       Link(LinkProps{Href: unsafe}),
		"breadcrumb": Breadcrumb(NavProps{Items: []NavItem{{Label: "a", Href: unsafe}}}),
		"tabs":       TabNav(NavProps{Items: []NavItem{{Label: "a", Href: unsafe}}}),
		"pagination": Pagination(PaginationProps{Page: 1, Pages: 2, URL: func(int) string { return unsafe }}),
		"avatar":     Avatar(AvatarProps{Name: "a", Src: unsafe}),
	} {
		if got := render(t, c); strings.Contains(got, "javascript:") {
			t.Errorf("%s: unsafe URL in %s", name, got)
		}
	}
}

func TestLayout(t *testing.T) {
	assertContains(t, Container(ContainerProps{}), `class="mx-auto w-full px-4 max-w-5xl"`)
	assertContains(t, Container(ContainerProps{As: AsMain, Size: ContainerSm, Class: "mx-0"}), `<main class="w-full px-4 max-w-xl mx-0">`)
	assertContains(t, Grid(GridProps{Columns: TwoColumns, Gap: GapSm}), `class="grid grid-cols-1 sm:grid-cols-2 gap-stack-sm"`)
	assertContains(t, Separator(SlotProps{}), `<hr class="gosh-separator">`)
	assertContains(t, Card(CardProps{As: AsArticle}), `<article class="gosh-card">`)
	assertContains(t, CardHeader(SlotProps{}), `<header class="gosh-card-header">`)
	assertContains(t, CardBody(SlotProps{}), `<div class="gosh-card-body">`)
	assertContains(t, CardFooter(SlotProps{}), `<footer class="gosh-card-footer">`)
}

func TestFormFields(t *testing.T) {
	area := TextareaFieldProps{ID: "bio", Name: "bio", Label: "Bio", Value: "\n</textarea>", Error: "Too long"}
	assertContains(t, TextareaField(area), `id="bio-field"`, `<label class="gosh-label" for="bio">Bio</label>`,
		"\n\n&lt;/textarea&gt;</textarea>", `aria-describedby="bio-error"`, `aria-invalid="true"`)

	assertContains(t, SelectField(SelectFieldProps{ID: "c", Name: "c", Label: "Country", Options: options, Value: "br", Placeholder: "Pick"}),
		`<option value="">Pick</option>`, `<option value="br" selected>Brazil</option>`, `<option value="pt" disabled>Portugal</option>`)

	box := CheckboxProps{ID: "ok", Name: "ok", Label: "Accept", Checked: true, Help: "Required"}
	assertContains(t, Checkbox(box), `aria-describedby="ok-help"`, "checked", `type="checkbox"`, `class="gosh-check"`)
	assertContains(t, Switch(box), `role="switch"`, `class="gosh-switch"`)

	assertContains(t, RadioGroup(RadioGroupProps{ID: "c", Name: "c", Label: "Country", Options: options, Value: "br", Error: "No"}),
		`<fieldset aria-describedby="c-error" class="flex flex-col gap-stack-xs" id="c-field">`,
		`<legend class="gosh-label">Country</legend>`,
		`<input aria-invalid="true" checked class="gosh-check" id="c-0" name="c" type="radio" value="br">`,
		`<label for="c-1">Portugal</label>`)
}

func TestFeedback(t *testing.T) {
	assertContains(t, Alert(AlertProps{}), `class="gosh-alert border-info text-info" role="status"`)
	assertContains(t, Alert(AlertProps{Status: StatusDanger}), `role="alert"`)
	assertContains(t, Badge(BadgeProps{Status: StatusSuccess}), `<span class="gosh-badge border-success text-success">`)
	assertContains(t, Spinner(SpinnerProps{}), `role="status"`, `<span class="sr-only">Loading</span>`)
	assertContains(t, Progress(ProgressProps{Label: "Upload", Value: 3, Max: 4}), `aria-label="Upload"`, `max="4" value="3"`)
	assertContains(t, ToastRegion(ToastRegionProps{ID: "toasts"}), `id="toasts"`, `aria-live="polite"`)
	assertContains(t, Toast(ToastProps{Region: "toasts"}), `hx-swap-oob="beforeend:#toasts"`, `aria-label="Dismiss"`, `x-data="goshDismiss"`)
}

func TestOverlays(t *testing.T) {
	assertContains(t, Dialog(DialogProps{ID: "d", Title: "Edit"}),
		`<dialog aria-labelledby="d-title" class="gosh-dialog" id="d">`, `id="d-title">Edit</h2>`,
		`command="close" commandfor="d" aria-label="Close"`)
	assertContains(t, Dialog(DialogProps{ID: "d", Title: "Menu", Placement: PlacementEnd}), "gosh-dialog gosh-drawer")
	assertContains(t, DialogTrigger("d", ButtonProps{}), `command="show-modal" commandfor="d"`, `type="button"`)
	assertContains(t, DialogClose("d", ButtonProps{}), `command="close" commandfor="d"`)
	assertContains(t, Popover(PopoverProps{ID: "p"}), `class="gosh-popover" id="p" popover="auto"`)
	assertContains(t, PopoverTrigger("p", ButtonProps{}), `popovertarget="p"`)
}

func TestNavigationAndData(t *testing.T) {
	items := []NavItem{{Label: "Home", Href: "/"}, {Label: "Users", Href: "/users", Current: true}}
	assertContains(t, Breadcrumb(NavProps{Items: items}), `<nav aria-label="Breadcrumb">`, `href="/users" aria-current="page"`)
	assertContains(t, TabNav(NavProps{Label: "Account", Items: items}), `<nav aria-label="Account">`, "gosh-tab")
	assertContains(t, Pagination(PaginationProps{Page: 2, Pages: 9, URL: pageURL}),
		`rel="prev" href="?page=1"`, `href="?page=2" aria-current="page"`, "&hellip;", `rel="next" href="?page=3"`)
	assertContains(t, Table(TableProps{Caption: "Users"}), `role="region" aria-label="Users" tabindex="0"`,
		`<caption class="sr-only">Users</caption>`)
	assertContains(t, Avatar(AvatarProps{Name: "ana maria souza"}), `role="img" aria-label="ana maria souza"`, ">AS</span>")
	assertContains(t, Avatar(AvatarProps{Name: "Ana", Src: "/a.png", Size: AvatarSm}), `<img src="/a.png" alt="Ana" x-bind="image"`, "size-8")
	assertContains(t, Button(ButtonProps{Variant: Danger}), "bg-danger text-on-danger")
}

func TestPageNumbers(t *testing.T) {
	for _, tt := range []struct {
		page, pages int
		want        []int
	}{
		{1, 1, []int{1}},
		{1, 3, []int{1, 2, 3}},
		{1, 9, []int{1, 2, 0, 9}},
		{4, 9, []int{1, 2, 3, 4, 5, 0, 9}},
		{5, 9, []int{1, 0, 4, 5, 6, 0, 9}},
		{9, 9, []int{1, 0, 8, 9}},
	} {
		if got := pageNumbers(tt.page, tt.pages); !slices.Equal(got, tt.want) {
			t.Errorf("pageNumbers(%d, %d) = %v, want %v", tt.page, tt.pages, got, tt.want)
		}
	}
}

func TestInvalidComponentProps(t *testing.T) {
	for want, c := range map[string]templ.Component{
		"unknown level":         Heading(HeadingProps{Level: 9}),
		"unknown element":       Card(CardProps{As: 99}),
		"unknown columns":       Grid(GridProps{Columns: 9}),
		"unknown status":        Badge(BadgeProps{Status: 9}),
		"Href is required":      Link(LinkProps{}),
		`attribute "href"`:      Link(LinkProps{Href: "/", Attrs: templ.Attributes{"href": "/x"}}),
		"Options is required":   SelectField(SelectFieldProps{ID: "a", Name: "a", Label: "A"}),
		"not one of":            RadioGroup(RadioGroupProps{ID: "a", Name: "a", Label: "A", Options: options, Value: "x"}),
		`attribute "checked"`:   Checkbox(CheckboxProps{ID: "a", Name: "a", Label: "A", Attrs: templ.Attributes{"checked": true}}),
		"Name is required":      TextareaField(TextareaFieldProps{ID: "a", Label: "A"}),
		"Value must be between": Progress(ProgressProps{Label: "a", Value: 101}),
		"Title is required":     Dialog(DialogProps{ID: "d"}),
		"ID must be set":        DialogTrigger("", ButtonProps{}),
		`attribute "command"`:   DialogClose("d", ButtonProps{Attrs: templ.Attributes{"command": "x"}}),
		"unknown variant":       PopoverTrigger("p", ButtonProps{Variant: 9}),
		"Items is required":     TabNav(NavProps{}),
		"Page must be between":  Pagination(PaginationProps{Page: 3, Pages: 2, URL: pageURL}),
		"URL is required":       Pagination(PaginationProps{Page: 1, Pages: 1}),
		"Caption is required":   Table(TableProps{}),
		"name the avatar":       Avatar(AvatarProps{}),
	} {
		var out strings.Builder
		err := c.Render(context.Background(), &out)
		if err == nil || !strings.Contains(err.Error(), want) || out.Len() != 0 {
			t.Errorf("error = %v, output = %q, want error %q", err, out.String(), want)
		}
	}
}

func widgetTabs() TabsProps {
	return TabsProps{ID: "t", Label: "Account", Items: []Tab{{Label: "One", Content: templ.Raw("1")}, {Label: "Two", Content: templ.Raw("2")}}}
}

func TestWidgets(t *testing.T) {
	props := widgetTabs()
	props.Selected = 1
	assertContains(t, Tabs(props), `role="tablist" aria-label="Account"`,
		`x-data="goshTabs"`, `id="t-tab-0" aria-controls="t-panel-0" aria-selected="false" tabindex="-1">One`,
		`id="t-tab-1" aria-controls="t-panel-1" aria-selected="true" tabindex="0">Two`,
		`id="t-panel-0" aria-labelledby="t-tab-0" tabindex="0" hidden>1`)

	lazy := widgetTabs()
	lazy.Items = []Tab{{Label: "Now", Source: "/now"}, {Label: "Later", Source: "/later"}}
	assertContains(t, Tabs(lazy), `hx-get="/now"`, `hx-trigger="load, gosh:show"`, `hx-get="/later"`,
		`hx-trigger="gosh:show"`, "data-gosh-pending", "gosh-spinner")
	assertContains(t, Tooltip(TooltipProps{ID: "tip", Text: "Hint"}, ButtonProps{}),
		`aria-describedby="tip"`, `<span role="tooltip" id="tip">Hint</span>`)
	assertContains(t, Menu(MenuProps{ID: "m", Label: "Actions", Items: []MenuItem{{Label: "Go", Href: "javascript:x"}, {Label: "Do"}}}),
		`popovertarget="m"`, `aria-haspopup="menu"`, `role="menu" aria-labelledby="m-trigger"`,
		`class="gosh-menuitem" role="menuitem" tabindex="-1">Do</button>`, `href="about:invalid`)
	assertContains(t, Combobox(ComboboxProps{ID: "c", Name: "country", Label: "Country", Options: options, Value: "br"}),
		`name="country-query"`, `role="combobox"`, `value="Brazil"`, `aria-controls="c-list"`,
		`<input data-default="br" id="c-value" name="country" type="hidden" value="br" x-ref="value">`, `id="c-list-1" data-value="pt" aria-selected="false" aria-disabled="true">Portugal`)
	assertContains(t, Combobox(ComboboxProps{ID: "c", Name: "city", Label: "City", Source: "/cities"}),
		`data-gosh-remote`, `x-data="goshCombobox"`, `hx-get="/cities"`, `hx-target="#c-list"`)
	assertContains(t, ComboboxOptions("c", options), `id="c-list-0" data-value="br"`)
	assertContains(t, FileField(FileFieldProps{ID: "f", Name: "f", Label: "File", Accept: ".pdf", Multiple: true}),
		`accept=".pdf"`, "multiple", `type="file"`, "gosh-file")
}

func TestInvalidWidgetProps(t *testing.T) {
	unselected := widgetTabs()
	unselected.Selected = 2
	for want, c := range map[string]templ.Component{
		"Selected must be":    Tabs(unselected),
		"name the tabs":       Tabs(TabsProps{ID: "t", Items: widgetTabs().Items}),
		"Text is required":    Tooltip(TooltipProps{ID: "tip"}, ButtonProps{}),
		"Items is required":   Menu(MenuProps{ID: "m", Label: "A"}),
		`attribute "role"`:    Menu(MenuProps{ID: "m", Label: "A", Items: []MenuItem{{Label: "a", Attrs: templ.Attributes{"role": "x"}}}}),
		"Options is required": Combobox(ComboboxProps{ID: "c", Name: "c", Label: "C"}),
		"not one of":          Combobox(ComboboxProps{ID: "c", Name: "c", Label: "C", Source: "/x", Value: "z", Options: options}),
		`attribute "type"`:    FileField(FileFieldProps{ID: "f", Name: "f", Label: "F", Attrs: templ.Attributes{"type": "text"}}),
		"ID must be set":      ComboboxOptions("", nil),
	} {
		var out strings.Builder
		err := c.Render(context.Background(), &out)
		if err == nil || !strings.Contains(err.Error(), want) || out.Len() != 0 {
			t.Errorf("error = %v, output = %q, want error %q", err, out.String(), want)
		}
	}
}
