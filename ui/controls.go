package ui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// RangeSliderFieldProps configures a RangeSliderField. ID, Name and Label are
// required.
type RangeSliderFieldProps struct {
	// ID identifies the field; its inputs get ID + "-low" and ID + "-high".
	ID string
	// Name sends the ends of the range as Name + "-low" and Name + "-high".
	Name, Label string
	// Low and High are the chosen ends, between Min and Max. Both zero choose
	// the whole range.
	Low, High int
	Min       int
	// Max defaults to 100.
	Max int
	// Step defaults to 1.
	Step int
	// LowLabel and HighLabel name the two thumbs. They default to "Minimum" and
	// "Maximum".
	LowLabel, HighLabel string
	Help, Error         string
	Disabled            bool
	// ValidateURL is posted by HTMX when an end changes. It answers with the
	// whole field.
	ValidateURL string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to both inputs.
	Attrs templ.Attributes
}

func (p RangeSliderFieldProps) field() formField {
	return formField{p.ID, p.Name, p.Label, p.Help, p.Error}
}

func (p RangeSliderFieldProps) maximum() int {
	if p.Max == 0 {
		return 100
	}
	return p.Max
}

func (p RangeSliderFieldProps) ends() (low, high int) {
	if p.Low == 0 && p.High == 0 {
		return p.Min, p.maximum()
	}
	return p.Low, p.High
}

// fill places the part of the track between the ends, from 0 to 100.
func (p RangeSliderFieldProps) fill() (x, width string) {
	low, high := p.ends()
	span := float64(p.maximum()) - float64(p.Min)
	if span <= 0 {
		return "0", "0"
	}
	return coordinate((float64(low) - float64(p.Min)) / span * 100), coordinate((float64(high) - float64(low)) / span * 100)
}

// inputAttributes are those of the thumb of one end, "low" or "high".
func (p RangeSliderFieldProps) inputAttributes(end, label string, value int) templ.Attributes {
	attrs := p.field().control("gosh-range-input", p.Attrs, false, p.Disabled)
	attrs["id"] = p.ID + "-" + end
	attrs["name"] = p.Name + "-" + end
	attrs["type"] = "range"
	attrs["value"] = strconv.Itoa(value)
	attrs["min"] = strconv.Itoa(p.Min)
	attrs["max"] = strconv.Itoa(p.maximum())
	attrs["step"] = strconv.Itoa(max(p.Step, 1))
	attrs["aria-label"] = label
	attrs["x-ref"] = end
	attrs["x-bind"] = end + "Input"
	// A thumb in the upper half stays above, so that both can be dragged apart.
	if end == "low" && float64(value) > (float64(p.Min)+float64(p.maximum()))/2 {
		attrs["data-gosh-top"] = true
	}
	if p.ValidateURL != "" {
		addValidation(attrs, p.ValidateURL, p.ID)
		attrs["hx-include"] = "#" + p.ID + "-field"
	}
	return attrs
}

// RangeSliderField renders two native range inputs on one track, to choose the
// ends of a range. Alpine keeps the ends from crossing; the server must check
// them all the same, with ParseRange.
func RangeSliderField(props RangeSliderFieldProps) templ.Component {
	errs := []error{
		props.field().validate(props.Attrs, "id", "name", "type", "value", "min", "max", "step",
			"disabled", "aria-label", "aria-invalid", "aria-describedby", "x-ref", "x-bind"),
		checkValidation(props.ValidateURL, props.Attrs),
	}
	if props.ValidateURL != "" {
		errs = append(errs, checkReserved(props.Attrs, "hx-include"))
	}
	low, high := props.ends()
	if props.Step < 0 || props.Min >= props.maximum() || low < props.Min || high > props.maximum() || low > high {
		errs = append(errs, errors.New("Low and High must be in order, between Min and Max"))
	}
	return validated("RangeSliderField", errors.Join(errs...), rangeSliderField(props))
}

// ParseRange reads the two values that a RangeSliderField sends, and checks that
// they are in order and between minimum and maximum. Call it on the server: the
// browser does not enforce either.
func ParseRange(low, high string, minimum, maximum int) (int, int, error) {
	first, errLow := strconv.Atoi(low)
	last, errHigh := strconv.Atoi(high)
	if errLow != nil || errHigh != nil || first < minimum || last > maximum || first > last {
		return 0, 0, errors.New("ui: not a range")
	}
	return first, last, nil
}

// AngleSliderFieldProps configures an AngleSliderField. ID, Name and Label are
// required.
type AngleSliderFieldProps struct {
	ID, Name, Label string
	// Value is in degrees, from 0 to 359, clockwise from the top.
	Value int
	// Step defaults to 1.
	Step        int
	Help, Error string
	Disabled    bool
	// ValidateURL is posted by HTMX when the angle changes. It answers with the
	// whole field.
	ValidateURL string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input.
	Attrs templ.Attributes
}

func (p AngleSliderFieldProps) field() formField {
	return formField{p.ID, p.Name, p.Label, p.Help, p.Error}
}

func (p AngleSliderFieldProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-slider", p.Attrs, false, p.Disabled)
	attrs["type"] = "range"
	attrs["value"] = strconv.Itoa(p.Value)
	attrs["min"] = "0"
	attrs["max"] = "359"
	attrs["step"] = strconv.Itoa(max(p.Step, 1))
	attrs["x-ref"] = "input"
	attrs["x-bind"] = "input"
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

// AngleSliderField renders a native range input with a dial that shows the angle
// and can be dragged.
func AngleSliderField(props AngleSliderFieldProps) templ.Component {
	errs := []error{
		props.field().validate(props.Attrs, "id", "name", "type", "value", "min", "max", "step",
			"disabled", "aria-invalid", "aria-describedby", "x-ref", "x-bind"),
		checkValidation(props.ValidateURL, props.Attrs),
	}
	if props.Step < 0 || props.Step > 359 || props.Value < 0 || props.Value > 359 {
		errs = append(errs, fmt.Errorf("Value %d must be between 0 and 359", props.Value))
	}
	return validated("AngleSliderField", errors.Join(errs...), angleSliderField(props))
}

// MultiComboboxProps configures a MultiCombobox. ID, Name and Label are
// required.
type MultiComboboxProps struct {
	ID, Name, Label string
	// Options are the choices. With Source they may start empty.
	Options []Option
	// Values are the chosen options, each sent as a Name parameter.
	Values []string
	// Max limits the number of choices. Zero means no limit.
	Max int
	// Source is a URL that HTMX asks for options as the user types, with the
	// text in the Name + "-query" parameter. It answers with ComboboxOptions.
	Source             string
	Help, Error        string
	Required, Disabled bool
	// ValidateURL is posted by HTMX when the choices change. It answers with the
	// whole field.
	ValidateURL string
	// EmptyLabel is announced when no option matches. It defaults to "No
	// results".
	EmptyLabel string
	// ChoiceError keeps a form from sending text that chose no option. It
	// defaults to "Choose an option from the list.".
	ChoiceError string
	// RequiredError is that of a Required field with no choice. It defaults to
	// "Choose at least one option.".
	RequiredError string
	// RemoveLabel starts the name of each remove button. It defaults to
	// "Remove".
	RemoveLabel string
	// MaxLabel is announced when a choice is refused because Max is reached. It
	// defaults to "No more choices allowed.".
	MaxLabel string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the text input.
	Attrs templ.Attributes
	// Size is that of the control.
	Size Size
}

func (p MultiComboboxProps) field() formField {
	return formField{p.ID, p.Name, p.Label, p.Help, p.Error}
}

func (p MultiComboboxProps) listID() string { return p.ID + "-list" }

// chosen are the options of Values, in their order.
func (p MultiComboboxProps) chosen() []Option {
	var out []Option
	for _, value := range p.Values {
		if i := slices.IndexFunc(p.Options, func(o Option) bool { return o.Value == value }); i >= 0 {
			out = append(out, p.Options[i])
		}
	}
	return out
}

func (p MultiComboboxProps) wrapperAttributes() templ.Attributes {
	attrs := p.field().wrapper(p.Class)
	attrs["x-data"] = "goshMultiCombobox"
	attrs["x-bind"] = "root"
	attrs["data-name"] = p.Name
	attrs["data-remove-label"] = orDefault(p.RemoveLabel, "Remove")
	if p.Source != "" {
		attrs["data-gosh-remote"] = true
	}
	if p.Max > 0 {
		attrs["data-max"] = strconv.Itoa(p.Max)
	}
	if p.ValidateURL != "" {
		attrs["hx-post"] = p.ValidateURL
		attrs["hx-trigger"] = "gosh:change"
		attrs["hx-include"] = "this"
		attrs["hx-target"] = "this"
		attrs["hx-swap"] = "outerHTML"
		attrs["hx-disinherit"] = "*"
	}
	return attrs
}

func (p MultiComboboxProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-input "+controlSizes[p.Size], p.Attrs, false, p.Disabled)
	attrs["name"] = p.Name + "-query"
	attrs["type"] = "text"
	attrs["role"] = "combobox"
	attrs["autocomplete"] = "off"
	attrs["aria-autocomplete"] = "list"
	attrs["aria-expanded"] = "false"
	attrs["aria-controls"] = p.listID()
	attrs["x-ref"] = "input"
	attrs["x-bind"] = "input"
	attrs["data-choice-error"] = orDefault(p.ChoiceError, "Choose an option from the list.")
	if p.Required {
		attrs["aria-required"] = "true"
		attrs["data-required-error"] = orDefault(p.RequiredError, "Choose at least one option.")
	}
	if p.Source != "" {
		attrs["hx-get"] = p.Source
		attrs["hx-trigger"] = "input changed delay:200ms"
		attrs["hx-target"] = "#" + p.listID()
		attrs["hx-swap"] = "innerHTML"
	}
	return attrs
}

// MultiCombobox is a Combobox that keeps several choices, shown as tags that can
// be removed. It needs theme.Script; without it, use Listbox.
func MultiCombobox(props MultiComboboxProps) templ.Component {
	if err := checkKnown("size", props.Size, controlSizes); err != nil {
		return validated("MultiCombobox", err, nil)
	}
	errs := []error{props.field().validate(props.Attrs,
		"id", "name", "type", "role", "value", "required", "disabled", "autocomplete", "aria-required",
		"aria-invalid", "aria-describedby", "aria-autocomplete", "aria-expanded", "aria-controls",
		"x-ref", "x-bind", "data-choice-error", "data-required-error")}
	errs = append(errs, checkValidation(props.ValidateURL, props.Attrs), checkPlain(props.Options))
	if props.Source != "" {
		errs = append(errs, checkReserved(props.Attrs, "hx-get", "hx-trigger", "hx-target", "hx-swap"))
	}
	if props.Source == "" && len(props.Options) == 0 {
		errs = append(errs, errors.New("Options is required"))
	}
	seen := map[string]bool{}
	for _, value := range props.Values {
		if strings.TrimSpace(value) == "" || seen[value] {
			errs = append(errs, errors.New("Values cannot be blank or repeated"))
			break
		}
		seen[value] = true
	}
	if len(props.chosen()) != len(props.Values) {
		errs = append(errs, errors.New("every one of the Values must be one of the Options"))
	}
	if props.Max < 0 || props.Max > 0 && len(props.Values) > props.Max {
		errs = append(errs, fmt.Errorf("Max %d cannot hold %d values", props.Max, len(props.Values)))
	}
	return validated("MultiCombobox", errors.Join(errs...), multiCombobox(props))
}
