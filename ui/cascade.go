package ui

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// CascadeOption is a choice of a CascadeSelect, and those that follow it.
type CascadeOption struct {
	Value, Label string
	Disabled     bool
	Children     []CascadeOption
	// Branch says that the option has Children still to be loaded from the
	// Source.
	Branch bool
}

// CascadeSelectProps configures a CascadeSelect. ID, Name, Label, Levels and
// Options are required.
type CascadeSelectProps struct {
	ID, Name, Label string
	// Levels names the select of each level, such as Country, State and City.
	Levels  []string
	Options []CascadeOption
	// Values is the chosen path, one value per level.
	Values []string
	// Placeholder is the empty choice. It defaults to "Choose…".
	Placeholder        string
	Help, Error        string
	Required, Disabled bool
	// Source is asked by HTMX, with the values chosen so far, when a level
	// changes. It answers with the whole field, whose Options hold the children
	// of the path. Without it every level is sent with the page and Alpine
	// shows them.
	Source string
	Size   Size
	// Class adds classes to the fieldset.
	Class string
	// Attrs adds attributes to the fieldset.
	Attrs templ.Attributes
}

func (p CascadeSelectProps) field() formField {
	return formField{p.ID, p.Name, p.Label, p.Help, p.Error}
}

// CascadePath returns the longest start of values that follows the options,
// stopping at a disabled one. A Source uses it to drop the choices that stopped
// making sense when a level above them changed.
func CascadePath(options []CascadeOption, values []string) []string {
	var path []string
	for _, value := range values {
		i := slices.IndexFunc(options, func(o CascadeOption) bool { return o.Value == value && !o.Disabled })
		if i < 0 || value == "" {
			break
		}
		path = append(path, value)
		options = options[i].Children
	}
	return path
}

// ValidateCascade checks what a CascadeSelect sends: a path of enabled options
// down to one with nothing below it. Call it on the server: the browser cannot
// be trusted.
func ValidateCascade(options []CascadeOption, values []string) error {
	incomplete := errors.New("ui: the values are not a complete path of the options")
	if len(values) == 0 || len(CascadePath(options, values)) != len(values) {
		return incomplete
	}
	var last CascadeOption
	for _, value := range values {
		last = options[slices.IndexFunc(options, func(o CascadeOption) bool { return o.Value == value && !o.Disabled })]
		options = last.Children
	}
	if len(last.Children) > 0 || last.Branch {
		return incomplete
	}
	return nil
}

// cascadeLevel is one select: the children of one option.
type cascadeLevel struct {
	key      string
	depth    int
	options  []CascadeOption
	selected string
	shown    bool
}

// levels lists the selects to render: those of the chosen path and, without a
// Source, every other one, hidden.
func (p CascadeSelectProps) levels() []cascadeLevel {
	var levels []cascadeLevel
	var walk func(key string, depth int, options []CascadeOption, shown bool)
	walk = func(key string, depth int, options []CascadeOption, shown bool) {
		selected := ""
		if shown && depth < len(p.Values) {
			selected = p.Values[depth]
		}
		levels = append(levels, cascadeLevel{key, depth, options, selected, shown})
		for i, option := range options {
			chosen := selected != "" && option.Value == selected
			if len(option.Children) > 0 && (chosen || p.Source == "") {
				walk(key+"-"+strconv.Itoa(i), depth+1, option.Children, chosen)
			}
		}
	}
	walk("0", 0, p.Options, true)
	return levels
}

func (p CascadeSelectProps) levelID(level cascadeLevel) string {
	return p.ID + strings.TrimPrefix(level.key, "0")
}

func (p CascadeSelectProps) childKey(level cascadeLevel, i int) string {
	if len(level.options[i].Children) == 0 || p.Source != "" {
		return ""
	}
	return level.key + "-" + strconv.Itoa(i)
}

func (p CascadeSelectProps) selectAttributes(level cascadeLevel) templ.Attributes {
	attrs := templ.Attributes{
		"id":    p.levelID(level),
		"name":  p.Name,
		"class": class.Merge("gosh-input", controlSizes[p.Size]),
	}
	if p.Required {
		attrs["required"] = true
	}
	if !level.shown {
		attrs["disabled"] = true
	}
	// On each select, so that the messages are read when it is focused.
	if ids := p.field().describedBy(); ids != "" {
		attrs["aria-describedby"] = ids
	}
	if p.Error != "" {
		attrs["aria-invalid"] = "true"
	}
	return attrs
}

func (p CascadeSelectProps) fieldsetAttributes() templ.Attributes {
	own, _ := p.Attrs["class"].(string)
	attrs := BoxProps{Attrs: p.Attrs}.attributes()
	for name, value := range p.field().wrapper(class.Merge("gosh-cascade", own, p.Class)) {
		attrs[name] = value
	}
	if p.Disabled {
		attrs["disabled"] = true
	}
	if p.Source == "" {
		attrs["x-data"] = "goshCascade"
		attrs["x-bind"] = "root"
		return attrs
	}
	// The fieldset asks, not the select that changed: HTMX would send the value
	// of that one first, and the order of the path would be lost.
	attrs["hx-get"] = p.Source
	attrs["hx-trigger"] = "change"
	attrs["hx-include"] = "this"
	attrs["hx-target"] = "#" + p.ID + "-field"
	attrs["hx-swap"] = "outerHTML"
	return attrs
}

// checkCascade checks the options of one level and of those below it.
func (p CascadeSelectProps) checkCascade(options []CascadeOption, depth int) error {
	if depth >= len(p.Levels) {
		return errors.New("Levels must name every level of the Options")
	}
	seen := map[string]bool{}
	for _, option := range options {
		if option.Value == "" || strings.TrimSpace(option.Label) == "" {
			return errors.New("every option needs a Value and a Label")
		}
		if seen[option.Value] {
			return errors.New("the values of the options of a level must differ")
		}
		seen[option.Value] = true
		if option.Branch && p.Source == "" {
			return errors.New("Branch needs a Source to load the children")
		}
		if option.Branch && depth+1 >= len(p.Levels) {
			return errors.New("Levels must name every level of the Options")
		}
		if len(option.Children) > 0 {
			if err := p.checkCascade(option.Children, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

// CascadeSelect chooses a path through a tree, one native select per level,
// such as a country, its state and its city. The form sends Name once per
// level, in order.
func CascadeSelect(props CascadeSelectProps) templ.Component {
	if err := checkKnown("size", props.Size, controlSizes); err != nil {
		return validated("CascadeSelect", err, nil)
	}
	errs := []error{props.field().validate(props.Attrs, "id", "disabled", "aria-describedby", "x-data", "x-bind")}
	if props.Source != "" {
		errs = append(errs, checkReserved(props.Attrs, "hx-get", "hx-post", "hx-put", "hx-patch", "hx-delete",
			"hx-trigger", "hx-target", "hx-swap", "hx-include", "hx-params", "hx-vals"))
	}
	if len(props.Options) == 0 {
		errs = append(errs, errors.New("Options is required"))
	} else {
		errs = append(errs, props.checkCascade(props.Options, 0))
	}
	if slices.ContainsFunc(props.Levels, func(name string) bool { return strings.TrimSpace(name) == "" }) {
		errs = append(errs, errors.New("Levels cannot have an empty name"))
	}
	if len(CascadePath(props.Options, props.Values)) != len(props.Values) {
		errs = append(errs, errors.New("Values is not a path of the Options"))
	}
	return validated("CascadeSelect", errors.Join(errs...), cascadeSelect(props))
}
