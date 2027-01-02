package ui

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// inputColor matches the only form of color a native color input takes.
var inputColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// ColorPickerProps configures a ColorPicker. ID, Name and Label are required.
type ColorPickerProps struct {
	ID, Name, Label string
	// Value is a color such as #005fcc. It defaults to #000000.
	Value string
	// Swatches are colors offered as buttons, in the same form.
	Swatches []string
	// SwatchesLabel names that group. It defaults to "Suggested colors".
	SwatchesLabel string
	Help, Error   string
	Disabled      bool
	// ValidateURL is posted by HTMX when the color changes. It answers with the
	// whole field.
	ValidateURL string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input.
	Attrs templ.Attributes
}

func (p ColorPickerProps) field() formField {
	return formField{p.ID, p.Name, p.Label, p.Help, p.Error}
}

func (p ColorPickerProps) value() string {
	return strings.ToLower(orDefault(p.Value, "#000000"))
}

func (p ColorPickerProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-color", p.Attrs, false, p.Disabled)
	attrs["type"] = "color"
	attrs["value"] = p.value()
	attrs["x-bind"] = "input"
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

// ColorPicker renders a native color input. With Alpine it also shows the
// hexadecimal value and the Swatches.
func ColorPicker(props ColorPickerProps) templ.Component {
	errs := []error{
		props.field().validate(props.Attrs, "id", "name", "type", "value", "disabled", "aria-invalid", "aria-describedby", "x-bind"),
		checkValidation(props.ValidateURL, props.Attrs),
	}
	for _, color := range append([]string{props.value()}, props.Swatches...) {
		if !inputColor.MatchString(color) {
			errs = append(errs, errors.New("colors must be hexadecimal with six digits, such as #005fcc"))
			break
		}
	}
	return validated("ColorPicker", errors.Join(errs...), colorPicker(props))
}

// Size of the drawing area of a SignaturePad, in the units of its value.
const (
	signatureWidth  = 600
	signatureHeight = 200
	// signatureLimit bounds the value, in bytes. goshui.js stops before it.
	signatureLimit = 100_000
)

// signaturePath matches the strokes that a SignaturePad sends, and nothing else
// that a path could say.
var signaturePath = regexp.MustCompile(`^(M\d{1,3} \d{1,3}(L\d{1,3} \d{1,3})+)*$`)

// ValidateSignature reports whether value is what a SignaturePad sends. Call it
// on the server before keeping or showing a signature. An empty value is valid:
// check for it if a signature is required.
func ValidateSignature(value string) error {
	if len(value) > signatureLimit || !signaturePath.MatchString(value) {
		return errors.New("ui: not a signature")
	}
	return nil
}

// SignaturePadProps configures a SignaturePad. ID, Name and Label are required.
type SignaturePadProps struct {
	ID, Name, Label string
	// Value draws a signature kept before. It must pass ValidateSignature.
	Value string
	// Typed adds a text input to type a name instead of drawing, for those who
	// cannot use a pointer. It is sent under Name + "-typed"; on the server,
	// accept either one.
	Typed bool
	// TypedValue fills that input.
	TypedValue string
	// TypedLabel names it. It defaults to "Or type your full name".
	TypedLabel string
	// Help is a hint below the field.
	Help, Error string
	Disabled    bool
	// ClearLabel is the text of the button that erases. It defaults to "Clear".
	ClearLabel string
	// Class adds classes to the wrapper.
	Class string
	Attrs templ.Attributes
}

func (p SignaturePadProps) field() formField {
	return formField{p.ID, p.Name, p.Label, p.Help, p.Error}
}

func (p SignaturePadProps) padAttributes() templ.Attributes {
	attrs := styled(p.Attrs, "", "gosh-signature")
	attrs["id"] = p.ID
	attrs["role"] = "img"
	attrs["aria-labelledby"] = p.ID + "-label"
	if ids := p.field().describedBy(); ids != "" {
		attrs["aria-describedby"] = ids
	}
	if p.Error != "" {
		attrs["data-invalid"] = true
	}
	if p.Disabled {
		attrs["data-disabled"] = true
	}
	return attrs
}

func (p SignaturePadProps) typedAttributes() templ.Attributes {
	attrs := templ.Attributes{
		"class":        "gosh-input",
		"type":         "text",
		"id":           p.ID + "-typed",
		"name":         p.Name + "-typed",
		"value":        p.TypedValue,
		"maxlength":    "200",
		"autocomplete": "name",
	}
	if ids := p.field().describedBy(); ids != "" {
		attrs["aria-describedby"] = ids
	}
	if p.Error != "" {
		attrs["aria-invalid"] = "true"
	}
	if p.Disabled {
		attrs["disabled"] = true
	}
	return attrs
}

// SignaturePad takes a signature drawn with a pointer. The form sends it under
// Name as the strokes of an SVG path, which ValidateSignature checks. Drawing
// needs Alpine and depends on the path of the movement, so set Typed unless
// there is another way to agree.
func SignaturePad(props SignaturePadProps) templ.Component {
	errs := []error{
		props.field().validate(props.Attrs, "id", "role", "aria-labelledby", "aria-describedby", "x-bind", "viewbox", "data-invalid"),
	}
	if ValidateSignature(props.Value) != nil {
		errs = append(errs, errors.New("Value is not a signature"))
	}
	if !props.Typed && props.TypedValue != "" {
		errs = append(errs, errors.New("TypedValue needs Typed"))
	}
	return validated("SignaturePad", errors.Join(errs...), signaturePad(props))
}

// AvatarGroupProps configures an AvatarGroup. Label and Avatars are required.
type AvatarGroupProps struct {
	// Label names the list.
	Label   string
	Avatars []AvatarProps
	// Max is how many are shown; the rest are counted. Zero shows all.
	Max int
	// MoreLabel names the count of the rest. It defaults to "3 more".
	MoreLabel func(rest int) string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

func (p AvatarGroupProps) shown() []AvatarProps {
	if p.Max > 0 && p.Max < len(p.Avatars) {
		return slices.Clone(p.Avatars[:p.Max])
	}
	return p.Avatars
}

// AvatarGroup shows several avatars overlapped, in a list.
func AvatarGroup(props AvatarGroupProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "aria-label")}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the list"))
	}
	if len(props.Avatars) == 0 {
		errs = append(errs, errors.New("Avatars is required"))
	}
	if props.Max < 0 {
		errs = append(errs, errors.New("Max cannot be negative"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-avatar-group")
	attrs["aria-label"] = props.Label
	return validated("AvatarGroup", errors.Join(errs...), avatarGroup(props, attrs))
}

func (p AvatarGroupProps) moreLabel(rest int) string {
	if p.MoreLabel != nil {
		return p.MoreLabel(rest)
	}
	return strconv.Itoa(rest) + " more"
}
