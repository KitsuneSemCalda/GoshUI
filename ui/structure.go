package ui

import (
	"errors"

	"github.com/a-h/templ"
)

// Layout helpers: grids that fit themselves, corners, sticky and full-width
// parts, and long text.

// ColumnWidth is the least width of a column of a SimpleGrid. The zero value is
// WidthMd.
type ColumnWidth int

// Column widths: 8rem, 12rem and 18rem.
const (
	WidthMd ColumnWidth = iota
	WidthSm
	WidthLg
)

var columnWidths = map[ColumnWidth]string{
	WidthSm: "grid-cols-[repeat(auto-fit,minmax(min(8rem,100%),1fr))]",
	WidthMd: "grid-cols-[repeat(auto-fit,minmax(min(12rem,100%),1fr))]",
	WidthLg: "grid-cols-[repeat(auto-fit,minmax(min(18rem,100%),1fr))]",
}

// SimpleGridProps configures a SimpleGrid.
type SimpleGridProps struct {
	As       Element
	MinWidth ColumnWidth
	Gap      Gap
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// SimpleGrid puts as many equal columns side by side as fit, without
// breakpoints.
func SimpleGrid(props SimpleGridProps) templ.Component {
	err := errors.Join(
		checkKnown("element", props.As, elements),
		checkKnown("width", props.MinWidth, columnWidths),
		checkKnown("gap", props.Gap, gapClasses),
		checkClass(props.Attrs),
	)
	attrs := styled(props.Attrs, props.Class, "grid", columnWidths[props.MinWidth], gapClasses[props.Gap])
	return validated("SimpleGrid", err, box(BoxProps{As: props.As, Attrs: attrs}))
}

// Corner is where a Float sits. The zero value is CornerTopEnd.
type Corner int

// Corners. Start and end follow the direction of the text.
const (
	CornerTopEnd Corner = iota
	CornerTopStart
	CornerBottomEnd
	CornerBottomStart
)

var cornerClasses = map[Corner]string{
	CornerTopEnd:      "gosh-float gosh-float-top-end",
	CornerTopStart:    "gosh-float gosh-float-top-start",
	CornerBottomEnd:   "gosh-float gosh-float-bottom-end",
	CornerBottomStart: "gosh-float gosh-float-bottom-start",
}

// FloatProps configures a Float.
type FloatProps struct {
	Corner Corner
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Float centers its children on a corner of the nearest positioned ancestor,
// such as a Box with the class relative: a Badge on an Avatar, for instance.
func Float(props FloatProps) templ.Component {
	err := errors.Join(checkKnown("corner", props.Corner, cornerClasses), checkClass(props.Attrs))
	attrs := styled(props.Attrs, props.Class, cornerClasses[props.Corner])
	return validated("Float", err, box(BoxProps{Attrs: attrs}))
}

// StickyProps configures a Sticky.
type StickyProps struct {
	As Element
	// Bottom sticks to the bottom instead of the top.
	Bottom bool
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Sticky keeps its children in view while the page scrolls past them. A tall one
// can hide the focused element behind it, so keep it short.
func Sticky(props StickyProps) templ.Component {
	err := errors.Join(checkKnown("element", props.As, elements), checkClass(props.Attrs))
	side := "gosh-sticky"
	if props.Bottom {
		side = "gosh-sticky gosh-sticky-bottom"
	}
	attrs := styled(props.Attrs, props.Class, side)
	return validated("Sticky", err, box(BoxProps{As: props.As, Attrs: attrs}))
}

var bleedClasses = map[Gap]string{
	GapMd: "-mx-stack-md",
	GapXs: "-mx-stack-xs",
	GapSm: "-mx-stack-sm",
	GapLg: "-mx-stack-lg",
	GapXl: "-mx-stack-xl",
}

// BleedProps configures a Bleed.
type BleedProps struct {
	// Size is how far it reaches on each side: give the padding of the parent.
	Size Gap
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Bleed lets its children reach past the side padding of its parent, such as a
// picture from edge to edge of a Card.
func Bleed(props BleedProps) templ.Component {
	err := errors.Join(checkKnown("size", props.Size, bleedClasses), checkClass(props.Attrs))
	attrs := styled(props.Attrs, props.Class, bleedClasses[props.Size])
	return validated("Bleed", err, box(BoxProps{Attrs: attrs}))
}

// Prose styles long text written in plain HTML, such as headings, paragraphs,
// lists and code. It does not sanitize anything: never put HTML from users in
// it with templ.Raw.
func Prose(props SlotProps) templ.Component {
	return slot("Prose", "gosh-prose", AsDiv, props)
}
