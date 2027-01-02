package ui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// TourStep is one stop of a Tour. Title and Text are required.
type TourStep struct {
	Title, Text string
	// Target is the id of the element that the step is about, which is outlined
	// and brought into view.
	Target string
}

// TourProps configures a Tour. ID, Label and Steps are required.
type TourProps struct {
	// ID identifies the panel. Open it with a PopoverTrigger of this ID.
	ID, Label string
	Steps     []TourStep
	// BackLabel, NextLabel, DoneLabel and CloseLabel are the text of the
	// buttons.
	BackLabel, NextLabel, DoneLabel, CloseLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Tour walks through parts of a page, one step at a time, in a popover at the
// bottom. Escape closes it. Without Alpine it shows all the steps at once.
func Tour(props TourProps) templ.Component {
	errs := []error{
		checkID(props.ID), checkClass(props.Attrs),
		checkReserved(props.Attrs, "id", "popover", "role", "aria-label", "x-data", "x-bind"),
	}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the tour"))
	}
	if len(props.Steps) == 0 {
		errs = append(errs, errors.New("Steps is required"))
	}
	for i, step := range props.Steps {
		if strings.TrimSpace(step.Title) == "" || strings.TrimSpace(step.Text) == "" {
			errs = append(errs, fmt.Errorf("step %d needs Title and Text", i))
		}
		if step.Target != "" {
			errs = append(errs, checkID(step.Target))
		}
	}
	attrs := styled(props.Attrs, props.Class, "gosh-popover gosh-tour")
	return validated("Tour", errors.Join(errs...), tour(props, attrs))
}

// FloatingPanelProps configures a FloatingPanel. ID and Title are required.
type FloatingPanelProps struct {
	// ID identifies the panel. Open it with a PopoverTrigger of this ID.
	ID, Title string
	// MoveLabel names the button that moves it, by dragging or with the arrow
	// keys. It defaults to "Move panel".
	MoveLabel string
	// CloseLabel defaults to "Close".
	CloseLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// FloatingPanel is a window over the page that stays open while the page is
// used, and can be moved. It holds its children.
func FloatingPanel(props FloatingPanelProps) templ.Component {
	errs := []error{
		checkID(props.ID), checkClass(props.Attrs),
		checkReserved(props.Attrs, "id", "popover", "role", "aria-labelledby", "x-data", "x-bind"),
	}
	if strings.TrimSpace(props.Title) == "" {
		errs = append(errs, errors.New("Title is required to name the panel"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-floating")
	return validated("FloatingPanel", errors.Join(errs...), floatingPanel(props, attrs))
}

// DownloadButtonProps configures a DownloadButton. Href is required.
type DownloadButtonProps struct {
	// Href is a file of this site: browsers ignore the name given to a file of
	// another one.
	Href string
	// Filename is suggested for the saved file. Without it the server's is used.
	Filename string
	Variant  ButtonVariant
	Size     ButtonSize
	Palette  Palette
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// DownloadButton is a link drawn as a button that saves a file. The server
// checks that the user may have it.
func DownloadButton(props DownloadButtonProps) templ.Component {
	errs := []error{
		checkColors(props.Variant, props.Palette),
		checkKnown("size", props.Size, buttonSizes),
		checkClass(props.Attrs),
		checkReserved(props.Attrs, "href", "download", "hx-boost"),
	}
	if props.Href == "" || isExternal(props.Href) {
		errs = append(errs, errors.New("Href is required and must be on this site"))
	}
	if strings.ContainsAny(props.Filename, "/\\\x00\r\n") {
		errs = append(errs, errors.New("Filename must be a name, without a path"))
	}
	attrs := styled(props.Attrs, "", class.Merge("gosh-button", buttonColors(props.Variant, props.Palette), buttonSizes[props.Size], props.Class))
	attrs["download"] = true
	if props.Filename != "" {
		attrs["download"] = props.Filename
	}
	// A boosted page would load the file in place of itself.
	attrs["hx-boost"] = "false"
	return validated("DownloadButton", errors.Join(errs...), linkOverlay(props.Href, attrs))
}
