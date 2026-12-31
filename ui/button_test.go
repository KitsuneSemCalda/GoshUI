package ui

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestButtonZeroValue(t *testing.T) {
	assertHTML(t, Button(ButtonProps{}), `<button class="`+
		buttonBase+" "+buttonVariants[Solid]+" "+buttonSizes[ButtonMd]+
		`" type="button"><p>x</p></button>`)
}

func TestButtonOptions(t *testing.T) {
	tests := []struct {
		name  string
		props ButtonProps
		want  []string
	}{
		{"outline", ButtonProps{Variant: Outline}, []string{"border-primary", "text-primary"}},
		{"ghost", ButtonProps{Variant: Ghost}, []string{"border-transparent", "hover:bg-primary-subtle"}},
		{"small", ButtonProps{Size: ButtonSm}, []string{"min-h-8", "px-3"}},
		{"large", ButtonProps{Size: ButtonLg}, []string{"min-h-12", "text-base"}},
		{"submit", ButtonProps{Type: TypeSubmit}, []string{`type="submit"`}},
		{"reset", ButtonProps{Type: TypeReset}, []string{`type="reset"`}},
		{"disabled", ButtonProps{Disabled: true}, []string{" disabled "}},
		{"attributes", ButtonProps{Attrs: templ.Attributes{"hx-post": "/save", "aria-label": "Save"}},
			[]string{`hx-post="/save"`, `aria-label="Save"`, "focus-visible:outline-2"}},
		{"unknown values", ButtonProps{Variant: 99, Size: 99, Type: 99}, []string{"bg-primary", "min-h-10", `type="button"`}},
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
	got := render(t, Button(ButtonProps{
		Class: "bg-red-700 px-8",
		Attrs: templ.Attributes{"type": "submit"},
	}))
	for _, gone := range []string{" bg-primary ", "px-4", `type="submit"`} {
		if strings.Contains(got, gone) {
			t.Errorf("unexpected %q in %s", gone, got)
		}
	}
	for _, kept := range []string{"bg-red-700", "px-8", "hover:bg-primary-hover", "text-sm", "text-primary-fg"} {
		if !strings.Contains(got, kept) {
			t.Errorf("missing %q in %s", kept, got)
		}
	}
}
