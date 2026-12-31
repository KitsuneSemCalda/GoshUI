package ui

import (
	"errors"

	"github.com/a-h/templ"
)

// ContainerSize is the maximum width of a Container. The zero value is
// ContainerLg.
type ContainerSize int

// Container sizes.
const (
	ContainerLg ContainerSize = iota
	ContainerSm
	ContainerMd
	ContainerXl
)

var containerSizes = map[ContainerSize]string{
	ContainerSm: "max-w-xl", ContainerMd: "max-w-3xl",
	ContainerLg: "max-w-5xl", ContainerXl: "max-w-7xl",
}

// ContainerProps configures a Container.
type ContainerProps struct {
	As   Element
	Size ContainerSize
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Container centers its children and limits their width.
func Container(props ContainerProps) templ.Component {
	err := errors.Join(
		checkKnown("element", props.As, elements),
		checkKnown("size", props.Size, containerSizes),
		checkClass(props.Attrs),
	)
	attrs := styled(props.Attrs, props.Class, "mx-auto w-full px-4", containerSizes[props.Size])
	return validated("Container", err, box(BoxProps{As: props.As, Attrs: attrs}))
}

// Columns is the largest number of columns of a Grid. The zero value is
// OneColumn.
type Columns int

// Grid columns. Narrow screens always start with one.
const (
	OneColumn Columns = iota
	TwoColumns
	ThreeColumns
	FourColumns
)

var columnClasses = map[Columns]string{
	OneColumn:    "grid-cols-1",
	TwoColumns:   "grid-cols-1 sm:grid-cols-2",
	ThreeColumns: "grid-cols-1 sm:grid-cols-2 lg:grid-cols-3",
	FourColumns:  "grid-cols-1 sm:grid-cols-2 lg:grid-cols-4",
}

// GridProps configures a Grid.
type GridProps struct {
	As      Element
	Columns Columns
	Gap     Gap
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Grid lays out its children in equal columns that collapse on narrow screens.
func Grid(props GridProps) templ.Component {
	err := errors.Join(
		checkKnown("element", props.As, elements),
		checkKnown("columns", props.Columns, columnClasses),
		checkKnown("gap", props.Gap, gapClasses),
		checkClass(props.Attrs),
	)
	attrs := styled(props.Attrs, props.Class, "grid", columnClasses[props.Columns], gapClasses[props.Gap])
	return validated("Grid", err, box(BoxProps{As: props.As, Attrs: attrs}))
}

// SlotProps configures a component that only needs extra classes and
// attributes.
type SlotProps struct {
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

func slot(name, base string, as Element, props SlotProps) templ.Component {
	err := errors.Join(checkKnown("element", as, elements), checkClass(props.Attrs))
	return validated(name, err, box(BoxProps{As: as, Attrs: styled(props.Attrs, props.Class, base)}))
}

// Separator renders a thematic break.
func Separator(props SlotProps) templ.Component {
	return validated("Separator", checkClass(props.Attrs), separator(styled(props.Attrs, props.Class, "gosh-separator")))
}

// CardProps configures a Card.
type CardProps struct {
	As Element
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Card groups related content in a bordered surface.
func Card(props CardProps) templ.Component {
	return slot("Card", "gosh-card", props.As, SlotProps{props.Class, props.Attrs})
}

// CardHeader holds the title of a Card.
func CardHeader(props SlotProps) templ.Component {
	return slot("CardHeader", "gosh-card-header", AsHeader, props)
}

// CardBody holds the content of a Card.
func CardBody(props SlotProps) templ.Component {
	return slot("CardBody", "gosh-card-body", AsDiv, props)
}

// CardFooter holds the actions of a Card.
func CardFooter(props SlotProps) templ.Component {
	return slot("CardFooter", "gosh-card-footer", AsFooter, props)
}
