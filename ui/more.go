package ui

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// AccordionItem is one section of an Accordion.
type AccordionItem struct {
	Title   string
	Content templ.Component
	// Source is a URL that HTMX loads into the section when it is first opened.
	// Content is then optional.
	Source string
	Open   bool
}

// AccordionProps configures an Accordion. ID and Items are required.
type AccordionProps struct {
	ID    string
	Items []AccordionItem
	// Multiple lets more than one section stay open.
	Multiple bool
	// LoadError is shown when the Source of an item fails. It defaults to
	// "Could not load.".
	LoadError string
	// Class adds classes.
	Class string
	Attrs templ.Attributes
}

func (p AccordionProps) itemAttributes(item AccordionItem) templ.Attributes {
	attrs := templ.Attributes{"class": "gosh-accordion-item"}
	if !p.Multiple {
		attrs["name"] = p.ID
	}
	if item.Open {
		attrs["open"] = true
	}
	if item.Source != "" {
		attrs["x-data"] = "goshLazy"
	}
	return attrs
}

// Accordion renders sections that open and close, with native details elements.
func Accordion(props AccordionProps) templ.Component {
	errs := []error{checkID(props.ID), checkClass(props.Attrs), checkReserved(props.Attrs, "id")}
	if len(props.Items) == 0 {
		errs = append(errs, errors.New("Items is required"))
	}
	open := 0
	for i, item := range props.Items {
		if item.Title == "" || item.Content == nil && item.Source == "" {
			errs = append(errs, fmt.Errorf("item %d needs Title and Content or Source", i))
		}
		if item.Open {
			open++
		}
	}
	if open > 1 && !props.Multiple {
		errs = append(errs, errors.New("only one item can be Open without Multiple"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-accordion")
	attrs["id"] = props.ID
	return validated("Accordion", errors.Join(errs...), accordion(props, attrs))
}

// NumberFieldProps configures a NumberField. ID, Name and Label are required.
type NumberFieldProps struct {
	ID, Name, Label string
	Value           int
	// Min and Max limit the value. Both zero means no limits.
	Min, Max int
	// Step is added by each button. It defaults to 1.
	Step               int
	Help, Error        string
	Required, Disabled bool
	// ValidateURL is posted by HTMX when the value changes. It answers with the
	// whole field.
	ValidateURL string
	// DecreaseLabel and IncreaseLabel name the buttons.
	DecreaseLabel, IncreaseLabel string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input.
	Attrs templ.Attributes
	// Size is that of the control.
	Size Size
}

func (p NumberFieldProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p NumberFieldProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-input"+" "+controlSizes[p.Size], p.Attrs, p.Required, p.Disabled)
	attrs["type"] = "number"
	attrs["value"] = strconv.Itoa(p.Value)
	attrs["step"] = strconv.Itoa(max(p.Step, 1))
	attrs["x-ref"] = "input"
	if p.Min != 0 || p.Max != 0 {
		attrs["min"] = strconv.Itoa(p.Min)
		attrs["max"] = strconv.Itoa(p.Max)
	}
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

// NumberField renders a number input with buttons to decrease and increase it.
func NumberField(props NumberFieldProps) templ.Component {
	if err := checkKnown("size", props.Size, controlSizes); err != nil {
		return validated("NumberField", err, nil)
	}
	errs := []error{
		props.field().validate(props.Attrs, "id", "name", "type", "value", "min", "max", "step",
			"required", "disabled", "aria-invalid", "aria-describedby", "x-ref"),
		checkValidation(props.ValidateURL, props.Attrs),
	}
	if props.Step < 0 || props.Max < props.Min {
		errs = append(errs, errors.New("Step cannot be negative and Max cannot be below Min"))
	}
	return validated("NumberField", errors.Join(errs...), numberField(props))
}

// SliderFieldProps configures a SliderField. ID, Name and Label are required.
type SliderFieldProps struct {
	ID, Name, Label string
	// Value must be between Min and Max.
	Value, Min int
	// Max defaults to 100.
	Max int
	// Step defaults to 1.
	Step        int
	Help, Error string
	Disabled    bool
	// ValidateURL is posted by HTMX when the value changes. It answers with the
	// whole field.
	ValidateURL string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input.
	Attrs templ.Attributes
}

func (p SliderFieldProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p SliderFieldProps) maximum() int {
	if p.Max == 0 {
		return 100
	}
	return p.Max
}

func (p SliderFieldProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-slider", p.Attrs, false, p.Disabled)
	attrs["type"] = "range"
	attrs["value"] = strconv.Itoa(p.Value)
	attrs["min"] = strconv.Itoa(p.Min)
	attrs["max"] = strconv.Itoa(p.maximum())
	attrs["step"] = strconv.Itoa(max(p.Step, 1))
	attrs["x-bind"] = "input"
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

// SliderField renders a native range input that shows its value.
func SliderField(props SliderFieldProps) templ.Component {
	errs := []error{
		props.field().validate(props.Attrs, "id", "name", "type", "value", "min", "max", "step",
			"disabled", "aria-invalid", "aria-describedby", "x-bind"),
		checkValidation(props.ValidateURL, props.Attrs),
	}
	// The browser would silently clamp the value.
	if props.Step < 0 || props.Value < props.Min || props.Value > props.maximum() {
		errs = append(errs, fmt.Errorf("Value %d must be between Min and Max", props.Value))
	}
	return validated("SliderField", errors.Join(errs...), sliderField(props))
}

// TagsFieldProps configures a TagsField. ID, Name and Label are required.
type TagsFieldProps struct {
	ID, Name, Label string
	// Values are the tags, each sent as a Name parameter.
	Values []string
	// Max limits the number of tags. Zero means no limit.
	Max         int
	Help, Error string
	Disabled    bool
	// ValidateURL is posted by HTMX when the tags change. It answers with the
	// whole field.
	ValidateURL string
	// RemoveLabel starts the name of each remove button. It defaults to
	// "Remove".
	RemoveLabel string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the text input.
	Attrs templ.Attributes
	// Size is that of the control.
	Size Size
}

func (p TagsFieldProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p TagsFieldProps) wrapperAttributes() templ.Attributes {
	attrs := p.field().wrapper(p.Class)
	attrs["x-data"] = "goshTags"
	attrs["data-name"] = p.Name
	attrs["data-remove-label"] = orDefault(p.RemoveLabel, "Remove")
	if p.Max > 0 {
		attrs["data-max"] = strconv.Itoa(p.Max)
	}
	if p.ValidateURL != "" {
		attrs["hx-post"] = p.ValidateURL
		attrs["hx-trigger"] = "gosh:change"
		attrs["hx-include"] = "this"
		attrs["hx-target"] = "this"
		attrs["hx-swap"] = "outerHTML"
	}
	return attrs
}

func (p TagsFieldProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-input "+controlSizes[p.Size], p.Attrs, false, p.Disabled)
	// Only the tags are sent.
	delete(attrs, "name")
	attrs["type"] = "text"
	attrs["x-bind"] = "input"
	return attrs
}

// TagsField renders a list of short values, added with Enter or a comma and
// removed with their buttons or Backspace.
func TagsField(props TagsFieldProps) templ.Component {
	if err := checkKnown("size", props.Size, controlSizes); err != nil {
		return validated("TagsField", err, nil)
	}
	errs := []error{props.field().validate(props.Attrs,
		"id", "name", "type", "value", "disabled", "aria-invalid", "aria-describedby", "x-bind")}
	if props.Max < 0 || props.Max > 0 && len(props.Values) > props.Max {
		errs = append(errs, fmt.Errorf("Max %d cannot hold %d values", props.Max, len(props.Values)))
	}
	if slices.ContainsFunc(props.Values, func(v string) bool { return strings.TrimSpace(v) == "" }) {
		errs = append(errs, errors.New("Values cannot be blank"))
	}
	return validated("TagsField", errors.Join(errs...), tagsField(props))
}

// CopyButtonProps configures a CopyButton. Text is required.
type CopyButtonProps struct {
	// Text is put on the clipboard.
	Text string
	// Label, Copied and Failed are the texts of the button before and after. They
	// default to "Copy", "Copied" and "Copy failed".
	Label, Copied, Failed string
	// Button configures the button.
	Button ButtonProps
}

// CopyButton renders a button that copies Text. The browser allows it only on
// HTTPS or localhost.
func CopyButton(props CopyButtonProps) templ.Component {
	errs := []error{props.Button.validate(), checkReserved(props.Button.Attrs, "x-bind")}
	if props.Button.IconLabel != "" {
		errs = append(errs, errors.New("Button shows Label, so it cannot have an IconLabel"))
	}
	if props.Text == "" {
		errs = append(errs, errors.New("Text is required"))
	}
	return validated("CopyButton", errors.Join(errs...), copyButton(props.withBehavior()))
}

// withBehavior adds to the button what theme.Script needs.
func (p CopyButtonProps) withBehavior() CopyButtonProps {
	attrs := templ.Attributes{"x-bind": "button", "hidden": true}
	maps.Copy(attrs, p.Button.Attrs)
	p.Button.Attrs = attrs
	return p
}

// ConfirmDialogProps configures a ConfirmDialog. ID, Title, Message and Action
// are required.
type ConfirmDialogProps struct {
	ID, Title, Message string
	// Action holds the hx-* attributes of the confirm button.
	Action templ.Attributes
	// ConfirmLabel and CancelLabel default to "Confirm" and "Cancel".
	ConfirmLabel, CancelLabel string
}

func (p ConfirmDialogProps) confirm() ButtonProps {
	attrs := templ.Attributes{"command": "close", "commandfor": p.ID}
	for name, value := range p.Action {
		attrs[name] = value
	}
	return ButtonProps{Variant: Danger, Attrs: attrs}
}

// ConfirmDialog asks before an HTMX request that is hard to undo. Open it with
// a DialogTrigger. The focus starts on the cancel button.
func ConfirmDialog(props ConfirmDialogProps) templ.Component {
	errs := []error{checkID(props.ID), checkClass(props.Action), checkReserved(props.Action, "command", "commandfor", "type")}
	if strings.TrimSpace(props.Title) == "" || strings.TrimSpace(props.Message) == "" {
		errs = append(errs, errors.New("Title and Message are required"))
	}
	if !hasRequest(props.Action) {
		errs = append(errs, errors.New("Action needs an hx-get, hx-post, hx-put, hx-patch or hx-delete"))
	}
	return validated("ConfirmDialog", errors.Join(errs...), confirmDialog(props))
}

// SkeletonProps configures a Skeleton.
type SkeletonProps struct {
	// Source is a URL that HTMX loads in place of the skeleton when it comes
	// into view.
	Source string
	// Lines is the number of bars. It defaults to 3.
	Lines int
	// Label is read by screen readers. It defaults to "Loading".
	Label string
	// Class adds classes.
	Class string
	Attrs templ.Attributes
}

// Skeleton holds the place of content that is loading.
func Skeleton(props SkeletonProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "role")}
	if props.Lines < 0 {
		errs = append(errs, errors.New("Lines cannot be negative"))
	}
	attrs := styled(props.Attrs, props.Class, "flex flex-col gap-stack-sm")
	attrs["role"] = "status"
	if props.Source != "" {
		errs = append(errs, checkReserved(props.Attrs, replacingAttributes...))
		addReplacement(attrs, props.Source, "intersect once")
	}
	lines := props.Lines
	if lines == 0 {
		lines = 3
	}
	return validated("Skeleton", errors.Join(errs...), skeleton(orDefault(props.Label, "Loading"), max(lines, 0), attrs))
}

// StepsProps configures Steps. Items is required.
type StepsProps struct {
	Items []string
	// Current is the index of the step in progress. len(Items) means all done.
	Current int
	// Label names the list. It defaults to "Progress".
	Label string
	// DoneLabel is read after a finished step. It defaults to "completed".
	DoneLabel string
	// Class adds classes.
	Class string
	Attrs templ.Attributes
}

// Steps shows where the user is in a sequence.
func Steps(props StepsProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "aria-label")}
	if len(props.Items) == 0 || props.Current < 0 || props.Current > len(props.Items) {
		errs = append(errs, fmt.Errorf("Current %d must be between 0 and the number of Items", props.Current))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-steps")
	attrs["aria-label"] = orDefault(props.Label, "Progress")
	return validated("Steps", errors.Join(errs...), steps(props, attrs))
}

// StatProps configures a Stat. Label and Value are required.
type StatProps struct {
	Label, Value, Help string
	// Source is a URL that answers with the current Stat, asked every five
	// seconds.
	Source string
	// Class adds classes.
	Class string
	Attrs templ.Attributes
}

// Stat shows one figure with its name.
func Stat(props StatProps) templ.Component {
	errs := []error{checkClass(props.Attrs)}
	if props.Label == "" || props.Value == "" {
		errs = append(errs, errors.New("Label and Value are required"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-stat")
	if props.Source != "" {
		errs = append(errs, checkReserved(props.Attrs, replacingAttributes...))
		addReplacement(attrs, props.Source, "every 5s")
	}
	return validated("Stat", errors.Join(errs...), stat(props, attrs))
}

// EmptyStateProps configures an EmptyState. Title is required.
type EmptyStateProps struct {
	Title, Description string
	// Class adds classes.
	Class string
	Attrs templ.Attributes
}

// EmptyState explains that there is nothing to show. Its children are the
// actions that help.
func EmptyState(props EmptyStateProps) templ.Component {
	errs := []error{checkClass(props.Attrs)}
	if props.Title == "" {
		errs = append(errs, errors.New("Title is required"))
	}
	return validated("EmptyState", errors.Join(errs...),
		emptyState(props, styled(props.Attrs, props.Class, "gosh-empty")))
}
