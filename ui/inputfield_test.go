package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func field() InputFieldProps {
	return InputFieldProps{ID: "email", Name: "email", Label: "E-mail"}
}

func TestInputFieldMinimal(t *testing.T) {
	assertHTML(t, InputField(field()),
		`<div class="flex flex-col gap-stack-xs" id="email-field">`+
			`<label class="gosh-label" for="email">E-mail</label> `+
			`<input class="gosh-input" id="email" name="email" type="text"></div>`)
}

func TestInputFieldWithError(t *testing.T) {
	props := field()
	props.Type = InputEmail
	props.Value = "ana@"
	props.Help = "Work address"
	props.Error = "Invalid e-mail"
	props.Required = true
	props.Disabled = true
	props.Attrs = templ.Attributes{"hx-post": "/email", "autocomplete": "email"}

	assertHTML(t, InputField(props),
		`<div class="flex flex-col gap-stack-xs" id="email-field">`+
			`<label class="gosh-label" for="email">E-mail</label> `+
			`<input aria-describedby="email-help email-error" aria-invalid="true" autocomplete="email"`+
			` class="gosh-input" disabled hx-post="/email" id="email" name="email" required type="email" value="ana@">`+
			`<p class="gosh-help" id="email-help">Work address</p>`+
			`<p class="gosh-error" id="email-error" role="alert">Invalid e-mail</p></div>`)
}

func TestInputFieldEscapes(t *testing.T) {
	const payload = `"><script>`
	props := field()
	props.Label, props.Value, props.Help, props.Error = payload, payload, payload, payload
	if got := render(t, InputField(props)); strings.Contains(got, "<script>") {
		t.Errorf("unescaped output: %s", got)
	}
}

func TestInputFieldInvalid(t *testing.T) {
	tests := []struct {
		change func(*InputFieldProps)
		want   string
	}{
		{func(p *InputFieldProps) { p.ID = "" }, "ID must be set"},
		{func(p *InputFieldProps) { p.ID = "a b" }, "ID must be set"},
		{func(p *InputFieldProps) { p.Name = "" }, "Name is required"},
		{func(p *InputFieldProps) { p.Label = " " }, "Label is required"},
		{func(p *InputFieldProps) { p.Type = 99 }, "unknown type 99"},
		{func(p *InputFieldProps) { p.Type, p.Value = InputPassword, "secret" }, "Value must be empty"},
		{func(p *InputFieldProps) { p.Attrs = templ.Attributes{"class": 1} }, "class attribute"},
		{func(p *InputFieldProps) { p.Attrs = templ.Attributes{"value": "x"} }, `attribute "value"`},
	}
	for _, tt := range tests {
		props := field()
		tt.change(&props)
		var out strings.Builder
		err := InputField(props).Render(context.Background(), &out)
		if err == nil || !strings.Contains(err.Error(), tt.want) || out.Len() != 0 {
			t.Errorf("error = %v, output = %q, want error %q", err, out.String(), tt.want)
		}
	}
}
