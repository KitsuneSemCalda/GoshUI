package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

var places = []CascadeOption{
	{Value: "br", Label: "Brazil", Children: []CascadeOption{
		{Value: "sp", Label: "São Paulo", Children: []CascadeOption{{Value: "campinas", Label: "Campinas"}}},
		{Value: "ac", Label: "Acre", Disabled: true},
	}},
	{Value: "va", Label: "Vatican"},
}

func cascadeProps(change func(*CascadeSelectProps)) CascadeSelectProps {
	props := CascadeSelectProps{ID: "place", Name: "place", Label: "Place", Levels: []string{"Country", "State", "City"}, Options: places}
	if change != nil {
		change(&props)
	}
	return props
}

func TestCascadeSelect(t *testing.T) {
	got := render(t, CascadeSelect(cascadeProps(func(p *CascadeSelectProps) { p.Values = []string{"br"} })))
	for _, want := range []string{
		`<fieldset`, `x-data="goshCascade"`, `id="place-field"`,
		`<legend class="gosh-label">Place</legend>`,
		`<label class="gosh-label" for="place">Country</label>`,
		`<option value="br" data-gosh-child="0-0" selected>Brazil</option>`,
		`<label class="gosh-label" for="place-0">State</label>`,
		`data-gosh-level="0-0-0" hidden>`,
		`<option value="ac" disabled>Acre</option>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	// Only the levels of the path are sent.
	if n := strings.Count(got, `disabled class=`) + strings.Count(got, `disabled id=`); n != 1 {
		t.Errorf("got %d disabled selects, want 1: %s", n, got)
	}
}

func TestCascadeSelectWithSource(t *testing.T) {
	got := render(t, CascadeSelect(cascadeProps(func(p *CascadeSelectProps) { p.Source = "/places" })))
	for _, want := range []string{`hx-get="/places"`, `hx-include="this"`, `hx-target="#place-field"`, `hx-swap="outerHTML"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "x-data") || strings.Contains(got, "State") {
		t.Errorf("levels off the path were rendered: %s", got)
	}
}

func TestCascadePathAndValidation(t *testing.T) {
	for name, test := range map[string]struct {
		values []string
		path   int
		valid  bool
	}{
		"none":        {nil, 0, false},
		"leaf":        {[]string{"va"}, 1, true},
		"full":        {[]string{"br", "sp", "campinas"}, 3, true},
		"incomplete":  {[]string{"br", "sp"}, 2, false},
		"disabled":    {[]string{"br", "ac"}, 1, false},
		"wrong level": {[]string{"sp"}, 0, false},
		"too deep":    {[]string{"va", "br"}, 1, false},
		"empty":       {[]string{"br", ""}, 1, false},
	} {
		if got := CascadePath(places, test.values); !slices.Equal(got, test.values[:test.path]) {
			t.Errorf("%s: got path %v", name, got)
		}
		if err := ValidateCascade(places, test.values); (err == nil) != test.valid {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestInlineAndMarks(t *testing.T) {
	for name, test := range map[string]struct {
		component templ.Component
		want      []string
	}{
		"flex":      {Flex(FlexProps{Wrap: true, Reverse: true}), []string{`class="flex flex-row-reverse flex-wrap gap-stack-md"`}},
		"inline":    {Flex(FlexProps{Inline: true, Column: true, Gap: GapNone}), []string{`class="inline-flex flex-col gap-0"`}},
		"mark":      {Mark(SlotProps{}), []string{`<mark class="gosh-mark">`}},
		"em":        {Em(SlotProps{}), []string{`<em>`}},
		"checkmark": {Checkmark(SelectionMarkProps{Indeterminate: true}), []string{`class="gosh-checkmark size-5"`, `aria-hidden="true"`, `data-state="indeterminate"`}},
		"radiomark": {Radiomark(SelectionMarkProps{Checked: true, Palette: PaletteInfo}), []string{`class="gosh-checkmark gosh-radiomark size-5 gosh-accent-info"`, `data-state="checked"`}},
	} {
		got := render(t, test.component)
		for _, want := range test.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %s in %s", name, want, got)
			}
		}
	}
}

func TestNewComponentsRejectInvalidProps(t *testing.T) {
	cascade := func(change func(*CascadeSelectProps)) templ.Component {
		return CascadeSelect(cascadeProps(change))
	}
	duplicate := []CascadeOption{{Value: "a", Label: "A"}, {Value: "a", Label: "B"}}
	for name, component := range map[string]templ.Component{
		"flex gap":      Flex(FlexProps{Gap: 99}),
		"both states":   Checkmark(SelectionMarkProps{Checked: true, Indeterminate: true}),
		"radio partial": Radiomark(SelectionMarkProps{Indeterminate: true}),
		"mark state":    Checkmark(SelectionMarkProps{Attrs: templ.Attributes{"data-state": "checked"}}),
		"no options":    cascade(func(p *CascadeSelectProps) { p.Options = nil }),
		"few levels":    cascade(func(p *CascadeSelectProps) { p.Levels = []string{"Country"} }),
		"bad path":      cascade(func(p *CascadeSelectProps) { p.Values = []string{"nowhere"} }),
		"duplicate":     cascade(func(p *CascadeSelectProps) { p.Options = duplicate }),
		"branch":        cascade(func(p *CascadeSelectProps) { p.Options = []CascadeOption{{Value: "a", Label: "A", Branch: true}} }),
		"hx over source": cascade(func(p *CascadeSelectProps) {
			p.Source, p.Attrs = "/places", templ.Attributes{"hx-get": "/elsewhere"}
		}),
	} {
		var out strings.Builder
		if err := component.Render(t.Context(), &out); err == nil {
			t.Errorf("%s: got no error", name)
		}
	}
}
