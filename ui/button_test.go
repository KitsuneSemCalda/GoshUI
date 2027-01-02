package ui

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestButtonZeroValue(t *testing.T) {
	assertHTML(t, Button(ButtonProps{}), `<button class="`+
		"gosh-button "+buttonColors(Solid, PaletteAuto)+" "+buttonSizes[ButtonMd]+
		`" type="button"><p>x</p></button>`)
}

func TestButtonOptions(t *testing.T) {
	tests := []struct {
		name  string
		props ButtonProps
		want  []string
	}{
		{"outline", ButtonProps{Variant: Outline}, []string{"border-border", "text-foreground"}},
		{"ghost", ButtonProps{Variant: Ghost}, []string{"border-transparent", "hover:bg-surface"}},
		{"small", ButtonProps{Size: ButtonSm}, []string{"min-h-control-sm", "px-3"}},
		{"large", ButtonProps{Size: ButtonLg}, []string{"min-h-control-lg", "text-base"}},
		{"submit", ButtonProps{Type: TypeSubmit}, []string{`type="submit"`}},
		{"reset", ButtonProps{Type: TypeReset}, []string{`type="reset"`}},
		{"disabled", ButtonProps{Disabled: true}, []string{" disabled "}},
		{"attributes", ButtonProps{Attrs: templ.Attributes{"hx-post": "/save", "aria-label": "Save"}},
			[]string{`hx-post="/save"`, `aria-label="Save"`, "gosh-button"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, Button(tt.props))
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in %s", want, got)
				}
			}
		})
	}
}

func TestButtonOverrides(t *testing.T) {
	got := render(t, Button(ButtonProps{Class: "bg-red-700 px-8"}))
	for _, gone := range []string{" bg-primary ", "px-4"} {
		if strings.Contains(got, gone) {
			t.Errorf("unexpected %q in %s", gone, got)
		}
	}
	for _, kept := range []string{"bg-red-700", "px-8", "hover:bg-primary-hover", "text-sm", "text-on-primary"} {
		if !strings.Contains(got, kept) {
			t.Errorf("missing %q in %s", kept, got)
		}
	}
}
