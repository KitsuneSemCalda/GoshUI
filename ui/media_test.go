package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestMedia(t *testing.T) {
	for name, test := range map[string]struct {
		component templ.Component
		want      []string
	}{
		"center":        {Center(CenterProps{}), []string{`class="flex flex-col items-center justify-center"`, "<p>x</p>"}},
		"inline center": {Center(CenterProps{Inline: true, Class: "flex-row"}), []string{"inline-flex", "flex-row"}},
		"wrap":          {Wrap(WrapProps{As: AsUL, Gap: GapSm}), []string{"<ul", "flex flex-wrap gap-stack-sm"}},
		"wrap override": {Wrap(WrapProps{Class: "flex-nowrap"}), []string{`class="flex gap-stack-md flex-nowrap"`}},
		"ratio":         {AspectRatio(AspectRatioProps{}), []string{`class="gosh-aspect aspect-video"`}},
		"ratio override": {
			AspectRatio(AspectRatioProps{Ratio: RatioSquare, Class: "aspect-[3/2]"}),
			[]string{`class="gosh-aspect aspect-[3/2]"`},
		},
		"image": {
			Image(ImageProps{Src: "/a.png", Alt: "A", Width: 4, Height: 3}),
			[]string{`src="/a.png"`, `alt="A"`, `loading="lazy"`, `width="4"`, `height="3"`, "object-cover"},
		},
		"decoration": {Image(ImageProps{Src: "/a.png", Decorative: true, Eager: true}), []string{`alt=""`}},
		"fallback": {
			Image(ImageProps{Src: "/a.png", Alt: "A", Fallback: "/b.png"}),
			[]string{`x-data="goshImage"`, `data-fallback="/b.png"`},
		},
		"hidden": {VisuallyHidden(SlotProps{}), []string{`<span class="sr-only">`}},
	} {
		got := render(t, test.component)
		for _, want := range test.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %q in %s", name, want, got)
			}
		}
	}
	plain := render(t, Image(ImageProps{Src: "/a.png", Alt: "A", Eager: true}))
	if strings.Contains(plain, "x-data") || strings.Contains(plain, "loading=") {
		t.Errorf("a plain eager image: %s", plain)
	}
	unsafe := render(t, Image(ImageProps{Src: "javascript:x()", Alt: "A", Fallback: "javascript:y()"}))
	if strings.Contains(unsafe, "javascript:") {
		t.Errorf("unsafe address: %s", unsafe)
	}
}

func TestInvalidMediaProps(t *testing.T) {
	image := func(attrs templ.Attributes) templ.Component {
		return Image(ImageProps{Src: "/a.png", Alt: "A", Fallback: "/b.png", Attrs: attrs})
	}
	for name, component := range map[string]templ.Component{
		"center element":  Center(CenterProps{As: 99}),
		"wrap gap":        Wrap(WrapProps{Gap: 99}),
		"ratio":           AspectRatio(AspectRatioProps{Ratio: 99}),
		"no src":          Image(ImageProps{Alt: "A"}),
		"no alt":          Image(ImageProps{Src: "/a.png"}),
		"alt and nothing": Image(ImageProps{Src: "/a.png", Alt: "A", Decorative: true}),
		"only width":      Image(ImageProps{Src: "/a.png", Alt: "A", Width: 2}),
		"src attribute":   image(templ.Attributes{"SRC": "/c.png"}),
		"fallback data":   image(templ.Attributes{"data-fallback": "/c.png"}),
	} {
		var out strings.Builder
		if err := component.Render(context.Background(), &out); err == nil || out.Len() != 0 {
			t.Errorf("%s: rendered %q", name, out.String())
		}
	}
}
