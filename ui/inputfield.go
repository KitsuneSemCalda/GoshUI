package ui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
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
)

var inputTypes = map[InputType]string{
	InputText:     "text",
	InputEmail:    "email",
	InputPassword: "password",
	InputNumber:   "number",
	InputSearch:   "search",
	InputTel:      "tel",
	InputURL:      "url",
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
	Value string
	// Help is a hint shown below the input.
	Help string
	// Error marks the input as invalid and shows the message.
	Error    string
	Required bool
	Disabled bool
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input, such as autocomplete, hx-* and x-*.
	Attrs templ.Attributes
}

func (p InputFieldProps) validate() error {
	errs := []error{checkKnown("type", p.Type, inputTypes), checkClass(p.Attrs)}
	if p.ID == "" || strings.ContainsAny(p.ID, " \t\n\f\r") {
		errs = append(errs, fmt.Errorf("ID must be set and have no spaces, got %q", p.ID))
	}
	if p.Name == "" {
		errs = append(errs, errors.New("Name is required"))
	}
	if strings.TrimSpace(p.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the input"))
	}
	for _, name := range reservedInputAttributes {
		if _, found := p.Attrs[name]; found {
			errs = append(errs, fmt.Errorf("attribute %q is set by the component, not Attrs", name))
		}
	}
	return errors.Join(errs...)
}

func (p InputFieldProps) helpID() string  { return p.ID + "-help" }
func (p InputFieldProps) errorID() string { return p.ID + "-error" }

func (p InputFieldProps) wrapperAttributes() templ.Attributes {
	return templ.Attributes{
		"id":    p.ID + "-field",
		"class": class.Merge("flex flex-col gap-stack-xs", p.Class),
	}
}

func (p InputFieldProps) inputAttributes() templ.Attributes {
	extra, _ := p.Attrs["class"].(string)

	attrs := BoxProps{Attrs: p.Attrs}.attributes()
	attrs["class"] = class.Merge("gosh-input", extra)
	attrs["id"] = p.ID
	attrs["name"] = p.Name
	attrs["type"] = inputTypes[p.Type]
	if p.Value != "" {
		attrs["value"] = p.Value
	}
	if p.Required {
		attrs["required"] = true
	}
	if p.Disabled {
		attrs["disabled"] = true
	}

	var described []string
	if p.Help != "" {
		described = append(described, p.helpID())
	}
	if p.Error != "" {
		described = append(described, p.errorID())
		attrs["aria-invalid"] = "true"
	}
	if len(described) > 0 {
		attrs["aria-describedby"] = strings.Join(described, " ")
	}
	return attrs
}

// InputField renders a labeled input with an optional hint and error message.
func InputField(props InputFieldProps) templ.Component {
	return validated("InputField", props.validate(), inputField(props))
}
