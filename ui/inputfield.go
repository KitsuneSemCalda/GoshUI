package ui

import (
	"errors"
	"slices"
	"strings"

	"github.com/a-h/templ"
)

// InputType is the HTML type of an InputField. The zero value is InputText.
type InputType int

// Input types.
const (
	InputText InputType = iota
	InputEmail
	InputPassword
	InputNumber
	InputSearch
	InputTel
	InputURL
	InputDate
)

var inputTypes = map[InputType]string{
	InputText:     "text",
	InputEmail:    "email",
	InputPassword: "password",
	InputNumber:   "number",
	InputSearch:   "search",
	InputTel:      "tel",
	InputURL:      "url",
	InputDate:     "date",
}

// reservedInputAttributes are set from InputFieldProps fields.
var reservedInputAttributes = []string{
	"id", "name", "type", "value", "required", "disabled", "aria-invalid", "aria-describedby",
}

// InputFieldProps configures an InputField. ID, Name and Label are required.
type InputFieldProps struct {
	// ID identifies the input. The wrapper gets ID + "-field", the target to
	// swap when the server returns the field again.
	ID    string
	Name  string
	Label string
	Type  InputType
	// Value fills the input. It must be empty for InputPassword, so that a
	// password is never written into the page.
	Value string
	// Help is a hint shown below the input.
	Help string
	// Error marks the input as invalid and shows the message.
	Error    string
	Required bool
	Disabled bool
	// ValidateURL is posted by HTMX when the value changes. It answers with the
	// whole field. It cannot be used with InputPassword.
	ValidateURL string
	// Reveal adds a button that shows a password, for InputPassword.
	Reveal bool
	// RevealLabel is the text of that button. It defaults to "Show password".
	RevealLabel string
	// Strength shows how hard a new password seems to guess, for
	// InputPassword. It is a hint worked out in the browser, which sends the
	// password nowhere: the server still decides what it accepts.
	Strength bool
	// StrengthLabel names the meter. It defaults to "Password strength".
	StrengthLabel string
	// StrengthLevels name its four levels, from the weakest. They default to
	// "Weak", "Fair", "Good" and "Strong".
	StrengthLevels []string
	// Prefix and Suffix are short texts joined to the input, such as "https://"
	// or "kg". They are read as part of its description.
	Prefix, Suffix string
	// Action is joined to the end of the input, such as a Button.
	Action templ.Component
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input, such as autocomplete, hx-* and x-*.
	Attrs templ.Attributes
	// Size is that of the control.
	Size Size
}

func (p InputFieldProps) field() formField {
	return formField{p.ID, p.Name, p.Label, p.Help, p.Error}
}

func (p InputFieldProps) validate() error {
	errs := []error{
		checkKnown("type", p.Type, inputTypes),
		p.field().validate(p.Attrs, reservedInputAttributes...),
		checkValidation(p.ValidateURL, p.Attrs),
	}
	if p.Type == InputPassword && p.ValidateURL != "" {
		errs = append(errs, errPasswordValidation)
	}
	if p.Reveal {
		if p.Type != InputPassword {
			errs = append(errs, errors.New("Reveal is only for InputPassword"))
		}
		errs = append(errs, checkReserved(p.Attrs, "x-bind"))
	}
	if p.Strength {
		if p.Type != InputPassword {
			errs = append(errs, errors.New("Strength is only for InputPassword"))
		}
		if p.StrengthLevels != nil && (len(p.StrengthLevels) != 4 || slices.Contains(p.StrengthLevels, "")) {
			errs = append(errs, errors.New("StrengthLevels needs four names"))
		}
	}
	if p.Type == InputPassword && p.Value != "" {
		errs = append(errs, errors.New("Value must be empty for a password"))
	}
	return errors.Join(errs...)
}

func (p InputFieldProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-input"+" "+controlSizes[p.Size], p.Attrs, p.Required, p.Disabled)
	attrs["type"] = inputTypes[p.Type]
	if p.Value != "" {
		attrs["value"] = p.Value
	}
	if p.Reveal {
		attrs["x-bind"] = "input"
	}
	addValidation(attrs, p.ValidateURL, p.ID)
	if ids := p.addonIDs(); ids != "" {
		attrs["aria-describedby"] = strings.TrimSpace(ids + " " + p.field().describedBy())
	}
	return attrs
}

func (p InputFieldProps) grouped() bool { return p.Prefix != "" || p.Suffix != "" || p.Action != nil }

// addonIDs lists the ids of the texts joined to the input.
func (p InputFieldProps) addonIDs() string {
	var ids []string
	if p.Prefix != "" {
		ids = append(ids, p.ID+"-prefix")
	}
	if p.Suffix != "" {
		ids = append(ids, p.ID+"-suffix")
	}
	return strings.Join(ids, " ")
}

// InputField renders a labeled input with an optional hint and error message.
func InputField(props InputFieldProps) templ.Component {
	if err := checkKnown("size", props.Size, controlSizes); err != nil {
		return validated("InputField", err, nil)
	}
	return validated("InputField", props.validate(), inputField(props))
}

func (p InputFieldProps) levels() []string {
	if p.StrengthLevels == nil {
		return []string{"Weak", "Fair", "Good", "Strong"}
	}
	return p.StrengthLevels
}
