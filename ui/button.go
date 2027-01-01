package ui

import (
	"errors"
	"fmt"
	"strings"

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
	// Danger is for destructive actions.
	Danger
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

// Class names are written in full so that Tailwind can detect them.
var (
	buttonVariants = map[ButtonVariant]string{
		Solid:   "border-transparent bg-primary text-on-primary hover:bg-primary-hover",
		Outline: "border-border text-foreground hover:bg-surface",
		Ghost:   "border-transparent text-foreground hover:bg-surface",
		Danger:  "border-transparent bg-danger text-on-danger hover:underline",
	}
	buttonSizes = map[ButtonSize]string{
		ButtonMd: "min-h-10 px-4 text-sm",
		ButtonSm: "min-h-8 px-3 text-sm",
		ButtonLg: "min-h-12 px-6 text-base",
	}
	iconSizes = map[ButtonSize]string{
		ButtonMd: "min-w-10 px-0",
		ButtonSm: "min-w-8 px-0",
		ButtonLg: "min-w-12 px-0",
	}
	buttonTypes = map[ButtonType]string{
		TypeButton: "button",
		TypeSubmit: "submit",
		TypeReset:  "reset",
	}
)

// ButtonProps configures a Button.
type ButtonProps struct {
	Variant  ButtonVariant
	Size     ButtonSize
	Type     ButtonType
	Disabled bool
	// Indicator shows a Spinner while an HTMX request of the button, or of its
	// form, is in flight. A button with its own request is disabled meanwhile.
	Indicator bool
	// IconLabel makes a square button with only an icon, and names it. The
	// children are the icon, hidden from assistive technology.
	IconLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds HTML attributes, such as hx-*, x-* and aria-*. Set the button
	// type with Type, not here.
	Attrs templ.Attributes
}

// buttonClass is the class of a button that a component renders by itself.
func buttonClass(variant ButtonVariant, size ButtonSize, extra string) string {
	return class.Merge("gosh-button", buttonVariants[variant], buttonSizes[size], extra)
}

func (p ButtonProps) validate() error {
	errs := []error{
		checkKnown("variant", p.Variant, buttonVariants),
		checkKnown("size", p.Size, buttonSizes),
		checkKnown("type", p.Type, buttonTypes),
		checkClass(p.Attrs),
	}
	if err := checkReserved(p.Attrs, "type"); err != nil {
		errs = append(errs, fmt.Errorf("set the type with Type: %w", err))
	}
	if p.IconLabel != "" {
		if strings.TrimSpace(p.IconLabel) == "" {
			errs = append(errs, errors.New("IconLabel must have text to name the button"))
		}
		errs = append(errs, checkReserved(p.Attrs, "aria-label", "aria-labelledby"))
	}
	return errors.Join(errs...)
}

func (p ButtonProps) attributes() templ.Attributes {
	extra, _ := p.Attrs["class"].(string)

	attrs := BoxProps{Attrs: p.Attrs}.attributes()
	shape, square := "", ""
	if p.IconLabel != "" {
		shape, square = "gosh-icon-button", iconSizes[p.Size]
		attrs["aria-label"] = p.IconLabel
	}
	attrs["class"] = class.Merge("gosh-button", shape, buttonVariants[p.Variant], buttonSizes[p.Size], square, extra, p.Class)
	attrs["type"] = buttonTypes[p.Type]
	if p.Disabled {
		attrs["disabled"] = true
	}
	if _, set := attrs["hx-disabled-elt"]; p.Indicator && !set && hasRequest(attrs) {
		attrs["hx-disabled-elt"] = "this"
	}
	return attrs
}

// Button renders a native button. Its accessible name comes from the children,
// or from IconLabel when they are only an icon.
func Button(props ButtonProps) templ.Component {
	return validated("Button", props.validate(), button(props))
}
