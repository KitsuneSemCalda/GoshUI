package ui

import (
	"errors"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// Direction is the main axis of a Stack. The zero value is Column.
type Direction int

// Stack directions.
const (
	Column Direction = iota
	Row
)

// Gap is the space between the children of a Stack. The zero value is GapMd.
type Gap int

// Stack gaps, backed by the --spacing-stack-* tokens.
const (
	GapMd Gap = iota
	GapNone
	GapXs
	GapSm
	GapLg
	GapXl
)

// Align places children on the cross axis. The zero value keeps the CSS default.
type Align int

// Stack alignments.
const (
	AlignDefault Align = iota
	AlignStart
	AlignCenter
	AlignEnd
	AlignStretch
	AlignBaseline
)

// Justify places children on the main axis. The zero value keeps the CSS default.
type Justify int

// Stack justifications.
const (
	JustifyDefault Justify = iota
	JustifyStart
	JustifyCenter
	JustifyEnd
	JustifyBetween
)

// Class names are written in full so that Tailwind can detect them.
var (
	directionClasses = map[Direction]string{
		Column: "flex-col",
		Row:    "flex-row",
	}
	gapClasses = map[Gap]string{
		GapMd:   "gap-stack-md",
		GapNone: "gap-0",
		GapXs:   "gap-stack-xs",
		GapSm:   "gap-stack-sm",
		GapLg:   "gap-stack-lg",
		GapXl:   "gap-stack-xl",
	}
	alignClasses = map[Align]string{
		AlignDefault:  "",
		AlignStart:    "items-start",
		AlignCenter:   "items-center",
		AlignEnd:      "items-end",
		AlignStretch:  "items-stretch",
		AlignBaseline: "items-baseline",
	}
	justifyClasses = map[Justify]string{
		JustifyDefault: "",
		JustifyStart:   "justify-start",
		JustifyCenter:  "justify-center",
		JustifyEnd:     "justify-end",
		JustifyBetween: "justify-between",
	}
)

// StackProps configures a Stack.
type StackProps struct {
	As        Element
	Direction Direction
	Gap       Gap
	Align     Align
	Justify   Justify
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds HTML attributes, such as id, hx-*, x-* and aria-*.
	Attrs templ.Attributes
}

func (p StackProps) validate() error {
	return errors.Join(
		checkKnown("element", p.As, elements),
		checkKnown("direction", p.Direction, directionClasses),
		checkKnown("gap", p.Gap, gapClasses),
		checkKnown("align", p.Align, alignClasses),
		checkKnown("justify", p.Justify, justifyClasses),
		checkClass(p.Attrs),
	)
}

func (p StackProps) box() BoxProps {
	extra, _ := p.Attrs["class"].(string)
	attrs := BoxProps{Attrs: p.Attrs}.attributes()
	delete(attrs, "class")

	return BoxProps{
		As: p.As,
		Class: class.Merge("flex", directionClasses[p.Direction], gapClasses[p.Gap],
			alignClasses[p.Align], justifyClasses[p.Justify], extra, p.Class),
		Attrs: attrs,
	}
}

// Stack lays out its children in a flex column or row with even spacing.
func Stack(props StackProps) templ.Component {
	return validated("Stack", props.validate(), stack(props))
}
