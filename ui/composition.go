package ui

import (
	"errors"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// ToggleProps configures a Toggle. ID, Name and Label are required.
type ToggleProps struct {
	ID, Name, Label string
	// Value is sent while it is on. It defaults to "on".
	Value             string
	Checked, Disabled bool
	// Icon shows the children instead of Label, which still names the control.
	Icon bool
	// ValidateURL is posted by HTMX when it changes. It answers with the whole
	// Toggle.
	ValidateURL string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input, such as hx-* and x-*.
	Attrs templ.Attributes
}

func (p ToggleProps) field() formField {
	return formField{id: p.ID, name: p.Name, label: p.Label}
}

func (p ToggleProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-overlaid", p.Attrs, false, p.Disabled)
	attrs["type"] = "checkbox"
	attrs["value"] = orDefault(p.Value, "on")
	if p.Checked {
		attrs["checked"] = true
	}
	if p.Icon {
		attrs["aria-label"] = p.Label
	}
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

// Toggle is a button that stays pressed: a native checkbox drawn as one, so a
// form sends it without any script.
func Toggle(props ToggleProps) templ.Component {
	err := errors.Join(
		props.field().validate(props.Attrs, "id", "name", "type", "value", "checked", "disabled", "aria-label", "aria-labelledby"),
		checkValidation(props.ValidateURL, props.Attrs),
	)
	return validated("Toggle", err, toggle(props))
}

// ToggleGroup is a CheckboxGroup drawn as a row of toggles, where any number
// can be on. For a single choice use SegmentedControl. It has no SelectAll.
func ToggleGroup(props CheckboxGroupProps) templ.Component {
	errs := []error{props.validate(), checkPlain(props.Options)}
	if props.SelectAll != "" {
		errs = append(errs, errors.New("SelectAll is not available in a ToggleGroup"))
	}
	return validated("ToggleGroup", errors.Join(errs...), toggleGroup(props))
}

func (p CheckboxGroupProps) toggleAttributes(i int, option Option) templ.Attributes {
	attrs := p.boxAttributes(i, option)
	attrs["class"] = "gosh-overlaid"
	return attrs
}

// LinkBox holds a LinkOverlay, whose link then covers the whole box. Other
// links and buttons inside stay above it.
func LinkBox(props BoxProps) templ.Component {
	attrs := styled(props.Attrs, props.Class, "gosh-link-box")
	return validated("LinkBox", props.validate(), box(BoxProps{As: props.As, Surface: props.Surface, Attrs: attrs}))
}

// LinkOverlay renders a link that can be clicked anywhere on the surrounding
// LinkBox. Its children name it, so keep them short.
func LinkOverlay(props LinkProps) templ.Component {
	err := errors.Join(
		checkClass(props.Attrs),
		checkReserved(props.Attrs, "href"),
		checkExternal(props.Href, props.External),
	)
	if strings.TrimSpace(props.Href) == "" {
		err = errors.Join(err, errors.New("Href is required"))
	}
	attrs := props.attributes(class.Merge("gosh-link gosh-link-overlay"))
	return validated("LinkOverlay", err, linkOverlay(props.Href, attrs))
}
