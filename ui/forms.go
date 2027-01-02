package ui

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/a-h/templ"
)

// TextareaFieldProps configures a TextareaField. ID, Name and Label are required.
type TextareaFieldProps struct {
	// ID identifies the control. The wrapper gets ID + "-field".
	ID, Name, Label string
	Value           string
	// Help is a hint shown below the control.
	Help string
	// Error marks the control as invalid and shows the message.
	Error              string
	Required, Disabled bool
	// ValidateURL is posted by HTMX when the value changes. It answers with the
	// whole field.
	ValidateURL string
	// MaxLength limits the text and shows a counter. Zero means no limit.
	MaxLength int
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the textarea, such as rows, hx-* and x-*.
	Attrs templ.Attributes
	// Size is that of the control.
	Size Size
}

func (p TextareaFieldProps) field() formField {
	return formField{p.ID, p.Name, p.Label, p.Help, p.Error}
}

// content keeps a leading line break, which the HTML parser would drop.
func (p TextareaFieldProps) content() string {
	if strings.HasPrefix(p.Value, "\n") || strings.HasPrefix(p.Value, "\r") {
		return "\n" + p.Value
	}
	return p.Value
}

func (p TextareaFieldProps) countID() string { return p.ID + "-count" }

// count is the length of Value as maxlength counts it.
func (p TextareaFieldProps) count() int { return len(utf16.Encode([]rune(p.Value))) }

func (p TextareaFieldProps) textareaAttributes() templ.Attributes {
	attrs := p.field().control("gosh-input gosh-textarea"+" "+controlSizes[p.Size], p.Attrs, p.Required, p.Disabled)
	if p.MaxLength > 0 {
		attrs["maxlength"] = strconv.Itoa(p.MaxLength)
		attrs["x-bind"] = "input"
		described, _ := attrs["aria-describedby"].(string)
		attrs["aria-describedby"] = strings.TrimSpace(described + " " + p.countID())
	}
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

// TextareaField renders a labeled multiline input.
func TextareaField(props TextareaFieldProps) templ.Component {
	if err := checkKnown("size", props.Size, controlSizes); err != nil {
		return validated("TextareaField", err, nil)
	}
	errs := []error{
		props.field().validate(props.Attrs, "id", "name", "required", "disabled", "aria-invalid", "aria-describedby"),
		checkValidation(props.ValidateURL, props.Attrs),
	}
	if props.MaxLength < 0 {
		errs = append(errs, errors.New("MaxLength cannot be negative"))
	}
	if props.MaxLength > 0 {
		errs = append(errs, checkReserved(props.Attrs, "maxlength", "x-bind"))
	}
	return validated("TextareaField", errors.Join(errs...), textareaField(props))
}

// Option is a choice of a field with several of them.
type Option struct {
	Value, Label string
	Disabled     bool
	// Description explains the option below its label. Only RadioGroup,
	// RadioCards, CheckboxGroup and CheckboxCards show it; the others reject it.
	Description string
}

// checkPlain reports options with a Description where it cannot be shown.
func checkPlain(options []Option) error {
	if slices.ContainsFunc(options, func(o Option) bool { return o.Description != "" }) {
		return errors.New("Description of an Option cannot be shown here")
	}
	return nil
}

func checkOptions(options []Option, value string) error {
	if len(options) == 0 {
		return errors.New("Options is required")
	}
	if value != "" && !slices.ContainsFunc(options, func(o Option) bool { return o.Value == value }) {
		return errors.New("Value is not one of the Options")
	}
	return nil
}

// SelectFieldProps configures a SelectField. ID, Name, Label and Options are
// required.
type SelectFieldProps struct {
	ID, Name, Label string
	Options         []Option
	// Value selects an option. It must be empty or the value of an option.
	Value string
	// Placeholder adds a first option with an empty value.
	Placeholder        string
	Help, Error        string
	Required, Disabled bool
	// ValidateURL is posted by HTMX when the choice changes. It answers with
	// the whole field.
	ValidateURL string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the select.
	Attrs templ.Attributes
	// Size is that of the control.
	Size Size
	// Styled draws the list of options with the tokens of the theme, where the
	// browser supports appearance: base-select. Others show their own list.
	Styled bool
}

func (p SelectFieldProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p SelectFieldProps) selectAttributes() templ.Attributes {
	base := "gosh-input"
	if p.Styled {
		base += " gosh-select"
	}
	attrs := p.field().control(base+" "+controlSizes[p.Size], p.Attrs, p.Required, p.Disabled)
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

// SelectField renders a labeled native select.
func SelectField(props SelectFieldProps) templ.Component {
	if err := checkKnown("size", props.Size, controlSizes); err != nil {
		return validated("SelectField", err, nil)
	}
	err := errors.Join(
		props.field().validate(props.Attrs, "id", "name", "required", "disabled", "aria-invalid", "aria-describedby"),
		checkOptions(props.Options, props.Value),
		checkPlain(props.Options),
		checkValidation(props.ValidateURL, props.Attrs),
	)
	return validated("SelectField", err, selectField(props))
}

// CheckboxProps configures a Checkbox or a Switch. ID, Name and Label are
// required.
type CheckboxProps struct {
	ID, Name, Label string
	// Value is sent when checked. The browser sends "on" when it is empty.
	Value              string
	Checked            bool
	Help, Error        string
	Required, Disabled bool
	// ValidateURL is posted by HTMX when the box changes. It answers with the
	// whole field.
	ValidateURL string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input.
	Attrs templ.Attributes
	// Palette colors it instead of the primary color.
	Palette Palette
}

func (p CheckboxProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p CheckboxProps) validate() error {
	return errors.Join(
		checkKnown("palette", p.Palette, palettes),
		checkValidation(p.ValidateURL, p.Attrs),
		p.field().validate(p.Attrs,
			"id", "name", "type", "role", "value", "checked", "required", "disabled", "aria-invalid", "aria-describedby"),
	)
}

func (p CheckboxProps) inputAttributes(base, role string) templ.Attributes {
	attrs := p.field().control(base+" "+accentClasses[p.Palette], p.Attrs, p.Required, p.Disabled)
	attrs["type"] = "checkbox"
	if role != "" {
		attrs["role"] = role
	}
	if p.Value != "" {
		attrs["value"] = p.Value
	}
	if p.Checked {
		attrs["checked"] = true
	}
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

// Checkbox renders a labeled native checkbox.
func Checkbox(props CheckboxProps) templ.Component {
	return validated("Checkbox", props.validate(), checkbox(props, props.inputAttributes("gosh-check", "")))
}

// Switch renders a checkbox that is announced and drawn as an on/off switch.
func Switch(props CheckboxProps) templ.Component {
	return validated("Switch", props.validate(), checkbox(props, props.inputAttributes("gosh-switch", "switch")))
}

// RadioGroupProps configures a RadioGroup. ID, Name, Label and Options are
// required.
type RadioGroupProps struct {
	ID, Name, Label string
	Options         []Option
	// Value checks an option. It must be empty or the value of an option.
	Value              string
	Help, Error        string
	Required, Disabled bool
	// ValidateURL is posted by HTMX when the choice changes. It answers with
	// the whole group.
	ValidateURL string
	// Class adds classes to the fieldset.
	Class string
	// Attrs adds attributes to the fieldset, such as hx-*.
	Attrs templ.Attributes
}

func (p RadioGroupProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p RadioGroupProps) fieldsetAttributes() templ.Attributes {
	extra, _ := p.Attrs["class"].(string)
	attrs := BoxProps{Attrs: p.Attrs}.attributes()
	for name, value := range p.field().wrapper(strings.TrimSpace(extra + " " + p.Class)) {
		attrs[name] = value
	}
	if ids := p.field().describedBy(); ids != "" {
		attrs["aria-describedby"] = ids
	}
	if p.Disabled {
		attrs["disabled"] = true
	}
	if p.ValidateURL != "" {
		addValidation(attrs, p.ValidateURL, p.ID)
		attrs["hx-include"] = "this"
	}
	return attrs
}

func (p RadioGroupProps) optionID(i int) string { return p.ID + "-" + strconv.Itoa(i) }

func (p RadioGroupProps) radioAttributes(i int, option Option) templ.Attributes {
	attrs := templ.Attributes{
		"class": "gosh-check",
		"type":  "radio",
		"id":    p.optionID(i),
		"name":  p.Name,
		"value": option.Value,
	}
	if option.Value == p.Value && p.Value != "" {
		attrs["checked"] = true
	}
	if p.Required {
		attrs["required"] = true
	}
	if option.Disabled {
		attrs["disabled"] = true
	}
	if p.Error != "" {
		attrs["aria-invalid"] = "true"
	}
	return attrs
}

func (p RadioGroupProps) choices() []choice {
	choices := make([]choice, len(p.Options))
	for i, option := range p.Options {
		choices[i] = newChoice(p.optionID(i), option, p.radioAttributes(i, option))
	}
	return choices
}

func (p RadioGroupProps) validate() error {
	err := errors.Join(
		p.field().validate(p.Attrs, "id", "disabled", "aria-describedby"),
		checkOptions(p.Options, p.Value),
		checkValidation(p.ValidateURL, p.Attrs),
	)
	if p.ValidateURL != "" {
		err = errors.Join(err, checkReserved(p.Attrs, "hx-include"))
	}
	return err
}

// RadioGroup renders native radio buttons inside a fieldset named by its legend.
func RadioGroup(props RadioGroupProps) templ.Component {
	return validated("RadioGroup", props.validate(), radioGroup(props, false))
}
