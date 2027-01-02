package ui

import (
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// Form controls beyond the native ones in looks or flow: segments, stars, codes
// and editing in place.

// SegmentedControl renders a choice of one, as RadioGroup does, drawn as a bar
// of segments. Use it for a few short options.
func SegmentedControl(props RadioGroupProps) templ.Component {
	err := errors.Join(
		props.field().validate(props.Attrs, "id", "disabled", "aria-describedby"),
		checkOptions(props.Options, props.Value),
		checkPlain(props.Options),
		checkValidation(props.ValidateURL, props.Attrs),
	)
	if props.ValidateURL != "" {
		err = errors.Join(err, checkReserved(props.Attrs, "hx-include"))
	}
	return validated("SegmentedControl", err, segmentedControl(props))
}

// segmentAttributes are those of a radio button hidden behind its segment.
func (p RadioGroupProps) segmentAttributes(i int, option Option) templ.Attributes {
	attrs := p.radioAttributes(i, option)
	attrs["class"] = "gosh-overlaid"
	return attrs
}

const (
	defaultStars = 5
	maxStars     = 10
)

func stars(max int) int {
	if max == 0 {
		return defaultStars
	}
	return max
}

func checkStars(value, max int) error {
	if max = stars(max); max < 1 || max > maxStars {
		return fmt.Errorf("Max must be between 1 and %d, got %d", maxStars, max)
	}
	if value < 0 || value > max {
		return fmt.Errorf("Value must be between 0 and Max, got %d", value)
	}
	return nil
}

func starLabel(label func(value, max int) string, value, max int) string {
	if label != nil {
		return label(value, max)
	}
	return fmt.Sprintf("%d of %d", value, max)
}

// RatingProps configures a Rating. ID, Name and Label are required.
type RatingProps struct {
	ID, Name, Label string
	// Value is the number of stars chosen. Zero means none.
	Value int
	// Max is the number of stars, up to 10. It defaults to 5.
	Max int
	// ValueLabel names each star. It defaults to "3 of 5".
	ValueLabel         func(value, max int) string
	Help, Error        string
	Required, Disabled bool
	// ValidateURL is posted by HTMX when the choice changes. It answers with
	// the whole field.
	ValidateURL string
	// Class adds classes to the fieldset.
	Class string
	// Attrs adds attributes to the fieldset, such as hx-*.
	Attrs templ.Attributes
}

// group is the RadioGroup a Rating is made of.
func (p RatingProps) group() RadioGroupProps {
	return RadioGroupProps{
		ID: p.ID, Name: p.Name, Label: p.Label, Help: p.Help, Error: p.Error,
		Required: p.Required, Disabled: p.Disabled, ValidateURL: p.ValidateURL,
		Class: p.Class, Attrs: p.Attrs,
	}
}

func (p RatingProps) starAttributes(value int) templ.Attributes {
	selected := ""
	if p.Value > 0 {
		selected = strconv.Itoa(p.Value)
	}
	group := p.group()
	group.Value = selected
	return group.segmentAttributes(value-1, Option{Value: strconv.Itoa(value)})
}

// Rating renders a choice of a number of stars, made of native radio buttons.
// To only show a rating, use RatingDisplay.
func Rating(props RatingProps) templ.Component {
	group := props.group()
	err := errors.Join(
		group.field().validate(props.Attrs, "id", "disabled", "aria-describedby"),
		checkStars(props.Value, props.Max),
		checkValidation(props.ValidateURL, props.Attrs),
	)
	if props.ValidateURL != "" {
		err = errors.Join(err, checkReserved(props.Attrs, "hx-include"))
	}
	return validated("Rating", err, rating(props))
}

// RatingDisplayProps configures a RatingDisplay. Label is required.
type RatingDisplayProps struct {
	// Label says what is rated.
	Label string
	// Value is the number of filled stars.
	Value, Max int
	// ValueLabel words the rating for screen readers. It defaults to "3 of 5".
	ValueLabel func(value, max int) string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// RatingDisplay shows a rating that cannot be changed.
func RatingDisplay(props RatingDisplayProps) templ.Component {
	errs := []error{
		checkStars(props.Value, props.Max), checkClass(props.Attrs),
		checkReserved(props.Attrs, "role", "aria-label"),
	}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required"))
	}
	if err := errors.Join(errs...); err != nil {
		return validated("RatingDisplay", err, nil)
	}
	attrs := styled(props.Attrs, props.Class, "gosh-rating")
	attrs["role"] = "img"
	attrs["aria-label"] = props.Label + ": " + starLabel(props.ValueLabel, props.Value, stars(props.Max))
	return ratingDisplay(props.Value, stars(props.Max), attrs)
}

const (
	defaultPinLength = 6
	maxPinLength     = 12
)

// PinInputProps configures a PinInput. ID, Name and Label are required. It has
// no value: a code is never written back into the page.
type PinInputProps struct {
	ID, Name, Label string
	// Length is the number of characters, from 3 to 12. It defaults to 6.
	Length int
	// Alphanumeric accepts letters besides digits.
	Alphanumeric bool
	// Mask hides what is typed.
	Mask               bool
	Help, Error        string
	Required, Disabled bool
	// AutoSubmit sends the form once the code is complete. It needs
	// theme.Script.
	AutoSubmit bool
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input.
	Attrs templ.Attributes
	// Size is that of the control.
	Size Size
}

func (p PinInputProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p PinInputProps) length() int {
	if p.Length == 0 {
		return defaultPinLength
	}
	return p.Length
}

func (p PinInputProps) inputAttributes() templ.Attributes {
	attrs := templ.Attributes{}
	maps.Copy(attrs, p.Attrs)
	if !hasAttribute(attrs, "autocomplete") {
		attrs["autocomplete"] = "one-time-code"
	}
	attrs = p.field().control("gosh-input gosh-pin "+pinSizes[p.Size], attrs, p.Required, p.Disabled)

	kind, mode, allowed := "text", "numeric", "[0-9]"
	if p.Mask {
		kind = "password"
	}
	if p.Alphanumeric {
		mode, allowed = "text", "[A-Za-z0-9]"
	}
	length := strconv.Itoa(p.length())
	attrs["type"] = kind
	attrs["inputmode"] = mode
	attrs["pattern"] = allowed + "{" + length + "}"
	attrs["minlength"] = length
	attrs["maxlength"] = length
	attrs["autocapitalize"] = "off"
	attrs["spellcheck"] = "false"
	if p.AutoSubmit {
		attrs["x-bind"] = "input"
	}
	return attrs
}

// PinInput renders an input for a short code, such as a one-time password. It is
// a single native input, so that pasting and filling by the browser work. The
// server must check the code and limit the attempts.
func PinInput(props PinInputProps) templ.Component {
	if err := checkKnown("size", props.Size, pinSizes); err != nil {
		return validated("PinInput", err, nil)
	}
	err := props.field().validate(props.Attrs, "id", "name", "type", "value", "inputmode",
		"pattern", "minlength", "maxlength", "required", "disabled", "aria-describedby", "aria-invalid",
		"x-data", "x-bind", "autocapitalize", "spellcheck")
	if length := props.length(); length < 3 || length > maxPinLength {
		err = errors.Join(err, fmt.Errorf("Length must be between 3 and %d, got %d", maxPinLength, length))
	}
	return validated("PinInput", err, pinInput(props))
}

// EditableProps configures an Editable. ID, Label and EditURL are required.
type EditableProps struct {
	ID, Label, Value string
	// EditURL is a URL that answers with the EditableForm of the same ID.
	EditURL string
	// Empty is shown when Value is empty. It defaults to "Not set".
	Empty string
	// EditLabel is the text of the button. It defaults to "Edit".
	EditLabel string
	// Focus puts the focus on the button. Set it when answering a save or a
	// cancel, so that the focus is not lost.
	Focus bool
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

func (p EditableProps) buttonAttributes() templ.Attributes {
	label := orDefault(p.EditLabel, "Edit")
	attrs := templ.Attributes{
		"type": "button", "id": p.ID + "-edit", "class": buttonClass(Ghost, ButtonSm, ""),
		"aria-label": label + " " + p.Label,
		"hx-get":     p.EditURL, "hx-target": "#" + p.ID, "hx-swap": "outerHTML", "hx-push-url": "false",
	}
	if p.Focus {
		attrs["autofocus"] = true
	}
	return attrs
}

// Editable shows a value with a button that asks the server for the form that
// changes it. It needs HTMX.
func Editable(props EditableProps) templ.Component {
	errs := []error{checkID(props.ID), checkClass(props.Attrs), checkReserved(props.Attrs, "id")}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required"))
	}
	if props.EditURL == "" {
		errs = append(errs, errors.New("EditURL is required"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-editable")
	attrs["id"] = props.ID
	return validated("Editable", errors.Join(errs...), editable(props, attrs))
}

// EditableFormProps configures an EditableForm. ID, Name, Label, SaveURL and
// CancelURL are required.
type EditableFormProps struct {
	ID, Name, Label, Value string
	// SaveURL receives the form by POST. It answers with the Editable, or with
	// this form and an Error, with status 200.
	SaveURL string
	// CancelURL answers with the Editable.
	CancelURL string
	// Type is the type of the input. It cannot be InputPassword.
	Type        InputType
	Help, Error string
	Required    bool
	// SaveLabel and CancelLabel default to "Save" and "Cancel".
	SaveLabel, CancelLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds attributes to the input.
	Attrs templ.Attributes
}

func (p EditableFormProps) input() InputFieldProps {
	attrs := templ.Attributes{}
	maps.Copy(attrs, p.Attrs)
	if !hasAttribute(attrs, "autofocus") {
		attrs["autofocus"] = true
	}
	return InputFieldProps{
		ID: p.ID + "-input", Name: p.Name, Label: p.Label, Value: p.Value, Type: p.Type,
		Help: p.Help, Error: p.Error, Required: p.Required, Attrs: attrs,
	}
}

func (p EditableFormProps) formAttributes() templ.Attributes {
	return templ.Attributes{
		"id": p.ID, "class": class.Merge("gosh-editable", p.Class),
		// Without HTMX, the value must not end up in the address.
		"method":  "post",
		"hx-post": p.SaveURL, "hx-target": "this", "hx-swap": "outerHTML", "hx-push-url": "false",
		"x-data": "goshEditable", "x-bind": "form",
	}
}

// EditableForm renders the form that an Editable asks for. Enter saves it, and
// Cancel, or Escape with theme.Script, puts the value back.
func EditableForm(props EditableFormProps) templ.Component {
	input := props.input()
	errs := []error{checkID(props.ID), input.validate()}
	if props.SaveURL == "" || props.CancelURL == "" {
		errs = append(errs, errors.New("SaveURL and CancelURL are required"))
	}
	if props.Type == InputPassword {
		errs = append(errs, errors.New("a password cannot be edited in place"))
	}
	return validated("EditableForm", errors.Join(errs...), editableForm(props, input))
}
