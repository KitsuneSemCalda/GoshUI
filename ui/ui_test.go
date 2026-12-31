package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	ctx := templ.WithChildren(context.Background(), templ.Raw("<p>x</p>"))
	var b strings.Builder
	if err := c.Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func assertHTML(t *testing.T, c templ.Component, want string) {
	t.Helper()
	if got := render(t, c); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestBoxElements(t *testing.T) {
	elements := map[Element]string{
		AsDiv: "div", AsSection: "section", AsArticle: "article", AsNav: "nav",
		AsMain: "main", AsHeader: "header", AsFooter: "footer", AsAside: "aside",
		AsForm: "form", AsUL: "ul", AsOL: "ol", AsLI: "li", Element(99): "div",
	}
	for element, tag := range elements {
		assertHTML(t, Box(BoxProps{As: element}), "<"+tag+"><p>x</p></"+tag+">")
	}
}

func TestBoxAttributes(t *testing.T) {
	attrs := templ.Attributes{
		"aria-label": "Menu",
		"class":      "p-4 text-sm",
		"hx-get":     "/menu",
		"x-data":     "{ open: false }",
	}
	assertHTML(t, Box(BoxProps{Class: "p-2", Attrs: attrs}),
		`<div aria-label="Menu" class="text-sm p-2" hx-get="/menu" x-data="{ open: false }"><p>x</p></div>`)

	if attrs["class"] != "p-4 text-sm" {
		t.Errorf("caller attributes were modified: %v", attrs)
	}
}

func TestBoxEscapes(t *testing.T) {
	got := render(t, Box(BoxProps{Class: `"><script>`, Attrs: templ.Attributes{"title": `"><script>`}}))
	if strings.Contains(got, "<script>") {
		t.Errorf("unescaped output: %s", got)
	}
}

func TestStack(t *testing.T) {
	tests := []struct {
		name  string
		props StackProps
		class string
	}{
		{"zero value", StackProps{}, "flex flex-col gap-stack-md"},
		{"row", StackProps{Direction: Row}, "flex flex-row gap-stack-md"},
		{"no gap", StackProps{Gap: GapNone}, "flex flex-col gap-0"},
		{"xs", StackProps{Gap: GapXs}, "flex flex-col gap-stack-xs"},
		{"sm", StackProps{Gap: GapSm}, "flex flex-col gap-stack-sm"},
		{"lg", StackProps{Gap: GapLg}, "flex flex-col gap-stack-lg"},
		{"xl", StackProps{Gap: GapXl}, "flex flex-col gap-stack-xl"},
		{"align and justify", StackProps{Align: AlignCenter, Justify: JustifyBetween},
			"flex flex-col gap-stack-md items-center justify-between"},
		{"unknown values", StackProps{Direction: 99, Gap: 99, Align: 99, Justify: 99}, "flex flex-col gap-stack-md"},
		{"override", StackProps{Class: "gap-2 flex-row"}, "flex gap-2 flex-row"},
		{"attrs class", StackProps{Attrs: templ.Attributes{"class": "gap-8"}, Class: "p-1"}, "flex flex-col gap-8 p-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertHTML(t, Stack(tt.props), `<div class="`+tt.class+`"><p>x</p></div>`)
		})
	}
}

func TestStackElementAndAttributes(t *testing.T) {
	assertHTML(t, Stack(StackProps{As: AsUL, Attrs: templ.Attributes{"id": "list"}}),
		`<ul class="flex flex-col gap-stack-md" id="list"><p>x</p></ul>`)
}
