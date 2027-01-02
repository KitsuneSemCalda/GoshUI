package ui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// Layout and media: centering, wrapping, fixed ratios, pictures and content for
// screen readers only.

// CenterProps configures a Center.
type CenterProps struct {
	As Element
	// Inline takes only the width of the children.
	Inline bool
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Center puts its children in the middle, one below the other. It is as tall as
// they are, so give it a height, such as min-h-screen, to center vertically.
func Center(props CenterProps) templ.Component {
	err := errors.Join(checkKnown("element", props.As, elements), checkClass(props.Attrs))
	display := "flex"
	if props.Inline {
		display = "inline-flex"
	}
	attrs := styled(props.Attrs, props.Class, display, "flex-col items-center justify-center")
	return validated("Center", err, box(BoxProps{As: props.As, Attrs: attrs}))
}

// WrapProps configures a Wrap.
type WrapProps struct {
	As      Element
	Gap     Gap
	Align   Align
	Justify Justify
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Wrap lays out its children in a row that continues on the next line when full.
// For a row that does not wrap, use Stack.
func Wrap(props WrapProps) templ.Component {
	err := errors.Join(
		checkKnown("element", props.As, elements),
		checkKnown("gap", props.Gap, gapClasses),
		checkKnown("align", props.Align, alignClasses),
		checkKnown("justify", props.Justify, justifyClasses),
		checkClass(props.Attrs),
	)
	attrs := styled(props.Attrs, props.Class, "flex flex-wrap",
		gapClasses[props.Gap], alignClasses[props.Align], justifyClasses[props.Justify])
	return validated("Wrap", err, box(BoxProps{As: props.As, Attrs: attrs}))
}

// Ratio is the width of an AspectRatio over its height. The zero value is
// RatioVideo.
type Ratio int

// Aspect ratios.
const (
	// RatioVideo is 16 by 9.
	RatioVideo Ratio = iota
	RatioSquare
	// RatioPhoto is 4 by 3.
	RatioPhoto
	// RatioPortrait is 3 by 4.
	RatioPortrait
	// RatioWide is 21 by 9.
	RatioWide
)

var ratioClasses = map[Ratio]string{
	RatioVideo:    "aspect-video",
	RatioSquare:   "aspect-square",
	RatioPhoto:    "aspect-4/3",
	RatioPortrait: "aspect-3/4",
	RatioWide:     "aspect-21/9",
}

// AspectRatioProps configures an AspectRatio.
type AspectRatioProps struct {
	Ratio Ratio
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// AspectRatio keeps a shape while its width changes. Its child, such as an
// Image or a video, fills it.
func AspectRatio(props AspectRatioProps) templ.Component {
	err := errors.Join(checkKnown("ratio", props.Ratio, ratioClasses), checkClass(props.Attrs))
	attrs := styled(props.Attrs, props.Class, "gosh-aspect", ratioClasses[props.Ratio])
	return validated("AspectRatio", err, box(BoxProps{Attrs: attrs}))
}

// ImageFit is how a picture fills a box of another shape. The zero value is
// FitCover.
type ImageFit int

// Image fits.
const (
	// FitCover fills the box and cuts what is left over.
	FitCover ImageFit = iota
	// FitContain shows the whole picture.
	FitContain
)

var fitClasses = map[ImageFit]string{FitCover: "object-cover", FitContain: "object-contain"}

// ImageProps configures an Image. Src is required, and either Alt or
// Decorative.
type ImageProps struct {
	Src string
	// Alt says what the picture shows.
	Alt string
	// Decorative marks a picture that says nothing, which screen readers skip.
	Decorative bool
	// Width and Height are the size of the picture in pixels. Give both to keep
	// the page from moving when it loads.
	Width, Height int
	Fit           ImageFit
	// Eager loads the picture at once, for one seen without scrolling. By
	// default it loads when it comes near.
	Eager bool
	// Fallback is a picture shown if Src fails to load. It needs theme.Script.
	Fallback string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Image renders a native img that never grows wider than its container.
func Image(props ImageProps) templ.Component {
	errs := []error{
		checkKnown("fit", props.Fit, fitClasses), checkClass(props.Attrs),
		checkReserved(props.Attrs, "src", "srcset", "alt", "width", "height", "loading", "decoding"),
	}
	if strings.TrimSpace(props.Src) == "" {
		errs = append(errs, errors.New("Src is required"))
	}
	if described := strings.TrimSpace(props.Alt) != ""; described == props.Decorative {
		errs = append(errs, errors.New("set either Alt or Decorative"))
	}
	if props.Width < 0 || props.Height < 0 || (props.Width == 0) != (props.Height == 0) {
		errs = append(errs, fmt.Errorf("Width and Height go together, got %d and %d", props.Width, props.Height))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-image", fitClasses[props.Fit])
	attrs["alt"] = props.Alt
	attrs["decoding"] = "async"
	if !props.Eager {
		attrs["loading"] = "lazy"
	}
	if props.Width > 0 {
		attrs["width"] = strconv.Itoa(props.Width)
		attrs["height"] = strconv.Itoa(props.Height)
	}
	if props.Fallback != "" {
		errs = append(errs, checkReserved(props.Attrs, "x-data", "x-bind", "data-fallback"))
		attrs["x-data"] = "goshImage"
		attrs["x-bind"] = "image"
		attrs["data-fallback"] = string(templ.URL(props.Fallback))
	}
	return validated("Image", errors.Join(errs...), image(props.Src, attrs))
}

// VisuallyHidden renders text for screen readers only.
func VisuallyHidden(props SlotProps) templ.Component {
	return validated("VisuallyHidden", checkClass(props.Attrs), visuallyHidden(styled(props.Attrs, props.Class, "sr-only")))
}
