package ui

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/a-h/templ"
)

// validated renders component, or fails the render if the props are invalid.
func validated(name string, err error, component templ.Component) templ.Component {
	if err == nil {
		return component
	}
	return templ.ComponentFunc(func(context.Context, io.Writer) error {
		return fmt.Errorf("ui: %s: %w", name, err)
	})
}

// checkKnown reports an error if value is not a key of known.
func checkKnown[K ~int, V any](field string, value K, known map[K]V) error {
	if _, ok := known[value]; !ok {
		return fmt.Errorf("unknown %s %d", field, value)
	}
	return nil
}

// checkClass reports an error if the class attribute cannot be merged.
func checkClass(attrs templ.Attributes) error {
	for name := range attrs {
		// A second class attribute would escape the merge.
		if name != "class" && strings.EqualFold(name, "class") {
			return fmt.Errorf("write the attribute %q as class", name)
		}
	}
	value, found := attrs["class"]
	if !found {
		return nil
	}
	if _, ok := value.(string); !ok {
		return fmt.Errorf("class attribute must be a string, got %T", value)
	}
	return nil
}
