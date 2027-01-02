package ui

import (
	"errors"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// FieldProps configures a Field. ID, Name and Label are required.
type FieldProps struct {
	// ID identifies the control. The wrapper gets ID + "-field".
	ID, Name, Label string
	// Help is a hint shown below the control.
	Help string
	// Error marks the control as invalid and shows the message.
	Error              string
	Required, Disabled bool
	// ValidateURL is posted by HTMX when the value changes. It answers with the
	// whole field.
	ValidateURL string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the wrapper.
	Attrs templ.Attributes
}

func (p FieldProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

// ControlAttributes are what the control inside the Field needs: its id and
// name, the ids of the messages, whether it is invalid, required or disabled,
// and the HTMX attributes of ValidateURL. Spread them on a single labelable
// element, such as an input, select or textarea.
func (p FieldProps) ControlAttributes() templ.Attributes {
	attrs := p.field().control("", nil, p.Required, p.Disabled)
	delete(attrs, "class")
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

func (p FieldProps) wrapperAttributes() templ.Attributes {
	own, _ := p.Attrs["class"].(string)
	attrs := BoxProps{Attrs: p.Attrs}.attributes()
	for name, value := range p.field().wrapper(class.Merge(own, p.Class)) {
		attrs[name] = value
	}
	return attrs
}

// Field labels a control that GoshUI does not have, given as its children, with
// the same hint and error messages of the other fields. The control spreads
// ControlAttributes.
func Field(props FieldProps) templ.Component {
	err := errors.Join(
		props.field().validate(props.Attrs, "id"),
		checkValidation(props.ValidateURL, props.Attrs),
	)
	return validated("Field", err, customField(props))
}
