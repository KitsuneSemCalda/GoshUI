package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
)

func TestEnhancements(t *testing.T) {
	assertContains(t, Button(ButtonProps{Indicator: true, Attrs: templ.Attributes{"hx-post": "/x"}}),
		`hx-disabled-elt="this"`, `class="htmx-indicator"`)
	if got := render(t, Button(ButtonProps{Indicator: true, Type: TypeSubmit})); strings.Contains(got, "hx-disabled-elt") {
		t.Errorf("a button without a request was given hx-disabled-elt: %s", got)
	}

	const post = `hx-post="/v" hx-swap="outerHTML" hx-target="#a-field" hx-trigger="change"`
	choice := []Option{{Value: "x", Label: "X"}}
	for name, component := range map[string]templ.Component{
		"input":    InputField(InputFieldProps{ID: "a", Name: "a", Label: "A", ValidateURL: "/v"}),
		"textarea": TextareaField(TextareaFieldProps{ID: "a", Name: "a", Label: "A", ValidateURL: "/v"}),
		"select":   SelectField(SelectFieldProps{ID: "a", Name: "a", Label: "A", Options: choice, ValidateURL: "/v"}),
		"checkbox": Checkbox(CheckboxProps{ID: "a", Name: "a", Label: "A", ValidateURL: "/v"}),
		"switch":   Switch(CheckboxProps{ID: "a", Name: "a", Label: "A", ValidateURL: "/v"}),
		"combobox": Combobox(ComboboxProps{ID: "a", Name: "a", Label: "A", Options: choice, ValidateURL: "/v"}),
	} {
		got := render(t, component)
		for _, part := range strings.Fields(post) {
			if !strings.Contains(got, part) {
				t.Errorf("%s: missing %s in %s", name, part, got)
			}
		}
	}
	assertContains(t, RadioGroup(RadioGroupProps{ID: "a", Name: "a", Label: "A", Options: choice, ValidateURL: "/v"}),
		`hx-include="this"`, `hx-post="/v"`)

	assertContains(t, InputField(InputFieldProps{ID: "p", Name: "p", Label: "P", Type: InputPassword, Reveal: true}),
		`x-data="goshReveal"`, `x-bind="toggle" hidden>Show password`)
	assertContains(t, TextareaField(TextareaFieldProps{ID: "a", Name: "a", Label: "A", Value: "olá 🙂", MaxLength: 10}),
		`aria-describedby="a-count"`, `maxlength="10"`, `<span x-text="length">6</span>/10`)
	assertContains(t, FileField(FileFieldProps{ID: "f", Name: "f", Label: "F", MaxSize: 1024}),
		`data-max-size="1024"`, `data-size-error="The file is too large."`, `x-data="goshFile"`)
	assertContains(t, Alert(AlertProps{Dismissible: true}), `x-data="goshDismiss"`, `aria-label="Dismiss"`, `role="status"`)
	assertContains(t, Toast(ToastProps{Region: "t", Duration: 2 * time.Second}), `data-duration="2000"`)
	assertContains(t, Progress(ProgressProps{Label: "a", Source: "/p"}), `hx-get="/p"`, `hx-trigger="every 2s"`)
	assertContains(t, Dialog(DialogProps{ID: "d", Title: "T", Source: "/s"}), `x-data="goshLazy"`, `hx-get="/s"`, `hx-trigger="gosh:show"`)
	assertContains(t, Popover(PopoverProps{ID: "p", Source: "/s"}), `x-data="goshLazy"`, `hx-get="/s"`)
	assertContains(t, Disclosure(DisclosureProps{Source: "/s", Open: true}), `x-data="goshLazy"`, `hx-trigger="load, gosh:show"`)
	assertContains(t, Pagination(PaginationProps{Page: 1, Pages: 2, URL: pageURL, Target: "list"}),
		`hx-boost="true"`, `hx-target="#list"`)
}

func TestInvalidEnhancements(t *testing.T) {
	password := InputFieldProps{ID: "p", Name: "p", Label: "P", Type: InputPassword, ValidateURL: "/v"}
	for want, component := range map[string]templ.Component{
		"would clear a password": InputField(password),
		"only for InputPassword": InputField(InputFieldProps{ID: "a", Name: "a", Label: "A", Reveal: true}),
		`attribute "hx-post"`: Checkbox(CheckboxProps{ID: "a", Name: "a", Label: "A", ValidateURL: "/v",
			Attrs: templ.Attributes{"hx-post": "/x"}}),
		"MaxLength cannot":   TextareaField(TextareaFieldProps{ID: "a", Name: "a", Label: "A", MaxLength: -1}),
		"MaxSize cannot":     FileField(FileFieldProps{ID: "f", Name: "f", Label: "F", MaxSize: -1}),
		`attribute "x-data"`: Disclosure(DisclosureProps{Source: "/s", Attrs: templ.Attributes{"x-data": "{}"}}),
		"ID must be set":     Pagination(PaginationProps{Page: 1, Pages: 1, URL: pageURL, Target: "a b"}),
	} {
		var out strings.Builder
		err := component.Render(context.Background(), &out)
		if err == nil || !strings.Contains(err.Error(), want) || out.Len() != 0 {
			t.Errorf("error = %v, output = %q, want error %q", err, out.String(), want)
		}
	}
}
