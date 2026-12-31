package ui

import (
	"testing"

	"github.com/a-h/templ"
)

func TestDisclosure(t *testing.T) {
	assertHTML(t, Disclosure(DisclosureProps{}), `<details><p>x</p></details>`)
	assertHTML(t, Disclosure(DisclosureProps{Open: true, Attrs: templ.Attributes{"name": "faq"}}),
		`<details name="faq" open><p>x</p></details>`)
}

func TestDisclosureSummary(t *testing.T) {
	assertHTML(t, DisclosureSummary(DisclosureSummaryProps{}),
		`<summary class="gosh-summary"><p>x</p></summary>`)
	assertHTML(t, DisclosureSummary(DisclosureSummaryProps{Class: "text-lg", Attrs: templ.Attributes{"id": "q"}}),
		`<summary class="gosh-summary text-lg" id="q"><p>x</p></summary>`)
}
