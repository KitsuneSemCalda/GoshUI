package ui

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestInvalidProps(t *testing.T) {
	badClass := templ.Attributes{"class": 1}
	tests := []struct {
		component templ.Component
		want      string
	}{
		{Box(BoxProps{As: 99}), "ui: Box: unknown element 99"},
		{Box(BoxProps{As: -1}), "unknown element -1"},
		{Box(BoxProps{Attrs: badClass}), "class attribute must be a string, got int"},
		{Stack(StackProps{As: 99}), "unknown element"},
		{Stack(StackProps{Direction: 99}), "unknown direction"},
		{Stack(StackProps{Gap: 99}), "unknown gap"},
		{Stack(StackProps{Align: 99}), "unknown align"},
		{Stack(StackProps{Justify: 99}), "unknown justify"},
		{Stack(StackProps{Attrs: badClass}), "class attribute"},
		{Button(ButtonProps{Variant: 99}), "ui: Button: unknown variant 99"},
		{Button(ButtonProps{Size: 99}), "unknown size"},
		{Button(ButtonProps{Type: 99}), "unknown type"},
		{Button(ButtonProps{Attrs: templ.Attributes{"type": "submit"}}), "not Attrs"},
		{Button(ButtonProps{Attrs: badClass}), "class attribute"},
		{Disclosure(DisclosureProps{Attrs: badClass}), "ui: Disclosure:"},
		{DisclosureSummary(DisclosureSummaryProps{Attrs: badClass}), "ui: DisclosureSummary:"},
	}
	for _, tt := range tests {
		var out strings.Builder
		err := tt.component.Render(context.Background(), &out)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("error = %v, want %q", err, tt.want)
		}
		if out.Len() != 0 {
			t.Errorf("wrote %q for invalid props", out.String())
		}
	}
}

// TestStylesheet checks that every component class is defined in the theme.
func TestStylesheet(t *testing.T) {
	css, err := os.ReadFile("../theme/goshui.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{".gosh-button", ".gosh-summary", ".gosh-label", ".gosh-input", ".gosh-help", ".gosh-error"} {
		if !strings.Contains(string(css), name) {
			t.Errorf("%s is not defined", name)
		}
	}
}
