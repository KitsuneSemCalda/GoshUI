package ui

import (
	"errors"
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

var elements = map[Element]bool{
	AsDiv: true, AsSection: true, AsArticle: true, AsNav: true,
	AsMain: true, AsHeader: true, AsFooter: true, AsAside: true,
	AsForm: true, AsUL: true, AsOL: true, AsLI: true,
}

// BoxProps configures a Box.
type BoxProps struct {
	As Element
	// Surface gives the element a background, outline or elevation.
	Surface Surface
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
	if merged := class.Merge(surfaceClasses[p.Surface], extra, p.Class); merged != "" {
		attrs["class"] = merged
	}
	return attrs
}

func (p BoxProps) validate() error {
	return errors.Join(checkKnown("element", p.As, elements), checkKnown("surface", p.Surface, surfaceClasses), checkClass(p.Attrs))
}

// Box renders a single element, with no styling unless a Surface is set.
func Box(props BoxProps) templ.Component {
	return validated("Box", props.validate(), box(props))
}
