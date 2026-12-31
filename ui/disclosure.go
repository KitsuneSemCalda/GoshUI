package ui

import (
	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// DisclosureProps configures a Disclosure.
type DisclosureProps struct {
	// Open shows the content when the page is rendered.
	Open bool
	// Class adds classes.
	Class string
	// Attrs adds HTML attributes. Disclosures sharing a "name" open one at a time.
	Attrs templ.Attributes
}

func (p DisclosureProps) attributes() templ.Attributes {
	attrs := BoxProps{Class: p.Class, Attrs: p.Attrs}.attributes()
	if p.Open {
		attrs["open"] = true
	}
	return attrs
}

// Disclosure shows and hides content with the native details element, without
// JavaScript. Its first child should be a DisclosureSummary.
func Disclosure(props DisclosureProps) templ.Component {
	return validated("Disclosure", checkClass(props.Attrs), disclosure(props))
}

// DisclosureSummaryProps configures a DisclosureSummary.
type DisclosureSummaryProps struct {
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds HTML attributes, such as hx-*, x-* and aria-*.
	Attrs templ.Attributes
}

func (p DisclosureSummaryProps) attributes() templ.Attributes {
	extra, _ := p.Attrs["class"].(string)
	attrs := BoxProps{Attrs: p.Attrs}.attributes()
	attrs["class"] = class.Merge("gosh-summary", extra, p.Class)
	return attrs
}

// DisclosureSummary is the always visible label that toggles a Disclosure.
func DisclosureSummary(props DisclosureSummaryProps) templ.Component {
	return validated("DisclosureSummary", checkClass(props.Attrs), disclosureSummary(props))
}
