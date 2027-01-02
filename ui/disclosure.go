package ui

import (
	"errors"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// DisclosureProps configures a Disclosure.
type DisclosureProps struct {
	// Open shows the content when the page is rendered.
	Open bool
	// Source is a URL that HTMX loads below the children when the content is
	// first shown.
	Source string
	// LoadError is shown when Source fails. It defaults to "Could not load.".
	LoadError string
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
	if p.Source != "" {
		attrs["x-data"] = "goshLazy"
	}
	return attrs
}

// Disclosure shows and hides content with the native details element, without
// JavaScript. Its first child should be a DisclosureSummary.
func Disclosure(props DisclosureProps) templ.Component {
	err := errors.Join(checkClass(props.Attrs), checkReserved(props.Attrs, "open"))
	if props.Source != "" {
		err = errors.Join(err, checkReserved(props.Attrs, "x-data"))
	}
	return validated("Disclosure", err, disclosure(props))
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
