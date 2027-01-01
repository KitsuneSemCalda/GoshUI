package ui

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// FieldsetProps configures a Fieldset. ID and Label are required.
type FieldsetProps struct {
	// ID identifies the group. The fieldset gets ID + "-field".
	ID, Label string
	// Help is a hint shown below the fields.
	Help string
	// Error describes what is wrong with the group as a whole.
	Error string
	// Disabled disables every control inside.
	Disabled bool
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds attributes to the fieldset, such as hx-*.
	Attrs templ.Attributes
}

func (p FieldsetProps) field() formField {
	return formField{id: p.ID, label: p.Label, help: p.Help, err: p.Error}
}

func (p FieldsetProps) attributes() templ.Attributes {
	return groupAttributes(p.field(), p.Attrs, p.Class, p.Disabled, "gap-stack-md")
}

// Fieldset groups related fields under a legend that names them all.
func Fieldset(props FieldsetProps) templ.Component {
	errs := []error{
		checkClass(props.Attrs),
		checkReserved(props.Attrs, "id", "disabled", "aria-describedby"),
		checkID(props.ID),
	}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the group"))
	}
	return validated("Fieldset", errors.Join(errs...), fieldset(props))
}

// groupAttributes are those of a fieldset that stands for a field.
func groupAttributes(f formField, attrs templ.Attributes, extra string, disabled bool, base ...string) templ.Attributes {
	own, _ := attrs["class"].(string)
	out := BoxProps{Attrs: attrs}.attributes()
	wrapper := f.wrapper(strings.TrimSpace("gosh-fieldset " + strings.Join(base, " ") + " " + own + " " + extra))
	for name, value := range wrapper {
		out[name] = value
	}
	if ids := f.describedBy(); ids != "" {
		out["aria-describedby"] = ids
	}
	if disabled {
		out["disabled"] = true
	}
	return out
}

// CheckboxGroupProps configures a CheckboxGroup or CheckboxCards. ID, Name,
// Label and Options are required.
//
// There is no Required: on a checkbox it would demand that very box. Check on
// the server that something was chosen, and answer with Error.
type CheckboxGroupProps struct {
	ID, Name, Label string
	Options         []Option
	// Values checks options. Each must be the value of an option, once.
	Values      []string
	Help, Error string
	Disabled    bool
	// Max is how many boxes can be checked; zero means any number. The browser
	// disables the rest once it is reached. Enforce it on the server too.
	Max int
	// SelectAll labels a box that checks or clears all the others. Empty means
	// there is none. It cannot be used with Max.
	SelectAll string
	// ValidateURL is posted by HTMX when a box changes. It answers with the
	// whole group.
	ValidateURL string
	// Class adds classes to the fieldset.
	Class string
	// Attrs adds attributes to the fieldset, such as hx-*.
	Attrs templ.Attributes
}

func (p CheckboxGroupProps) field() formField {
	return formField{p.ID, p.Name, p.Label, p.Help, p.Error}
}

func (p CheckboxGroupProps) scripted() bool { return p.Max > 0 || p.SelectAll != "" }

func (p CheckboxGroupProps) fieldsetAttributes() templ.Attributes {
	attrs := groupAttributes(p.field(), p.Attrs, p.Class, p.Disabled)
	if p.scripted() {
		attrs["x-data"] = "goshChecks"
		attrs["x-bind"] = "group"
	}
	if p.Max > 0 {
		attrs["data-max"] = strconv.Itoa(p.Max)
	}
	if p.ValidateURL != "" {
		addValidation(attrs, p.ValidateURL, p.ID)
		attrs["hx-include"] = "this"
	}
	return attrs
}

func (p CheckboxGroupProps) optionID(i int) string { return p.ID + "-" + strconv.Itoa(i) }

func (p CheckboxGroupProps) boxAttributes(i int, option Option) templ.Attributes {
	attrs := templ.Attributes{
		"class": "gosh-check",
		"type":  "checkbox",
		"id":    p.optionID(i),
		"name":  p.Name,
		"value": option.Value,
	}
	if slices.Contains(p.Values, option.Value) {
		attrs["checked"] = true
	}
	if option.Disabled {
		attrs["disabled"] = true
		// The limit of Max must not enable it again.
		attrs["data-gosh-disabled"] = true
	}
	if p.Error != "" {
		attrs["aria-invalid"] = "true"
	}
	return attrs
}

func (p CheckboxGroupProps) choices() []choice {
	choices := make([]choice, len(p.Options))
	for i, option := range p.Options {
		choices[i] = newChoice(p.optionID(i), option, p.boxAttributes(i, option))
	}
	return choices
}

func (p CheckboxGroupProps) validate() error {
	errs := []error{
		p.field().validate(p.Attrs, "id", "disabled", "aria-describedby"),
		checkOptions(p.Options, ""),
		checkValidation(p.ValidateURL, p.Attrs),
	}
	for i, value := range p.Values {
		if !slices.ContainsFunc(p.Options, func(o Option) bool { return o.Value == value }) {
			errs = append(errs, errors.New("Values has one that is not among the Options"))
		}
		if slices.Contains(p.Values[:i], value) {
			errs = append(errs, errors.New("Values has a repeated one"))
		}
	}
	switch {
	case p.Max < 0:
		errs = append(errs, errors.New("Max cannot be negative"))
	case p.Max > 0 && len(p.Values) > p.Max:
		errs = append(errs, errors.New("Values has more than Max"))
	}
	if p.Max > 0 && p.SelectAll != "" {
		errs = append(errs, errors.New("SelectAll cannot be used with Max"))
	}
	if p.scripted() {
		errs = append(errs, checkReserved(p.Attrs, "x-data", "x-bind", "data-max"))
	}
	if p.ValidateURL != "" {
		errs = append(errs, checkReserved(p.Attrs, "hx-include"))
	}
	return errors.Join(errs...)
}

// CheckboxGroup renders native checkboxes that share a name, inside a fieldset
// named by its legend. The server receives every checked value under Name.
func CheckboxGroup(props CheckboxGroupProps) templ.Component {
	return validated("CheckboxGroup", props.validate(), checkboxGroup(props, false))
}

// CheckboxCards is a CheckboxGroup whose options are drawn as cards.
func CheckboxCards(props CheckboxGroupProps) templ.Component {
	return validated("CheckboxCards", props.validate(), checkboxGroup(props, true))
}

// RadioCards is a RadioGroup whose options are drawn as cards.
func RadioCards(props RadioGroupProps) templ.Component {
	return validated("RadioCards", props.validate(), radioGroup(props, true))
}

// choice is an option of a group, ready to render.
type choice struct {
	id, label, description string
	input                  templ.Attributes
}

func (c choice) labelID() string       { return c.id + "-label" }
func (c choice) descriptionID() string { return c.id + "-description" }

func newChoice(id string, option Option, input templ.Attributes) choice {
	c := choice{id: id, label: option.Label, description: option.Description, input: input}
	if c.description != "" {
		input["aria-describedby"] = c.descriptionID()
	}
	return c
}

// cardAttributes keeps the description out of the name of the input, which the
// surrounding label would otherwise give it.
func (c choice) cardAttributes() templ.Attributes {
	c.input["aria-labelledby"] = c.labelID()
	return c.input
}
