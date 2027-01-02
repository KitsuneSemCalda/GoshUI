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
	// Danger is for destructive actions. It takes no other Palette.
	Danger
	// Subtle fills with a light tint of the Palette.
	Subtle
	// Plain is only text.
	Plain
)

// ButtonSize is the Size of a Button.
type ButtonSize = Size

// Button sizes.
const (
	ButtonMd = SizeMd
	ButtonSm = SizeSm
	ButtonLg = SizeLg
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
	buttonSizes = map[ButtonSize]string{
		ButtonMd: "min-h-control-md px-4 text-sm",
		ButtonSm: "min-h-control-sm px-3 text-sm",
		ButtonLg: "min-h-control-lg px-6 text-base",
	}
	iconSizes = map[ButtonSize]string{
		ButtonMd: "min-w-control-md px-0",
		ButtonSm: "min-w-control-sm px-0",
		ButtonLg: "min-w-control-lg px-0",
	}
	buttonTypes = map[ButtonType]string{
		TypeButton: "button",
		TypeSubmit: "submit",
		TypeReset:  "reset",
	}
)

// ButtonProps configures a Button.
type ButtonProps struct {
	Variant ButtonVariant
	// Palette changes the color of the Variant.
	Palette  Palette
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

var errDangerPalette = errors.New("the Danger variant has its own color; use Solid with a Palette")

// buttonClass is the class of a button that a component renders by itself.
func buttonClass(variant ButtonVariant, size ButtonSize, extra string) string {
	return class.Merge("gosh-button", buttonColors(variant, PaletteAuto), buttonSizes[size], extra)
}

func (p ButtonProps) validate() error {
	errs := []error{
		checkColors(p.Variant, p.Palette),
		checkKnown("size", p.Size, buttonSizes),
		checkKnown("type", p.Type, buttonTypes),
		checkClass(p.Attrs),
	}
	errs = append(errs, checkReserved(p.Attrs, "disabled"))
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
	attrs["class"] = class.Merge("gosh-button", shape, buttonColors(p.Variant, p.Palette), buttonSizes[p.Size], square, extra, p.Class)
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
