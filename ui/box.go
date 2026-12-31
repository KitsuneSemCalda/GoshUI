package ui

import (
	"maps"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	_ "github.com/KitsuneSemCalda/GoshUI/theme" // Vendors the design tokens.
	"github.com/a-h/templ"
)

// Element is the HTML element a component renders.
type Element int

// Elements a Box or Stack can render. The zero value is AsDiv.
const (
	AsDiv Element = iota
	AsSection
	AsArticle
	AsNav
	AsMain
	AsHeader
	AsFooter
	AsAside
	AsForm
	AsUL
	AsOL
	AsLI
)

// BoxProps configures a Box.
type BoxProps struct {
	As Element
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds HTML attributes, such as id, hx-*, x-* and aria-*.
	Attrs templ.Attributes
}

// attributes returns Attrs with every class source merged into one attribute.
func (p BoxProps) attributes() templ.Attributes {
	attrs := maps.Clone(p.Attrs)
	if attrs == nil {
		attrs = templ.Attributes{}
	}
	extra, _ := attrs["class"].(string)
	delete(attrs, "class")
	if merged := class.Merge(extra, p.Class); merged != "" {
		attrs["class"] = merged
	}
	return attrs
}
