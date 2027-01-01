package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
)

func TestDisplay(t *testing.T) {
	when := time.Date(2027, 3, 2, 10, 0, 0, 0, time.UTC)
	for name, test := range map[string]struct {
		component templ.Component
		want      []string
	}{
		"bullets": {List(ListProps{}), []string{"<ul", "gosh-list-bullet", "<p>x</p>"}},
		"numbers": {List(ListProps{Marker: MarkerNumber}), []string{"<ol", "gosh-list-number"}},
		"plain":   {List(ListProps{Marker: MarkerNone}), []string{"<ul", `role="list"`}},
		"data": {
			DataList(DataListProps{Horizontal: true, Items: []DataItem{
				{Label: "Role", Value: "Admin"}, {Label: "State", Value: "hidden", Content: templ.Raw("<b>on</b>")},
			}}),
			[]string{"gosh-data-list-horizontal", ">Role</dt>", "<dd>Admin</dd>", "<b>on</b>"},
		},
		"timeline": {
			Timeline(TimelineProps{Items: []TimelineItem{{Title: "Joined", When: "2 March", Time: when}}}),
			[]string{"<ol", `datetime="2027-03-02T10:00:00Z"`, ">2 March</time>"},
		},
		"local tag": {
			Tag(TagProps{Label: "Go", Dismissible: true}),
			[]string{`x-data="goshDismiss"`, `x-bind="close"`, "hidden", `aria-label="Remove Go"`},
		},
		"server tag": {
			Tag(TagProps{Label: "Go", Remove: templ.Attributes{"hx-delete": "/tags/go"}}),
			[]string{`x-bind="server"`, `hx-delete="/tags/go"`, `hx-target="closest .gosh-tag"`, `hx-swap="outerHTML"`},
		},
		"server tag target": {
			Tag(TagProps{Label: "Go", Remove: templ.Attributes{"hx-delete": "/a", "hx-target": "#all"}}),
			[]string{`hx-target="#all"`},
		},
		"code block": {
			CodeBlock(CodeBlockProps{Label: "Install", Text: "\n  go get\n"}),
			[]string{`role="region"`, `tabindex="0"`, "<code>\n  go get\n</code>"},
		},
	} {
		got := render(t, test.component)
		for _, want := range test.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %q in %s", name, want, got)
			}
		}
	}
	if got := render(t, Tag(TagProps{Label: "Go"})); strings.Contains(got, "<button") || strings.Contains(got, "x-data") {
		t.Errorf("a plain tag has behavior: %s", got)
	}
}

func TestInvalidDisplayProps(t *testing.T) {
	request := templ.Attributes{"hx-delete": "/a"}
	for name, component := range map[string]templ.Component{
		"marker":         List(ListProps{Marker: 9}),
		"list role":      List(ListProps{Attrs: templ.Attributes{"role": "menu"}}),
		"no data":        DataList(DataListProps{}),
		"no term":        DataList(DataListProps{Items: []DataItem{{Value: "a"}}}),
		"no events":      Timeline(TimelineProps{}),
		"no title":       Timeline(TimelineProps{Items: []TimelineItem{{When: "a"}}}),
		"time unshown":   Timeline(TimelineProps{Items: []TimelineItem{{Title: "a", Time: time.Unix(1, 0)}}}),
		"no tag label":   Tag(TagProps{}),
		"two removals":   Tag(TagProps{Label: "a", Dismissible: true, Remove: request}),
		"no request":     Tag(TagProps{Label: "a", Remove: templ.Attributes{"hx-swap": "none"}}),
		"renamed button": Tag(TagProps{Label: "a", Remove: templ.Attributes{"hx-delete": "/a", "Type": "submit"}}),
		"tag data":       Tag(TagProps{Label: "a", Attrs: templ.Attributes{"x-data": "y"}}),
		"block label":    CodeBlock(CodeBlockProps{Text: "a"}),
		"block text":     CodeBlock(CodeBlockProps{Label: "a"}),
		"block tabindex": CodeBlock(CodeBlockProps{Label: "a", Text: "a", Attrs: templ.Attributes{"tabindex": "-1"}}),
	} {
		var out strings.Builder
		if err := component.Render(context.Background(), &out); err == nil || out.Len() != 0 {
			t.Errorf("%s: rendered %q", name, out.String())
		}
	}
}
