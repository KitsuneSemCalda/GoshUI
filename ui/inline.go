package ui

import (
	"errors"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// FlexProps configures a Flex. Its zero value is a row that does not wrap.
type FlexProps struct {
	As Element
	// Column stacks the children, and Reverse inverts their order. Keep the
	// order of the document when it carries meaning: screen readers and the
	// keyboard follow it.
	Column, Reverse bool
	Wrap            bool
	// Inline lets the Flex sit within a line of text.
	Inline  bool
	Gap     Gap
	Align   Align
	Justify Justify
	// Class adds classes, such as a responsive md:flex-row.
	Class string
	// Attrs adds HTML attributes, such as id, hx-*, x-* and aria-*.
	Attrs templ.Attributes
}

// Flex lays out its children with flexbox. Stack is the same for the usual
// column; Flex adds wrapping, reversing and inline display.
func Flex(props FlexProps) templ.Component {
	err := errors.Join(
		checkKnown("element", props.As, elements),
		checkKnown("gap", props.Gap, gapClasses),
		checkKnown("align", props.Align, alignClasses),
		checkKnown("justify", props.Justify, justifyClasses),
		checkClass(props.Attrs),
	)
	display, direction, wrap := "flex", "flex-row", ""
	if props.Inline {
		display = "inline-flex"
	}
	switch {
	case props.Column && props.Reverse:
		direction = "flex-col-reverse"
	case props.Column:
		direction = "flex-col"
	case props.Reverse:
		direction = "flex-row-reverse"
	}
	if props.Wrap {
		wrap = "flex-wrap"
	}
	attrs := styled(props.Attrs, props.Class,
		class.Merge(display, direction, wrap, gapClasses[props.Gap], alignClasses[props.Align], justifyClasses[props.Justify]))
	return validated("Flex", err, box(BoxProps{As: props.As, Attrs: attrs}))
}

// Mark highlights its children, as text that is relevant here. Highlight marks
// the matches of a search.
func Mark(props SlotProps) templ.Component {
	return validated("Mark", checkClass(props.Attrs), mark(styled(props.Attrs, props.Class, "gosh-mark")))
}

// Em renders its children with stress emphasis.
func Em(props SlotProps) templ.Component {
	return validated("Em", checkClass(props.Attrs), emphasis(styled(props.Attrs, props.Class)))
}

// SelectionMarkProps configures a Checkmark or a Radiomark.
type SelectionMarkProps struct {
	Checked bool
	// Indeterminate shows that only part is chosen. Radiomark rejects it.
	Indeterminate bool
	Disabled      bool
	Size          Size
	// Palette colors it instead of the primary color.
	Palette Palette
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

var markSizes = map[Size]string{SizeMd: "size-5", SizeSm: "size-4", SizeLg: "size-6"}

func selectionMark(name, base string, props SelectionMarkProps) templ.Component {
	err := errors.Join(
		checkKnown("size", props.Size, markSizes),
		checkKnown("palette", props.Palette, palettes),
		checkClass(props.Attrs),
		checkReserved(props.Attrs, "aria-hidden", "data-state", "data-disabled"),
	)
	if props.Checked && props.Indeterminate {
		err = errors.Join(err, errors.New("Checked and Indeterminate cannot be used together"))
	}
	attrs := styled(props.Attrs, props.Class, base, markSizes[props.Size], accentClasses[props.Palette])
	attrs["aria-hidden"] = "true"
	attrs["data-state"] = "unchecked"
	if props.Checked {
		attrs["data-state"] = "checked"
	}
	if props.Indeterminate {
		attrs["data-state"] = "indeterminate"
	}
	if props.Disabled {
		attrs["data-disabled"] = true
	}
	return validated(name, err, box(BoxProps{As: AsDiv, Attrs: attrs}))
}

// Checkmark draws the look of a checkbox. It is decoration: the element around
// it must say the state, as a Checkbox, an aria-checked or an aria-selected
// does.
func Checkmark(props SelectionMarkProps) templ.Component {
	return selectionMark("Checkmark", "gosh-checkmark", props)
}

// Radiomark draws the look of a radio button, with the rules of Checkmark.
func Radiomark(props SelectionMarkProps) templ.Component {
	var err error
	if props.Indeterminate {
		err = errors.New("Indeterminate cannot be shown by a Radiomark")
	}
	return validated("Radiomark", err, selectionMark("Radiomark", "gosh-checkmark gosh-radiomark", props))
}
