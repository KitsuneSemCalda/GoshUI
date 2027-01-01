package ui

import (
	"errors"
	"maps"
	"strings"

	"github.com/a-h/templ"
)

// Placement is where a Dialog appears. The zero value is PlacementCenter.
type Placement int

// Dialog placements.
const (
	PlacementCenter Placement = iota
	// PlacementEnd is a drawer on the side where lines of text end.
	PlacementEnd
	// PlacementStart is a drawer on the side where lines of text start, the usual
	// place of a menu.
	PlacementStart
	// PlacementBottom is a drawer along the bottom of the screen.
	PlacementBottom
)

var placements = map[Placement]string{
	PlacementCenter: "gosh-dialog",
	PlacementEnd:    "gosh-dialog gosh-drawer",
	PlacementStart:  "gosh-dialog gosh-drawer gosh-drawer-start",
	PlacementBottom: "gosh-dialog gosh-drawer-bottom",
}

// DialogProps configures a Dialog. ID and Title are required.
type DialogProps struct {
	ID, Title string
	Placement Placement
	// Source is a URL that HTMX loads below the children when the dialog is
	// first opened.
	Source string
	// LoadError is shown when Source fails. It defaults to "Could not load.".
	LoadError string
	// CloseLabel names the close button. It defaults to "Close".
	CloseLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

func (p DialogProps) titleID() string { return p.ID + "-title" }

func (p DialogProps) closeLabel() string {
	if p.CloseLabel == "" {
		return "Close"
	}
	return p.CloseLabel
}

// Dialog renders a native modal dialog, opened by a DialogTrigger. The browser
// keeps focus inside it, closes it with Escape and restores focus.
func Dialog(props DialogProps) templ.Component {
	errs := []error{
		checkID(props.ID), checkKnown("placement", props.Placement, placements),
		checkClass(props.Attrs), checkReserved(props.Attrs, "id", "aria-labelledby"),
	}
	if strings.TrimSpace(props.Title) == "" {
		errs = append(errs, errors.New("Title is required to name the dialog"))
	}
	attrs := styled(props.Attrs, props.Class, placements[props.Placement])
	attrs["id"] = props.ID
	attrs["aria-labelledby"] = props.titleID()
	errs = append(errs, lazyContainer(props.Source, props.Attrs, attrs))
	return validated("Dialog", errors.Join(errs...), dialog(props, attrs))
}

// lazyContainer prepares the element that holds a lazy region.
func lazyContainer(source string, caller, attrs templ.Attributes) error {
	if source == "" {
		return nil
	}
	attrs["x-data"] = "goshLazy"
	return checkReserved(caller, "x-data")
}

// commandButton is a Button that acts on the element with the given id.
func commandButton(name, id string, props ButtonProps, set templ.Attributes) templ.Component {
	var reserved []string
	for attribute := range set {
		reserved = append(reserved, attribute)
	}
	err := errors.Join(checkID(id), props.validate(), checkReserved(props.Attrs, reserved...))

	attrs := maps.Clone(props.Attrs)
	if attrs == nil {
		attrs = templ.Attributes{}
	}
	maps.Copy(attrs, set)
	props.Attrs = attrs
	if err != nil {
		return validated(name, err, nil)
	}
	return button(props)
}

// DialogTrigger is a Button that opens the Dialog with the given ID. It uses
// the command attribute, so it needs no JavaScript.
func DialogTrigger(id string, props ButtonProps) templ.Component {
	return commandButton("DialogTrigger", id, props, templ.Attributes{"command": "show-modal", "commandfor": id})
}

// DialogClose is a Button that closes the Dialog with the given ID.
func DialogClose(id string, props ButtonProps) templ.Component {
	return commandButton("DialogClose", id, props, templ.Attributes{"command": "close", "commandfor": id})
}

// PopoverProps configures a Popover. ID is required.
type PopoverProps struct {
	ID string
	// Source is a URL that HTMX loads below the children when the popover is
	// first opened.
	Source string
	// LoadError is shown when Source fails. It defaults to "Could not load.".
	LoadError string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Popover renders content shown over the page by a PopoverTrigger. Escape or a
// click outside closes it. Fill it with links and buttons; it is not an ARIA
// menu.
func Popover(props PopoverProps) templ.Component {
	err := errors.Join(checkID(props.ID), checkClass(props.Attrs), checkReserved(props.Attrs, "id", "popover"))
	attrs := styled(props.Attrs, props.Class, "gosh-popover")
	attrs["id"] = props.ID
	attrs["popover"] = "auto"
	err = errors.Join(err, lazyContainer(props.Source, props.Attrs, attrs))
	return validated("Popover", err, popover(props.Source, props.LoadError, attrs))
}

// PopoverTrigger is a Button that toggles the Popover with the given ID.
func PopoverTrigger(id string, props ButtonProps) templ.Component {
	return commandButton("PopoverTrigger", id, props, templ.Attributes{"popovertarget": id})
}
