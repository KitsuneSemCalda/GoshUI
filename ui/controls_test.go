package ui

import (
	"testing"

	"github.com/a-h/templ"
)

func TestRangeSliderField(t *testing.T) {
	whole := RangeSliderField(RangeSliderFieldProps{ID: "price", Name: "price", Label: "Price"})
	assertContains(t, whole, `id="price-field"`, ">Price</legend>", `name="price-low"`, `name="price-high"`,
		`aria-label="Minimum"`, `aria-label="Maximum"`, `value="0"`, `value="100"`, `x="0" width="100"`)
	assertContainsNone(t, whole, "hx-", "data-gosh-top")
	assertContains(t, RangeSliderField(RangeSliderFieldProps{ID: "p", Name: "p", Label: "P", Min: 10, Max: 30, Low: 25, High: 30, ValidateURL: "/p"}),
		`x="75" width="25"`, "data-gosh-top", `hx-post="/p"`, `hx-include="#p-field"`, `hx-target="#p-field"`)
}

func TestParseRange(t *testing.T) {
	if low, high, err := ParseRange("2", "8", 0, 10); err != nil || low != 2 || high != 8 {
		t.Errorf("got %d %d %v", low, high, err)
	}
	for _, values := range [][2]string{{"8", "2"}, {"-1", "2"}, {"2", "11"}, {"", "2"}, {"2", "x"}, {"2", "9999999999999999999"}} {
		if _, _, err := ParseRange(values[0], values[1], 0, 10); err == nil {
			t.Errorf("%q was accepted", values)
		}
	}
}

func TestAngleSliderField(t *testing.T) {
	assertContains(t, AngleSliderField(AngleSliderFieldProps{ID: "turn", Name: "turn", Label: "Turn", Value: 90, Step: 15}),
		`type="range"`, `max="359"`, `step="15"`, `transform="rotate(90 18 18)"`, ">90</span>")
}

func TestMultiCombobox(t *testing.T) {
	props := MultiComboboxProps{ID: "c", Name: "countries", Label: "Countries", Options: options, Values: []string{"br"}, Required: true, Max: 2}
	assertContains(t, MultiCombobox(props), `x-data="goshMultiCombobox"`, `name="countries" value="br"`,
		`aria-label="Remove Brazil"`, `name="countries-query"`, `role="combobox"`, `aria-required="true"`, `data-max="2"`)
	assertContainsNone(t, MultiCombobox(props), "hx-")
	props.ValidateURL = "/c"
	assertContains(t, MultiCombobox(props), `hx-post="/c"`, `hx-trigger="gosh:change"`, `hx-disinherit="*"`)
}

func TestPasswordStrength(t *testing.T) {
	props := InputFieldProps{ID: "p", Name: "p", Label: "P", Type: InputPassword, Strength: true}
	assertContains(t, InputField(props), `x-data="goshStrength"`, "<meter", `aria-label="Password strength"`, `data-levels-4="Strong"`)
	props.Reveal = true
	assertContains(t, InputField(props), `x-data="goshReveal"`, `x-data="goshStrength"`)
	props.Strength, props.Reveal = false, false
	assertContainsNone(t, InputField(props), "<meter", "x-data")
}

func TestInvalidControls(t *testing.T) {
	slider := func(edit func(*RangeSliderFieldProps)) templ.Component {
		props := RangeSliderFieldProps{ID: "a", Name: "a", Label: "a"}
		edit(&props)
		return RangeSliderField(props)
	}
	multi := func(edit func(*MultiComboboxProps)) templ.Component {
		props := MultiComboboxProps{ID: "a", Name: "a", Label: "a", Options: options}
		edit(&props)
		return MultiCombobox(props)
	}
	password := InputFieldProps{ID: "a", Name: "a", Label: "a", Type: InputPassword, Strength: true}
	few, text := password, password
	few.StrengthLevels = []string{"a"}
	text.Type = InputText
	assertInvalid(t, map[string]templ.Component{
		"crossed":        slider(func(p *RangeSliderFieldProps) { p.Low, p.High = 5, 2 }),
		"beyond":         slider(func(p *RangeSliderFieldProps) { p.High = 101 }),
		"empty span":     slider(func(p *RangeSliderFieldProps) { p.Min = 100 }),
		"bad step":       slider(func(p *RangeSliderFieldProps) { p.Step = -1 }),
		"own label":      slider(func(p *RangeSliderFieldProps) { p.Attrs = templ.Attributes{"aria-label": "x"} }),
		"own include":    slider(func(p *RangeSliderFieldProps) { p.ValidateURL, p.Attrs = "/a", templ.Attributes{"hx-include": "body"} }),
		"angle beyond":   AngleSliderField(AngleSliderFieldProps{ID: "a", Name: "a", Label: "a", Value: 360}),
		"no options":     multi(func(p *MultiComboboxProps) { p.Options = nil }),
		"unknown":        multi(func(p *MultiComboboxProps) { p.Values = []string{"zz"} }),
		"repeated":       multi(func(p *MultiComboboxProps) { p.Values = []string{"br", "br"} }),
		"over max":       multi(func(p *MultiComboboxProps) { p.Max, p.Values = 1, []string{"br", "pt"} }),
		"own bind":       multi(func(p *MultiComboboxProps) { p.Attrs = templ.Attributes{"X-Bind": "x"} }),
		"few levels":     InputField(few),
		"strength plain": InputField(text),
	})
}
