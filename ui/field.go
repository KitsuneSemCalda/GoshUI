package ui

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// field holds what every form field shares.
type formField struct {
	id, name, label, help, err string
}

func (f formField) validate(attrs templ.Attributes, reserved ...string) error {
	errs := []error{checkClass(attrs), checkReserved(attrs, reserved...), checkID(f.id)}
	if f.name == "" {
		errs = append(errs, errors.New("Name is required"))
	}
	if strings.TrimSpace(f.label) == "" {
		errs = append(errs, errors.New("Label is required to name the field"))
	}
	return errors.Join(errs...)
}

// validID matches ids that are also safe inside a CSS selector, where HTMX puts
// them. Anything else could point a swap at another element.
var validID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// checkID reports an error if id cannot identify an element.
func checkID(id string) error {
	if !validID.MatchString(id) {
		return fmt.Errorf("ID must be set, start with a letter and have only letters, digits, - and _, got %q", id)
	}
	return nil
}

// checkReserved reports the attributes that the component sets itself. Like
// HTML, it ignores case, and it treats data-hx-* as hx-*.
func checkReserved(attrs templ.Attributes, names ...string) error {
	var errs []error
	for attribute := range attrs {
		lower := strings.ToLower(attribute)
		if strings.HasPrefix(lower, "data-hx-") {
			lower = strings.TrimPrefix(lower, "data-")
		}
		if slices.Contains(names, lower) {
			errs = append(errs, fmt.Errorf("attribute %q is set by the component, not Attrs", attribute))
		}
	}
	return errors.Join(errs...)
}

func (f formField) helpID() string  { return f.id + "-help" }
func (f formField) errorID() string { return f.id + "-error" }

func (f formField) wrapper(extra string) templ.Attributes {
	return templ.Attributes{
		"id":    f.id + "-field",
		"class": class.Merge("flex flex-col gap-stack-xs", extra),
	}
}

// describedBy lists the ids of the hint and error messages being shown.
func (f formField) describedBy() string {
	var ids []string
	if f.help != "" {
		ids = append(ids, f.helpID())
	}
	if f.err != "" {
		ids = append(ids, f.errorID())
	}
	return strings.Join(ids, " ")
}

// control returns attrs with the classes of base and the state of the field.
func (f formField) control(base string, attrs templ.Attributes, required, disabled bool) templ.Attributes {
	extra, _ := attrs["class"].(string)

	out := BoxProps{Attrs: attrs}.attributes()
	out["class"] = class.Merge(base, extra)
	out["id"] = f.id
	out["name"] = f.name
	if required {
		out["required"] = true
	}
	if disabled {
		out["disabled"] = true
	}
	if ids := f.describedBy(); ids != "" {
		out["aria-describedby"] = ids
	}
	if f.err != "" {
		out["aria-invalid"] = "true"
	}
	return out
}
