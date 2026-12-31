package ui

import (
	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// ButtonVariant is the visual style of a Button. The zero value is Solid.
type ButtonVariant int

// Button variants.
const (
	Solid ButtonVariant = iota
	Outline
	Ghost
)

// ButtonSize is the size of a Button. The zero value is ButtonMd.
type ButtonSize int

// Button sizes.
const (
	ButtonMd ButtonSize = iota
	ButtonSm
	ButtonLg
)

// ButtonType is the HTML type of a Button. The zero value is TypeButton, so a
// Button only submits a form when asked to.
type ButtonType int

// Button types.
const (
	TypeButton ButtonType = iota
	TypeSubmit
	TypeReset
)

const buttonBase = "inline-flex items-center justify-center gap-2 rounded-md border font-medium cursor-pointer " +
	"focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary " +
	"disabled:cursor-not-allowed disabled:opacity-50"

// Class names are written in full so that Tailwind can detect them.
var (
	buttonVariants = map[ButtonVariant]string{
		Solid:   "border-transparent bg-primary text-primary-fg hover:bg-primary-hover",
		Outline: "border-primary text-primary hover:bg-primary-subtle",
		Ghost:   "border-transparent text-primary hover:bg-primary-subtle",
	}
	buttonSizes = map[ButtonSize]string{
		ButtonMd: "min-h-10 px-4 text-sm",
		ButtonSm: "min-h-8 px-3 text-sm",
		ButtonLg: "min-h-12 px-6 text-base",
	}
	buttonTypes = map[ButtonType]string{
		TypeButton: "button",
		TypeSubmit: "submit",
		TypeReset:  "reset",
	}
)

// ButtonProps configures a Button. Unknown values fall back to the zero value.
type ButtonProps struct {
	Variant  ButtonVariant
	Size     ButtonSize
	Type     ButtonType
	Disabled bool
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds HTML attributes, such as hx-*, x-* and aria-*. A "type" entry
	// is ignored in favor of Type.
	Attrs templ.Attributes
}

func (p ButtonProps) attributes() templ.Attributes {
	variant, ok := buttonVariants[p.Variant]
	if !ok {
		variant = buttonVariants[Solid]
	}
	size, ok := buttonSizes[p.Size]
	if !ok {
		size = buttonSizes[ButtonMd]
	}
	kind, ok := buttonTypes[p.Type]
	if !ok {
		kind = buttonTypes[TypeButton]
	}
	extra, _ := p.Attrs["class"].(string)

	attrs := BoxProps{Attrs: p.Attrs}.attributes()
	attrs["class"] = class.Merge(buttonBase, variant, size, extra, p.Class)
	attrs["type"] = kind
	if p.Disabled {
		attrs["disabled"] = true
	}
	return attrs
}
