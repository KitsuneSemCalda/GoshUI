package ui

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// Slide is one item of a Carousel.
type Slide struct {
	// Label names the slide, such as "Photo of the office".
	Label   string
	Content templ.Component
	// Source answers with the content, loaded by HTMX when the slide comes into
	// view. Content is then optional and shown meanwhile.
	Source string
}

// CarouselProps configures a Carousel. ID, Label and Slides are required.
type CarouselProps struct {
	ID     string
	Label  string
	Slides []Slide
	// PreviousLabel and NextLabel name the buttons.
	PreviousLabel, NextLabel string
	// Class adds classes.
	Class string
	Attrs templ.Attributes
}

// Carousel shows slides side by side, scrolled with CSS snapping. It never
// moves by itself. Alpine.js adds the buttons.
func Carousel(props CarouselProps) templ.Component {
	errs := []error{checkID(props.ID), checkClass(props.Attrs), checkReserved(props.Attrs, "id", "aria-label", "aria-roledescription", "role", "x-data")}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the carousel"))
	}
	if len(props.Slides) == 0 {
		errs = append(errs, errors.New("Slides is required"))
	}
	for i, slide := range props.Slides {
		if slide.Label == "" || slide.Content == nil && slide.Source == "" {
			errs = append(errs, fmt.Errorf("slide %d needs Label and Content or Source", i))
		}
	}
	attrs := styled(props.Attrs, props.Class, "gosh-carousel")
	attrs["id"] = props.ID
	attrs["role"] = "region"
	attrs["aria-roledescription"] = "carousel"
	attrs["aria-label"] = props.Label
	attrs["x-data"] = "goshCarousel"
	return validated("Carousel", errors.Join(errs...), carousel(props, attrs))
}

func slideAttributes(slide Slide) templ.Attributes {
	attrs := templ.Attributes{"class": "gosh-slide", "role": "group", "aria-roledescription": "slide", "aria-label": slide.Label}
	if slide.Source != "" {
		addReplacement(attrs, slide.Source, "intersect once")
		attrs["hx-swap"] = "innerHTML"
	}
	return attrs
}

// colorPattern matches hexadecimal colors, and nothing that could be more.
var colorPattern = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

// ColorSwatchProps configures a ColorSwatch. Color and Label are required.
type ColorSwatchProps struct {
	// Color is hexadecimal, such as #005fcc.
	Color string
	// Label names the color.
	Label string
	// ShowLabel writes the name beside the sample.
	ShowLabel bool
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// ColorSwatch shows a sample of a color that is data, such as that of a product.
// Colors of the interface come from the theme.
func ColorSwatch(props ColorSwatchProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "role", "aria-label")}
	if !colorPattern.MatchString(props.Color) {
		errs = append(errs, errors.New("Color must be hexadecimal, such as #005fcc"))
	}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the color"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-swatch")
	if !props.ShowLabel {
		attrs["role"] = "img"
		attrs["aria-label"] = props.Label
	}
	return validated("ColorSwatch", errors.Join(errs...), colorSwatch(props, attrs))
}

// ScrollAreaProps configures a ScrollArea. Label is required.
type ScrollAreaProps struct {
	Label string
	// NextURL loads more content when the end comes into view. It answers with
	// the next items and, if there are more, a ScrollMore.
	NextURL string
	// Class adds classes, such as max-h-96 instead of the default max-h-64.
	Class string
	Attrs templ.Attributes
}

// ScrollArea bounds the height of its children and scrolls them, by keyboard
// too.
func ScrollArea(props ScrollAreaProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "role", "aria-label", "tabindex")}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the region"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-scroll-area max-h-64")
	attrs["role"] = "region"
	attrs["aria-label"] = props.Label
	attrs["tabindex"] = "0"
	return validated("ScrollArea", errors.Join(errs...), scrollArea(props.NextURL, attrs))
}

// ScrollMore ends a page of a ScrollArea: HTMX replaces it with the answer of
// source when it comes into view.
func ScrollMore(source string) templ.Component {
	var err error
	if source == "" {
		err = errors.New("source is required")
	}
	attrs := templ.Attributes{"class": "flex justify-center p-2"}
	addReplacement(attrs, source, "intersect once")
	return validated("ScrollMore", err, scrollMore(attrs))
}

// SplitterProps configures a Splitter. ID, Label, Start and End are required.
type SplitterProps struct {
	ID string
	// Label names the handle, such as "Resize the list".
	Label      string
	Start, End templ.Component
	// Size is the share of Start, in percent, from 10 to 90. It defaults to 50.
	Size int
	// Name sends the size with forms.
	Name string
	// SaveURL is posted by HTMX, as Name, when the size changes. Check the value
	// on the server.
	SaveURL string
	// Class adds classes.
	Class string
	Attrs templ.Attributes
}

func (p SplitterProps) size() int {
	if p.Size == 0 {
		return 50
	}
	return p.Size
}

func (p SplitterProps) valueAttributes() templ.Attributes {
	attrs := templ.Attributes{"type": "hidden", "name": p.Name, "value": strconv.Itoa(p.size()), "x-ref": "value"}
	if p.SaveURL != "" {
		attrs["hx-post"] = p.SaveURL
		attrs["hx-trigger"] = "change"
		attrs["hx-swap"] = "none"
	}
	return attrs
}

// Splitter renders two panes with a handle between them, dragged or moved by the
// arrow keys. It needs Alpine.js to resize, and stacks on narrow screens.
func Splitter(props SplitterProps) templ.Component {
	errs := []error{checkID(props.ID), checkClass(props.Attrs), checkReserved(props.Attrs, "id", "x-data", "data-size")}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the handle"))
	}
	if props.Start == nil || props.End == nil {
		errs = append(errs, errors.New("Start and End are required"))
	}
	if size := props.size(); size < 10 || size > 90 {
		errs = append(errs, fmt.Errorf("Size must be between 10 and 90, got %d", size))
	}
	if props.SaveURL != "" && props.Name == "" {
		errs = append(errs, errors.New("SaveURL needs Name"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-splitter")
	attrs["id"] = props.ID
	attrs["x-data"] = "goshSplitter"
	attrs["data-size"] = strconv.Itoa(props.size())
	return validated("Splitter", errors.Join(errs...), splitter(props, attrs))
}
