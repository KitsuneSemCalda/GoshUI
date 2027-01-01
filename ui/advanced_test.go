package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

var sizes = []Option{{Value: "s", Label: "Small"}, {Value: "l", Label: "Large"}}

func TestAdvancedFields(t *testing.T) {
	for name, test := range map[string]struct {
		component templ.Component
		want      []string
	}{
		"segments": {
			SegmentedControl(RadioGroupProps{ID: "s", Name: "size", Label: "Size", Options: sizes, Value: "l", ValidateURL: "/v"}),
			[]string{"<legend", `type="radio"`, `class="gosh-overlaid"`, `checked`, `hx-post="/v"`, `hx-include="this"`},
		},
		"rating": {
			Rating(RatingProps{ID: "r", Name: "stars", Label: "Score", Value: 3}),
			[]string{`value="5"`, ">5 of 5</span>", `id="r-2" name="stars" type="radio" value="3"`},
		},
		"rating display": {
			RatingDisplay(RatingDisplayProps{Label: "Score", Value: 2, Max: 3}),
			[]string{`role="img"`, `aria-label="Score: 2 of 3"`},
		},
		"pin": {
			PinInput(PinInputProps{ID: "c", Name: "code", Label: "Code"}),
			[]string{`autocomplete="one-time-code"`, `inputmode="numeric"`, `pattern="[0-9]{6}"`, `maxlength="6"`, `type="text"`},
		},
		"masked pin": {
			PinInput(PinInputProps{ID: "c", Name: "code", Label: "Code", Length: 4, Mask: true, Alphanumeric: true, AutoSubmit: true}),
			[]string{`type="password"`, `pattern="[A-Za-z0-9]{4}"`, `x-data="goshPin"`, `x-bind="input"`},
		},
		"editable": {
			Editable(EditableProps{ID: "n", Label: "Name", EditURL: "/n/edit"}),
			[]string{">Not set</span>", `aria-label="Edit Name"`, `hx-get="/n/edit"`, `hx-target="#n"`, `id="n-edit"`},
		},
		"form": {
			EditableForm(EditableFormProps{ID: "n", Name: "name", Label: "Name", Value: "Ana", SaveURL: "/n", CancelURL: "/n/show"}),
			[]string{`method="post"`, `hx-post="/n"`, `id="n-input"`, "autofocus", `value="Ana"`, `hx-get="/n/show"`},
		},
	} {
		got := render(t, test.component)
		for _, want := range test.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %q in %s", name, want, got)
			}
		}
	}
	plain := render(t, PinInput(PinInputProps{ID: "c", Name: "code", Label: "Code"}))
	if strings.Contains(plain, "x-data") || strings.Contains(plain, "value=") {
		t.Errorf("a plain pin has behavior or a value: %s", plain)
	}
	if got := render(t, Editable(EditableProps{ID: "n", Label: "N", EditURL: "/e"})); strings.Contains(got, "autofocus") {
		t.Errorf("the button takes the focus without being asked: %s", got)
	}
}

func TestInvalidAdvancedProps(t *testing.T) {
	pin := PinInputProps{ID: "c", Name: "code", Label: "Code"}
	withPin := func(change func(*PinInputProps)) templ.Component {
		props := pin
		change(&props)
		return PinInput(props)
	}
	form := EditableFormProps{ID: "n", Name: "name", Label: "Name", SaveURL: "/s", CancelURL: "/c"}
	withForm := func(change func(*EditableFormProps)) templ.Component {
		props := form
		change(&props)
		return EditableForm(props)
	}
	for name, component := range map[string]templ.Component{
		"no options":     SegmentedControl(RadioGroupProps{ID: "s", Name: "s", Label: "S"}),
		"many stars":     Rating(RatingProps{ID: "r", Name: "r", Label: "R", Max: 11}),
		"value over":     Rating(RatingProps{ID: "r", Name: "r", Label: "R", Value: 6}),
		"display label":  RatingDisplay(RatingDisplayProps{}),
		"display max":    RatingDisplay(RatingDisplayProps{Label: "a", Max: -1}),
		"short pin":      withPin(func(p *PinInputProps) { p.Length = 2 }),
		"pin value":      withPin(func(p *PinInputProps) { p.Attrs = templ.Attributes{"Value": "123456"} }),
		"pin type":       withPin(func(p *PinInputProps) { p.Attrs = templ.Attributes{"type": "text"} }),
		"no edit url":    Editable(EditableProps{ID: "n", Label: "N"}),
		"no save url":    withForm(func(p *EditableFormProps) { p.SaveURL = "" }),
		"password":       withForm(func(p *EditableFormProps) { p.Type = InputPassword }),
		"input reserved": withForm(func(p *EditableFormProps) { p.Attrs = templ.Attributes{"value": "x"} }),
	} {
		var out strings.Builder
		if err := component.Render(context.Background(), &out); err == nil || out.Len() != 0 {
			t.Errorf("%s: rendered %q", name, out.String())
		}
	}
}
