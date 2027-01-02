package ui

import (
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// Components that display data: lists, terms and values, events, tags and code.

// ListMarker is what comes before each item of a List. The zero value is
// MarkerBullet.
type ListMarker int

// List markers.
const (
	MarkerBullet ListMarker = iota
	// MarkerNumber numbers the items of an ordered list.
	MarkerNumber
	// MarkerNone is a list without markers.
	MarkerNone
)

var listClasses = map[ListMarker]string{
	MarkerBullet: "gosh-list gosh-list-bullet",
	MarkerNumber: "gosh-list gosh-list-number",
	MarkerNone:   "gosh-list",
}

// ListProps configures a List.
type ListProps struct {
	Marker ListMarker
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// List renders a ul, or an ol with MarkerNumber. Its children are li elements.
func List(props ListProps) templ.Component {
	err := errors.Join(checkKnown("marker", props.Marker, listClasses), checkClass(props.Attrs),
		checkReserved(props.Attrs, "role"))
	attrs := styled(props.Attrs, props.Class, listClasses[props.Marker])
	// Some screen readers forget that a list without markers is one.
	if props.Marker == MarkerNone {
		attrs["role"] = "list"
	}
	return validated("List", err, list(props.Marker == MarkerNumber, attrs))
}

// DataItem is a name and its value in a DataList.
type DataItem struct {
	Label, Value string
	// Content replaces Value, for a Badge, a Link and the like.
	Content templ.Component
}

// DataListProps configures a DataList. Items is required.
type DataListProps struct {
	Items []DataItem
	// Horizontal puts each value beside its name where there is room.
	Horizontal bool
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// DataList renders names and their values as a description list, as in the
// details of a record.
func DataList(props DataListProps) templ.Component {
	errs := []error{checkClass(props.Attrs)}
	if len(props.Items) == 0 {
		errs = append(errs, errors.New("Items is required"))
	}
	for i, item := range props.Items {
		if strings.TrimSpace(item.Label) == "" {
			errs = append(errs, fmt.Errorf("item %d needs a Label", i))
		}
	}
	base := "gosh-data-list"
	if props.Horizontal {
		base = "gosh-data-list gosh-data-list-horizontal"
	}
	return validated("DataList", errors.Join(errs...), dataList(props.Items, styled(props.Attrs, props.Class, base)))
}

// TimelineItem is an event of a Timeline.
type TimelineItem struct {
	Title, Description string
	// When is the date as the reader sees it, such as "2 March".
	When string
	// Time is the machine-readable form of When.
	Time time.Time
	// Content is shown below the description.
	Content templ.Component
}

// TimelineProps configures a Timeline. Items is required.
type TimelineProps struct {
	// Items are shown in the order given.
	Items []TimelineItem
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Timeline renders events in sequence, joined by a line.
func Timeline(props TimelineProps) templ.Component {
	errs := []error{checkClass(props.Attrs)}
	if len(props.Items) == 0 {
		errs = append(errs, errors.New("Items is required"))
	}
	for i, item := range props.Items {
		if strings.TrimSpace(item.Title) == "" {
			errs = append(errs, fmt.Errorf("item %d needs a Title", i))
		}
		if !item.Time.IsZero() && item.When == "" {
			errs = append(errs, fmt.Errorf("item %d has a Time and needs a When to show it", i))
		}
	}
	return validated("Timeline", errors.Join(errs...), timeline(props.Items, styled(props.Attrs, props.Class, "gosh-timeline")))
}

// TagProps configures a Tag. Label is required.
type TagProps struct {
	Label string
	// Dismissible adds a button that removes the tag from the page only.
	Dismissible bool
	// Remove holds the hx-* attributes of a button that removes the tag on the
	// server, such as hx-delete. By default the answer replaces the tag, so an
	// empty one with status 200 removes it. It excludes Dismissible.
	Remove templ.Attributes
	// RemoveLabel starts the name of the button. It defaults to "Remove".
	RemoveLabel string
	Palette     Palette
	Appearance  Appearance
	Size        Size
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

func (p TagProps) removable() bool { return p.Dismissible || p.Remove != nil }

// removeAttributes are those of the button that removes the tag.
func (p TagProps) removeAttributes() templ.Attributes {
	attrs := templ.Attributes{}
	if p.Dismissible {
		attrs["x-bind"] = "close"
		attrs["hidden"] = true
	} else {
		attrs["hx-target"] = "closest .gosh-tag"
		attrs["hx-swap"] = "outerHTML"
		maps.Copy(attrs, p.Remove)
	}
	attrs["type"] = "button"
	attrs["class"] = class.Merge("gosh-link gosh-close")
	attrs["aria-label"] = orDefault(p.RemoveLabel, "Remove") + " " + p.Label
	return attrs
}

// Tag renders a short neutral label, such as a category or a filter, that may
// be removed. For a status, use Badge.
func Tag(props TagProps) templ.Component {
	errs := []error{
		checkClass(props.Attrs), checkReserved(props.Attrs, "x-data", "x-bind"),
		checkReserved(props.Remove, "type", "class", "aria-label", "x-bind", "hidden"),
	}
	errs = append(errs,
		checkKnown("palette", props.Palette, palettes),
		checkKnown("appearance", props.Appearance, appearances),
		checkKnown("size", props.Size, labelSizes),
	)
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required"))
	}
	if props.Dismissible && props.Remove != nil {
		errs = append(errs, errors.New("Dismissible and Remove are two ways to remove; choose one"))
	}
	if props.Remove != nil && !hasRequest(props.Remove) {
		errs = append(errs, errors.New("Remove needs a request, such as hx-delete"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-tag", colorClasses(props.Appearance, props.Palette, PaletteAuto), labelSizes[props.Size])
	if props.removable() {
		attrs["x-data"] = "goshDismiss"
		if props.Remove != nil {
			attrs["x-bind"] = "server"
		}
	}
	return validated("Tag", errors.Join(errs...), tagLabel(props, attrs))
}

// CodeProps configures a Code.
type CodeProps struct {
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Code renders its children as code within a line of text.
func Code(props CodeProps) templ.Component {
	return validated("Code", checkClass(props.Attrs), code(styled(props.Attrs, props.Class, "gosh-code")))
}

// Kbd renders its children as a key to press.
func Kbd(props SlotProps) templ.Component {
	return validated("Kbd", checkClass(props.Attrs), kbd(styled(props.Attrs, props.Class, "gosh-kbd")))
}

// CodeBlockProps configures a CodeBlock. Label and Text are required.
type CodeBlockProps struct {
	// Label names the block, which can be scrolled with the keyboard.
	Label string
	// Text is the code, shown with its spaces and line breaks.
	Text string
	// Copy adds a button that copies Text. It needs theme.Script.
	Copy bool
	// CopyLabel, CopiedLabel and CopyFailedLabel are the texts of that button,
	// as in CopyButtonProps.
	CopyLabel, CopiedLabel, CopyFailedLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

func (p CodeBlockProps) copyButton() CopyButtonProps {
	return CopyButtonProps{
		Text: p.Text, Label: p.CopyLabel, Copied: p.CopiedLabel, Failed: p.CopyFailedLabel,
		Button: ButtonProps{Variant: Outline, Size: ButtonSm, Class: "self-start"},
	}
}

// CodeBlock renders several lines of code, which scroll sideways when long.
func CodeBlock(props CodeBlockProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "role", "aria-label", "tabindex")}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the block"))
	}
	if props.Text == "" {
		errs = append(errs, errors.New("Text is required"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-code-block")
	attrs["role"] = "region"
	attrs["aria-label"] = props.Label
	attrs["tabindex"] = "0"
	return validated("CodeBlock", errors.Join(errs...), codeBlock(props, attrs))
}
