package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func assertContainsNone(t *testing.T, c templ.Component, parts ...string) {
	t.Helper()
	got := render(t, c)
	for _, part := range parts {
		if strings.Contains(got, part) {
			t.Errorf("unexpected %q in %s", part, got)
		}
	}
}

func assertInvalid(t *testing.T, cases map[string]templ.Component) {
	t.Helper()
	for name, component := range cases {
		var out strings.Builder
		if err := component.Render(context.Background(), &out); err == nil || out.Len() != 0 {
			t.Errorf("%s: rendered %q", name, out.String())
		}
	}
}

var toppings = []Option{{Value: "a", Label: "A"}, {Value: "b", Label: "B", Description: "About B"}, {Value: "c", Label: "C", Disabled: true}}

func TestFieldset(t *testing.T) {
	got := Fieldset(FieldsetProps{ID: "billing", Label: "Billing", Help: "Hint", Error: "Wrong", Disabled: true, Class: "gap-2"})
	assertContains(t, got, `<fieldset aria-describedby="billing-help billing-error"`, `id="billing-field"`,
		`class="flex flex-col gosh-fieldset gap-2"`, ` disabled`, `<legend class="gosh-label">Billing</legend>`, `<p>x</p>`, `role="alert"`)
	assertInvalid(t, map[string]templ.Component{
		"id":       Fieldset(FieldsetProps{Label: "a"}),
		"label":    Fieldset(FieldsetProps{ID: "a"}),
		"reserved": Fieldset(FieldsetProps{ID: "a", Label: "a", Attrs: templ.Attributes{"DISABLED": true}}),
	})
}

func TestCheckboxGroup(t *testing.T) {
	props := CheckboxGroupProps{ID: "t", Name: "topping", Label: "Toppings", Options: toppings, Values: []string{"a"}}
	group := CheckboxGroup(props)
	assertContains(t, group, `id="t-field"`, `<input checked class="gosh-check" id="t-0" name="topping" type="checkbox" value="a">`,
		`aria-describedby="t-1-description"`, `id="t-1-description">About B</span>`, `data-gosh-disabled`)
	// Plain groups need no script.
	assertContainsNone(t, group, "x-data", "x-bind", "required")

	props.Max = 2
	assertContains(t, CheckboxGroup(props), `data-max="2"`, `x-data="goshChecks"`, `x-bind="group"`)
	props.Max, props.SelectAll = 0, "All"
	assertContains(t, CheckboxGroup(props), `x-bind="allRow" hidden`, `id="t-all"`, `x-ref="all"`, `>All</label>`)
	props.SelectAll, props.ValidateURL, props.Error = "", "/v", "Choose"
	assertContains(t, CheckboxGroup(props), `hx-post="/v"`, `hx-include="this"`, `hx-target="#t-field"`, `aria-invalid="true"`)

	assertContains(t, CheckboxCards(props), `class="gosh-cards"`, `class="gosh-choice-card" for="t-0"`,
		`aria-labelledby="t-1-label"`, `aria-describedby="t-1-description"`)
}

func TestCheckboxGroupRejects(t *testing.T) {
	group := func(change func(*CheckboxGroupProps)) templ.Component {
		props := CheckboxGroupProps{ID: "t", Name: "t", Label: "T", Options: toppings}
		change(&props)
		return CheckboxGroup(props)
	}
	assertInvalid(t, map[string]templ.Component{
		"options":  group(func(p *CheckboxGroupProps) { p.Options = nil }),
		"unknown":  group(func(p *CheckboxGroupProps) { p.Values = []string{"z"} }),
		"repeated": group(func(p *CheckboxGroupProps) { p.Values = []string{"a", "a"} }),
		"negative": group(func(p *CheckboxGroupProps) { p.Max = -1 }),
		"over":     group(func(p *CheckboxGroupProps) { p.Max, p.Values = 1, []string{"a", "b"} }),
		"both":     group(func(p *CheckboxGroupProps) { p.Max, p.SelectAll = 1, "All" }),
		"x-data":   group(func(p *CheckboxGroupProps) { p.Max, p.Attrs = 1, templ.Attributes{"x-data": "a"} }),
		"include":  group(func(p *CheckboxGroupProps) { p.ValidateURL, p.Attrs = "/v", templ.Attributes{"hx-include": "a"} }),
	})
}

func TestRadioCards(t *testing.T) {
	got := RadioCards(RadioGroupProps{ID: "p", Name: "plan", Label: "Plan", Options: toppings, Value: "b"})
	assertContains(t, got, `class="gosh-cards"`, `type="radio"`, `aria-labelledby="p-1-label"`, ` checked`)
}

// A description that would be lost is an error, not dropped.
func TestDescriptionNeedsAPlaceToShow(t *testing.T) {
	assertInvalid(t, map[string]templ.Component{
		"select":   SelectField(SelectFieldProps{ID: "a", Name: "a", Label: "a", Options: toppings}),
		"segments": SegmentedControl(RadioGroupProps{ID: "a", Name: "a", Label: "a", Options: toppings}),
		"combobox": Combobox(ComboboxProps{ID: "a", Name: "a", Label: "a", Options: toppings}),
		"options":  ComboboxOptions("a", toppings),
	})
}
