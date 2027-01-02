package ui

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestStyles(t *testing.T) {
	for name, test := range map[string]struct {
		component templ.Component
		want      string
	}{
		"text":     {Text(TextProps{Style: TextStyleCaption}), `<p class="gosh-type-caption text-foreground"><p>x</p></p>`},
		"heading":  {Heading(HeadingProps{Level: H1, Style: TextStyleDisplay}), `<h1 class="gosh-heading gosh-type-display"><p>x</p></h1>`},
		"surface":  {Box(BoxProps{Surface: SurfaceRaised, Class: "p-8"}), `<div class="gosh-surface-raised p-8"><p>x</p></div>`},
		"link box": {LinkBox(BoxProps{Surface: SurfaceOutline}), `<div class="gosh-surface-outline gosh-link-box"><p>x</p></div>`},
		"light":    {Theme(ThemeProps{}), `<div class="gosh-theme" data-theme="light"><p>x</p></div>`},
		"dark":     {Theme(ThemeProps{Mode: ThemeDark, As: AsSection}), `<section class="gosh-theme" data-theme="dark"><p>x</p></section>`},
	} {
		if got := render(t, test.component); got != test.want {
			t.Errorf("%s: got %s, want %s", name, got, test.want)
		}
	}
}

func TestStylesRejectInvalidProps(t *testing.T) {
	for name, component := range map[string]templ.Component{
		"text style":    Text(TextProps{Style: 99}),
		"heading style": Heading(HeadingProps{Style: 99}),
		"size":          Text(TextProps{Style: TextStyleBody, Size: TextSm}),
		"surface":       Box(BoxProps{Surface: 99}),
		"mode":          Theme(ThemeProps{Mode: 99}),
		"data-theme":    Theme(ThemeProps{Attrs: templ.Attributes{"Data-Theme": "dark"}}),
	} {
		var out strings.Builder
		if err := component.Render(t.Context(), &out); err == nil {
			t.Errorf("%s: got no error", name)
		}
	}
}
