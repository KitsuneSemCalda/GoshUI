package ui

import (
	"errors"

	"github.com/a-h/templ"
)

// TextStyle is a role of text, which sets its size, weight and line height
// together. The zero value is TextStyleNone, which keeps those of the
// component.
type TextStyle int

// Text styles.
const (
	TextStyleNone TextStyle = iota
	TextStyleDisplay
	TextStyleTitle
	TextStyleSubtitle
	TextStyleBody
	TextStyleCaption
	// TextStyleOverline is a short label in capitals above a title.
	TextStyleOverline
)

var textStyles = map[TextStyle]string{
	TextStyleNone:     "",
	TextStyleDisplay:  "gosh-type-display",
	TextStyleTitle:    "gosh-type-title",
	TextStyleSubtitle: "gosh-type-subtitle",
	TextStyleBody:     "gosh-type-body",
	TextStyleCaption:  "gosh-type-caption",
	TextStyleOverline: "gosh-type-overline",
}

func checkTextStyle(p TextProps) error {
	if p.Style != TextStyleNone && p.Size != TextBase {
		return errors.New("Size cannot be used with Style")
	}
	return nil
}

// Surface is the look of a block: its background, outline and elevation. The
// zero value is SurfaceNone.
type Surface int

// Surfaces. Except SurfaceNone, they come with padding and rounded corners.
const (
	SurfaceNone Surface = iota
	// SurfaceSubtle fills with the surface color.
	SurfaceSubtle
	SurfaceOutline
	// SurfaceRaised is outlined and casts a shadow.
	SurfaceRaised
	// SurfaceSolid inverts the colors of the page.
	SurfaceSolid
)

var surfaceClasses = map[Surface]string{
	SurfaceNone:    "",
	SurfaceSubtle:  "gosh-surface-subtle",
	SurfaceOutline: "gosh-surface-outline",
	SurfaceRaised:  "gosh-surface-raised",
	SurfaceSolid:   "gosh-surface-solid",
}

// ThemeMode is the theme of a Theme. The zero value is ThemeLight.
type ThemeMode int

// Theme modes.
const (
	ThemeLight ThemeMode = iota
	ThemeDark
)

var themeModes = map[ThemeMode]string{ThemeLight: "light", ThemeDark: "dark"}

// ThemeProps configures a Theme.
type ThemeProps struct {
	Mode ThemeMode
	As   Element
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds HTML attributes, such as id, hx-*, x-* and aria-*.
	Attrs templ.Attributes
}

// Theme shows its children in one theme, whatever that of the page. A brand
// that overrides the --gosh-color-* properties in :root has to repeat them for
// .gosh-theme[data-theme="light"] or .gosh-theme[data-theme="dark"].
func Theme(props ThemeProps) templ.Component {
	err := errors.Join(
		checkKnown("mode", props.Mode, themeModes),
		checkKnown("element", props.As, elements),
		checkClass(props.Attrs),
		checkReserved(props.Attrs, "data-theme"),
	)
	attrs := styled(props.Attrs, props.Class, "gosh-theme")
	attrs["data-theme"] = themeModes[props.Mode]
	return validated("Theme", err, box(BoxProps{As: props.As, Attrs: attrs}))
}
