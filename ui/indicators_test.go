package ui

import (
	"testing"

	"github.com/a-h/templ"
)

func TestStatusDot(t *testing.T) {
	dot := StatusDot(StatusDotProps{Status: StatusSuccess, Label: "Online"})
	assertContains(t, dot, `<span class="gosh-status">`, `gosh-status-dot border-success text-success`, `aria-hidden="true"`, `<span>Online</span>`)
	assertContainsNone(t, dot, "hx-")
	assertContains(t, StatusDot(StatusDotProps{Label: "a", Source: "/s"}), `hx-get="/s"`, `hx-trigger="every 5s"`, `hx-swap="outerHTML"`)
	assertInvalid(t, map[string]templ.Component{
		"label":  StatusDot(StatusDotProps{}),
		"status": StatusDot(StatusDotProps{Label: "a", Status: 9}),
	})
}

func TestProgressCircle(t *testing.T) {
	ring := ProgressCircle(ProgressCircleProps{Label: "Upload", Value: 1, Max: 3, ShowValue: true})
	assertContains(t, ring, `<progress class="sr-only" aria-label="Upload" value="1" max="3">`, `stroke-dasharray="33 100"`, `>33%</span>`)
	assertContainsNone(t, ring, "style=", "hx-")
	assertContains(t, ProgressCircle(ProgressCircleProps{Label: "a", Source: "/s"}), `hx-get="/s"`, `hx-trigger="every 2s"`)
	assertInvalid(t, map[string]templ.Component{
		"label": ProgressCircle(ProgressCircleProps{}),
		"over":  ProgressCircle(ProgressCircleProps{Label: "a", Value: 101}),
		"under": ProgressCircle(ProgressCircleProps{Label: "a", Value: -1}),
		"max":   ProgressCircle(ProgressCircleProps{Label: "a", Max: -1}),
	})
}

func TestBlockquote(t *testing.T) {
	assertContains(t, Blockquote(BlockquoteProps{}), `<figure class="gosh-quote"><blockquote><p>x</p></blockquote></figure>`)
	assertContains(t, Blockquote(BlockquoteProps{Cite: "Ana", Href: "https://example.com", External: true}),
		`<blockquote cite="https://example.com">`, `rel="noopener noreferrer"`, `<cite>Ana</cite>`)
	assertContainsNone(t, Blockquote(BlockquoteProps{Cite: "Ana", Href: "javascript:x()"}), "javascript:")
	assertInvalid(t, map[string]templ.Component{
		"external": Blockquote(BlockquoteProps{Cite: "a", Href: "https://example.com"}),
		"cite":     Blockquote(BlockquoteProps{Href: "/a"}),
	})
}

func TestHighlight(t *testing.T) {
	const open, end = `<mark class="gosh-mark">`, `</mark>`
	for _, c := range []struct {
		text  string
		query []string
		want  string
	}{
		{"Go and go", []string{"go"}, open + "Go" + end + " and " + open + "go" + end},
		{"ÁGUA água", []string{"água"}, open + "ÁGUA" + end + " " + open + "água" + end},
		{"Gopher", []string{"go", "gopher"}, open + "Gopher" + end},
		{"a<b", []string{"<"}, "a" + open + "&lt;" + end + "b"},
		{"plain", []string{"", " ", "plainer"}, "plain"},
		{"", []string{"a"}, ""},
	} {
		assertHTML(t, Highlight(HighlightProps{Text: c.text, Query: c.query}), c.want)
	}
}
