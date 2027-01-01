package ui

import (
	"errors"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// Components that frame an application: actions with icons, groups of buttons
// and the link that skips the navigation.

// IconButton is a Button with only an icon, given as its children. The label
// names it. It is Button with IconLabel set.
func IconButton(label string, props ButtonProps) templ.Component {
	props.IconLabel = label
	var err error
	if label == "" {
		err = errors.New("label is required to name the button")
	}
	return validated("IconButton", errors.Join(err, props.validate()), button(props))
}

// CloseButtonProps configures a CloseButton.
type CloseButtonProps struct {
	// Label names the button. It defaults to "Close".
	Label string
	Size  ButtonSize
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs says what the button closes, with command and commandfor, hx-* or
	// x-*.
	Attrs templ.Attributes
}

// CloseButton renders a discreet button with a cross. By itself it closes
// nothing: say what it does in Attrs.
func CloseButton(props CloseButtonProps) templ.Component {
	button := ButtonProps{
		Variant:   Ghost,
		Size:      props.Size,
		IconLabel: orDefault(props.Label, "Close"),
		Class:     class.Merge("text-xl", props.Class),
		Attrs:     props.Attrs,
	}
	return validated("CloseButton", button.validate(), iconClose(button))
}

// ButtonGroupProps configures a ButtonGroup. Label is required.
type ButtonGroupProps struct {
	// Label names the group for assistive technology.
	Label string
	// Attached joins the buttons into one bar. It does not wrap, so keep it
	// short enough for a narrow screen.
	Attached bool
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// ButtonGroup renders its children, buttons or button links, as one group of
// related actions. Each keeps its own place in the Tab order.
func ButtonGroup(props ButtonGroupProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "role", "aria-label", "aria-labelledby")}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the group"))
	}
	base := "gosh-button-group"
	if props.Attached {
		base = "gosh-button-group gosh-button-group-attached"
	}
	attrs := styled(props.Attrs, props.Class, base)
	attrs["role"] = "group"
	attrs["aria-label"] = props.Label
	return validated("ButtonGroup", errors.Join(errs...), buttonGroup(attrs))
}

// SkipNavProps configures a SkipNav.
type SkipNavProps struct {
	// Target is the id of the element where the content starts. It defaults to
	// "main".
	Target string
	// Label is the text of the link. It defaults to "Skip to content".
	Label string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// SkipNav renders a link past the navigation, shown when it has the focus. Put
// it first in the body, and give the Target element tabindex="-1" so that it
// takes the focus in every browser.
func SkipNav(props SkipNavProps) templ.Component {
	target := orDefault(props.Target, "main")
	err := errors.Join(checkID(target), checkClass(props.Attrs), checkReserved(props.Attrs, "href"))
	attrs := styled(props.Attrs, props.Class, "gosh-skip-nav underline")
	return validated("SkipNav", err, skipNav(target, orDefault(props.Label, "Skip to content"), attrs))
}
