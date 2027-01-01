package ui

import (
	"errors"
	"strings"

	"github.com/a-h/templ"
)

// HoverCardProps configures a HoverCard. ID and Href are required, and so is
// Content or Source.
type HoverCardProps struct {
	ID string
	// Href is where the link goes. It must lead to what the card previews, since
	// touch screens never show the card.
	Href string
	// External allows an address on another site.
	External bool
	Content  templ.Component
	// Source answers with the content of the card, loaded by HTMX when the
	// pointer or the focus first reaches the link.
	Source string
	// Class adds classes to the card.
	Class string
}

// HoverCard renders a link, given by the children, that previews its target on
// hover and focus. CSS shows the card and Escape hides it.
func HoverCard(props HoverCardProps) templ.Component {
	link := LinkProps{Href: props.Href, External: props.External}
	errs := []error{checkID(props.ID), link.validate()}
	if props.Content == nil && props.Source == "" {
		errs = append(errs, errors.New("Content or Source is required"))
	}
	attrs := link.attributes("gosh-link underline")
	attrs["aria-describedby"] = props.ID
	card := styled(nil, props.Class, "gosh-card-preview")
	card["id"] = props.ID
	if props.Source != "" {
		card["hx-get"] = props.Source
		card["hx-trigger"] = "mouseenter from:closest .gosh-hover-card once, focusin from:closest .gosh-hover-card once"
		card["hx-target"] = "this"
		card["hx-swap"] = "innerHTML"
		card["hx-push-url"] = "false"
	}
	return validated("HoverCard", errors.Join(errs...), hoverCard(props, attrs, card))
}

// ToggleTipProps configures a ToggleTip. ID, Label and Text are required.
type ToggleTipProps struct {
	ID string
	// Label names the button, such as "About the plan".
	Label, Text string
}

// ToggleTip renders a button that shows a short explanation on click, which
// touch screens and keyboards reach, unlike a Tooltip. It needs no script.
func ToggleTip(props ToggleTipProps) templ.Component {
	errs := []error{checkID(props.ID)}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the button"))
	}
	if strings.TrimSpace(props.Text) == "" {
		errs = append(errs, errors.New("Text is required"))
	}
	return validated("ToggleTip", errors.Join(errs...), toggleTip(props))
}

// ActionBarProps configures an ActionBar. Name and Label are required.
type ActionBarProps struct {
	// Name is the name of the checkboxes that choose what the actions apply to.
	Name string
	// Label names the bar.
	Label string
	// CountLabel follows the number of chosen items. It defaults to "selected".
	CountLabel string
	// ClearLabel names the button that unchecks all. It defaults to "Clear".
	ClearLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// ActionBar holds the actions on the checked items, given by the children. Put
// it in the form of the checkboxes. Alpine.js counts them and hides the bar
// while there are none; without it the bar is always shown.
func ActionBar(props ActionBarProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "role", "aria-label", "x-bind")}
	if props.Name == "" {
		errs = append(errs, errors.New("Name is required"))
	}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the bar"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-action-bar")
	attrs["role"] = "region"
	attrs["aria-label"] = props.Label
	attrs["x-bind"] = "bar"
	return validated("ActionBar", errors.Join(errs...), actionBar(props, attrs))
}
