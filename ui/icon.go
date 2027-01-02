package ui

import (
	"errors"
	"strings"

	"github.com/a-h/templ"
)

// IconProps configures an Icon. Its zero value is a medium decorative icon.
type IconProps struct {
	// Label names the icon for screen readers. Without it the icon is
	// decorative and hidden from them.
	Label string
	// ViewBox is the coordinate system of the drawing. It defaults to
	// "0 0 24 24".
	ViewBox string
	// Size is that of the icon.
	Size Size
	// Class adds classes, such as a color with text-success.
	Class string
	// Attrs adds attributes to the svg, such as fill and stroke. The fill
	// defaults to currentColor.
	Attrs templ.Attributes
}

var iconGlyphSizes = map[Size]string{SizeMd: "size-5", SizeSm: "size-4", SizeLg: "size-6"}

// Icon draws the children, which are SVG shapes of the application, in the
// color of the text. GoshUI ships no icon set.
func Icon(props IconProps) templ.Component {
	if err := checkKnown("size", props.Size, iconGlyphSizes); err != nil {
		return validated("Icon", err, nil)
	}
	err := errors.Join(
		checkClass(props.Attrs),
		checkReserved(props.Attrs, "viewbox", "role", "aria-label", "aria-hidden", "focusable"),
	)
	attrs := styled(props.Attrs, props.Class, "gosh-glyph", iconGlyphSizes[props.Size])
	if !hasAttribute(props.Attrs, "fill") {
		attrs["fill"] = "currentColor"
	}
	if strings.TrimSpace(props.Label) == "" {
		attrs["aria-hidden"] = "true"
	} else {
		attrs["role"] = "img"
		attrs["aria-label"] = props.Label
	}
	return validated("Icon", err, icon(orDefault(props.ViewBox, "0 0 24 24"), attrs))
}

// hasAttribute reports whether attrs sets name, ignoring case as HTML does.
func hasAttribute(attrs templ.Attributes, name string) bool {
	for attribute := range attrs {
		if strings.EqualFold(attribute, name) {
			return true
		}
	}
	return false
}
