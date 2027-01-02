package ui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// Tabs, Menu, Combobox and the Escape key of Tooltip are Alpine.js components
// defined in theme.Script. The application serves it and loads it before
// Alpine.js.

// Tab is one tab of Tabs and the panel it shows.
type Tab struct {
	Label   string
	Content templ.Component
	// Source is a URL that HTMX loads into the panel when it is first shown.
	// Content is then optional and shown meanwhile, a Spinner by default.
	Source string
}

// TabsProps configures Tabs. ID, Label and Items are required.
type TabsProps struct {
	ID string
	// Label names the list of tabs.
	Label string
	Items []Tab
	// Selected is the index of the panel shown when the page is rendered.
	Selected int
	// LoadError is shown when the Source of a tab fails. It defaults to
	// "Could not load.".
	LoadError string
	// Class adds classes.
	Class string
	Attrs templ.Attributes
}

func (p TabsProps) tabID(i int) string   { return p.ID + "-tab-" + strconv.Itoa(i) }
func (p TabsProps) panelID(i int) string { return p.ID + "-panel-" + strconv.Itoa(i) }

func (p TabsProps) panelAttributes(i int) templ.Attributes {
	if p.Items[i].Source == "" {
		return nil
	}
	return lazyAttributes(p.Items[i].Source, i == p.Selected)
}

// Tabs switches between panels without leaving the page. For one page per tab,
// use TabNav. Until Alpine.js starts, the tabs are hidden and every panel
// without a Source is shown.
func Tabs(props TabsProps) templ.Component {
	errs := []error{checkID(props.ID), checkClass(props.Attrs), checkReserved(props.Attrs, "id", "x-data")}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the tabs"))
	}
	if len(props.Items) == 0 || props.Selected < 0 || props.Selected >= len(props.Items) {
		errs = append(errs, fmt.Errorf("Selected must be an index of Items, got %d of %d", props.Selected, len(props.Items)))
	}
	for i, item := range props.Items {
		if item.Label == "" || item.Content == nil && item.Source == "" {
			errs = append(errs, fmt.Errorf("item %d needs Label and Content or Source", i))
		}
	}
	attrs := styled(props.Attrs, props.Class, "flex flex-col gap-stack-md")
	attrs["id"] = props.ID
	attrs["x-data"] = "goshTabs"
	return validated("Tabs", errors.Join(errs...), tabs(props, attrs))
}

// TooltipProps configures a Tooltip. ID and Text are required.
type TooltipProps struct {
	ID, Text string
}

// Tooltip renders a Button described by a short hint, shown on hover and focus.
// The hint adds to the name of the button and never replaces it, so a button
// with only an icon still needs an IconLabel. Touch screens have no hover, so
// put nothing essential in it.
func Tooltip(props TooltipProps, trigger ButtonProps) templ.Component {
	errs := []error{checkID(props.ID), trigger.validate(), checkReserved(trigger.Attrs, "aria-describedby")}
	if strings.TrimSpace(props.Text) == "" {
		errs = append(errs, errors.New("Text is required"))
	}
	attrs := templ.Attributes{"aria-describedby": props.ID}
	for name, value := range trigger.Attrs {
		attrs[name] = value
	}
	trigger.Attrs = attrs
	return validated("Tooltip", errors.Join(errs...), tooltip(props, trigger))
}

// MenuItem is an action of a Menu: a link when Href is set, a button otherwise.
type MenuItem struct {
	Label, Href string
	// External allows an address on another site.
	External bool
	// Attrs adds attributes to the item, such as hx-* and command.
	Attrs templ.Attributes
}

// MenuProps configures a Menu. ID, Label and Items are required.
type MenuProps struct {
	ID string
	// Label is the text of the button that opens the menu.
	Label string
	Items []MenuItem
	// Button configures that button.
	Button ButtonProps
}

func (p MenuProps) trigger() ButtonProps {
	button := p.Button
	attrs := templ.Attributes{
		"id": p.ID + "-trigger", "popovertarget": p.ID,
		"aria-haspopup": "menu", "x-bind": "trigger", "hidden": true,
	}
	for name, value := range button.Attrs {
		attrs[name] = value
	}
	button.Attrs = attrs
	return button
}

func (i MenuItem) attributes() templ.Attributes {
	attrs := styled(i.Attrs, "", "gosh-menuitem")
	attrs["role"] = "menuitem"
	if i.External {
		attrs["rel"] = externalRel
	}
	return attrs
}

// Menu renders a button that opens a list of actions, moved through with the
// arrow keys. For free content, such as a form, use Popover.
func Menu(props MenuProps) templ.Component {
	errs := []error{
		checkID(props.ID), props.Button.validate(),
		checkReserved(props.Button.Attrs, "id", "popovertarget", "aria-haspopup", "x-bind", "hidden"),
	}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the button"))
	}
	if props.Button.IconLabel != "" {
		errs = append(errs, errors.New("Button shows Label, so it cannot have an IconLabel"))
	}
	if len(props.Items) == 0 {
		errs = append(errs, errors.New("Items is required"))
	}
	for i, item := range props.Items {
		if item.Label == "" {
			errs = append(errs, fmt.Errorf("item %d needs a Label", i))
		}
		errs = append(errs, checkClass(item.Attrs), checkReserved(item.Attrs, "role", "tabindex", "href", "type"))
		if item.External {
			errs = append(errs, checkReserved(item.Attrs, "rel"))
		}
		if err := checkExternal(item.Href, item.External); err != nil {
			errs = append(errs, fmt.Errorf("item %d: %w", i, err))
		}
	}
	return validated("Menu", errors.Join(errs...), menu(props))
}

// ComboboxProps configures a Combobox. ID, Name and Label are required.
type ComboboxProps struct {
	ID, Name, Label string
	// Options are the choices. With Source they may start empty.
	Options []Option
	// Value is the chosen option. It must be empty or the value of an option.
	Value string
	// Source is a URL that HTMX asks for options as the user types, with the
	// text in the Name + "-query" parameter. It answers with ComboboxOptions.
	// Without it, Options are filtered in the browser.
	Source             string
	Help, Error        string
	Required, Disabled bool
	// ValidateURL is posted by HTMX when an option is chosen. It answers with
	// the whole field.
	ValidateURL string
	// EmptyLabel is announced when no option matches. It defaults to "No
	// results".
	EmptyLabel string
	// ChoiceError keeps a form from sending text that chose no option. It
	// defaults to "Choose an option from the list.".
	ChoiceError string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the text input.
	Attrs templ.Attributes
	// Size is that of the control.
	Size Size
}

func (p ComboboxProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p ComboboxProps) listID() string { return p.ID + "-list" }

func (p ComboboxProps) selectedLabel() string {
	if i := slices.IndexFunc(p.Options, func(o Option) bool { return o.Value == p.Value }); i >= 0 {
		return p.Options[i].Label
	}
	return ""
}

func (p ComboboxProps) wrapperAttributes() templ.Attributes {
	attrs := p.field().wrapper(p.Class)
	attrs["x-data"] = "goshCombobox"
	attrs["x-bind"] = "root"
	if p.Source != "" {
		attrs["data-gosh-remote"] = true
	}
	return attrs
}

func (p ComboboxProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-input"+" "+controlSizes[p.Size], p.Attrs, p.Required, p.Disabled)
	attrs["name"] = p.Name + "-query"
	attrs["x-ref"] = "input"
	attrs["x-bind"] = "input"
	attrs["type"] = "text"
	attrs["role"] = "combobox"
	attrs["autocomplete"] = "off"
	attrs["aria-autocomplete"] = "list"
	attrs["aria-expanded"] = "false"
	attrs["aria-controls"] = p.listID()
	attrs["value"] = p.selectedLabel()
	attrs["data-choice-error"] = orDefault(p.ChoiceError, "Choose an option from the list.")
	if p.Source != "" {
		attrs["hx-get"] = p.Source
		attrs["hx-trigger"] = "input changed delay:200ms"
		attrs["hx-target"] = "#" + p.listID()
		attrs["hx-swap"] = "innerHTML"
	}
	return attrs
}

func (p ComboboxProps) valueAttributes() templ.Attributes {
	attrs := templ.Attributes{
		"type": "hidden", "id": p.ID + "-value", "name": p.Name,
		"value": p.Value, "data-default": p.Value, "x-ref": "value",
	}
	if p.Disabled {
		attrs["disabled"] = true
	}
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

// Combobox renders a text input that searches a list of options and submits the
// value of the chosen one. It needs theme.Script; without it, use SelectField.
func Combobox(props ComboboxProps) templ.Component {
	if err := checkKnown("size", props.Size, controlSizes); err != nil {
		return validated("Combobox", err, nil)
	}
	errs := []error{props.field().validate(props.Attrs,
		"id", "name", "type", "role", "value", "required", "disabled", "autocomplete",
		"aria-invalid", "aria-describedby", "aria-autocomplete", "aria-expanded", "aria-controls", "x-ref", "x-bind", "data-choice-error")}
	errs = append(errs, checkValidation(props.ValidateURL, props.Attrs))
	if props.Source != "" {
		errs = append(errs, checkReserved(props.Attrs, "hx-get", "hx-trigger", "hx-target", "hx-swap"))
	}
	if props.Source == "" || props.Value != "" {
		errs = append(errs, checkOptions(props.Options, props.Value))
	}
	errs = append(errs, checkPlain(props.Options))
	return validated("Combobox", errors.Join(errs...), combobox(props))
}

// ComboboxOptions renders the options of the Combobox with the given ID, for
// the response to its Source. An empty list shows nothing.
func ComboboxOptions(id string, options []Option) templ.Component {
	return validated("ComboboxOptions", errors.Join(checkID(id), checkPlain(options)), comboboxOptions(id+"-list", options))
}

// FileFieldProps configures a FileField. ID, Name and Label are required.
type FileFieldProps struct {
	ID, Name, Label string
	// Accept limits the file types offered, such as "image/*,.pdf". The server
	// must still check what it receives.
	Accept             string
	Multiple           bool
	Help, Error        string
	Required, Disabled bool
	// MaxSize rejects larger files in the browser, in bytes. The server must
	// still check, with upload.Files. Zero means no limit.
	MaxSize int64
	// SizeError is shown for a larger file. It defaults to "The file is too
	// large.".
	SizeError string
	// Dropzone makes a large area to drop files on. The native input already
	// accepts them; Alpine marks the area while files are over it.
	Dropzone bool
	// DropLabel is the hint of that area. It defaults to "Choose a file or drop
	// it here.". Accept does not limit dropped files: check them on the server.
	DropLabel string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input.
	Attrs templ.Attributes
}

func (p FileFieldProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p FileFieldProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-input gosh-file", p.Attrs, p.Required, p.Disabled)
	attrs["type"] = "file"
	if p.Dropzone {
		attrs["class"] = class.Merge("gosh-input gosh-file gosh-dropzone", attrs["class"].(string))
	}
	if p.Accept != "" {
		attrs["accept"] = p.Accept
	}
	if p.Multiple {
		attrs["multiple"] = true
	}
	if p.MaxSize > 0 {
		attrs["data-max-size"] = strconv.FormatInt(p.MaxSize, 10)
		attrs["data-size-error"] = orDefault(p.SizeError, "The file is too large.")
		attrs["x-bind"] = "input"
	}
	return attrs
}

// FileField renders a labeled native file input. Its form needs
// hx-encoding="multipart/form-data" with HTMX, or enctype without it. A browser
// never restores the chosen file, so swapping the field clears it.
func FileField(props FileFieldProps) templ.Component {
	if props.MaxSize < 0 {
		return validated("FileField", errors.New("MaxSize cannot be negative"), nil)
	}
	err := props.field().validate(props.Attrs,
		"x-bind", "id", "name", "type", "value", "accept", "multiple", "required", "disabled", "aria-invalid", "aria-describedby",
		"data-max-size", "data-size-error")
	return validated("FileField", err, fileField(props))
}
