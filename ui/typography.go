package ui

import (
	"errors"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// styled returns attrs with base, the class attribute and extra merged.
func styled(attrs templ.Attributes, extra string, base ...string) templ.Attributes {
	own, _ := attrs["class"].(string)
	out := BoxProps{Attrs: attrs}.attributes()
	if merged := class.Merge(append(base, own, extra)...); merged != "" {
		out["class"] = merged
	}
	return out
}

// HeadingLevel is the rank of a Heading. The zero value is H2.
type HeadingLevel int

// Heading levels.
const (
	H2 HeadingLevel = iota
	H1
	H3
	H4
)

var headingSizes = map[HeadingLevel]string{
	H1: "text-2xl", H2: "text-xl", H3: "text-lg", H4: "text-base",
}

// HeadingProps configures a Heading.
type HeadingProps struct {
	Level HeadingLevel
	// Style replaces the size of the Level with that of a role of text.
	Style TextStyle
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

func (p HeadingProps) attributes() templ.Attributes {
	size := headingSizes[p.Level]
	if p.Style != TextStyleNone {
		size = textStyles[p.Style]
	}
	return styled(p.Attrs, p.Class, "gosh-heading", size)
}

// Heading renders h1 to h4. Choose the level by the page outline and change the
// size with Class.
func Heading(props HeadingProps) templ.Component {
	err := errors.Join(
		checkKnown("level", props.Level, headingSizes),
		checkKnown("style", props.Style, textStyles),
		checkClass(props.Attrs),
	)
	return validated("Heading", err, heading(props))
}

// TextElement is the element a Text renders. The zero value is TextP.
type TextElement int

// Text elements.
const (
	TextP TextElement = iota
	TextSpan
	TextDiv
)

// TextSize is the size of a Text. The zero value is TextBase.
type TextSize int

// Text sizes.
const (
	TextBase TextSize = iota
	TextSm
	TextLg
)

// Tone is the color of a Text. The zero value is ToneDefault.
type Tone int

// Text tones.
const (
	ToneDefault Tone = iota
	ToneMuted
	ToneDanger
	ToneSuccess
)

var (
	textElements = map[TextElement]bool{TextP: true, TextSpan: true, TextDiv: true}
	textSizes    = map[TextSize]string{TextBase: "text-base", TextSm: "text-sm", TextLg: "text-lg"}
	tones        = map[Tone]string{
		ToneDefault: "text-foreground", ToneMuted: "text-muted",
		ToneDanger: "text-danger", ToneSuccess: "text-success",
	}
)

// TextProps configures a Text.
type TextProps struct {
	As   TextElement
	Size TextSize
	Tone Tone
	// Style sets the size, weight and line height of a role of text. It cannot
	// be used with Size.
	Style TextStyle
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

func (p TextProps) attributes() templ.Attributes {
	size := textSizes[p.Size]
	if p.Style != TextStyleNone {
		size = textStyles[p.Style]
	}
	return styled(p.Attrs, p.Class, size, tones[p.Tone])
}

// Text renders a paragraph or inline text.
func Text(props TextProps) templ.Component {
	err := errors.Join(
		checkKnown("element", props.As, textElements),
		checkKnown("size", props.Size, textSizes),
		checkKnown("tone", props.Tone, tones),
		checkKnown("style", props.Style, textStyles),
		checkTextStyle(props),
		checkClass(props.Attrs),
	)
	return validated("Text", err, text(props))
}

// LinkProps configures a Link. Href is required.
type LinkProps struct {
	// Href is sanitized: unsafe schemes such as javascript: are replaced.
	Href string
	// External allows an address on another site, and adds
	// rel="noopener noreferrer". Without it such an address is rejected.
	External bool
	// Current marks the link to the page being shown.
	Current bool
	// Palette colors the link.
	Palette Palette
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds HTML attributes, such as hx-*, target and rel.
	Attrs templ.Attributes
}

func (p LinkProps) validate() error {
	errs := []error{checkClass(p.Attrs), checkReserved(p.Attrs, "href", "aria-current"), checkExternal(p.Href, p.External)}
	if p.External {
		errs = append(errs, checkReserved(p.Attrs, "rel"))
	}
	if strings.TrimSpace(p.Href) == "" {
		errs = append(errs, errors.New("Href is required"))
	}
	return errors.Join(errs...)
}

func (p LinkProps) attributes(base ...string) templ.Attributes {
	attrs := styled(p.Attrs, p.Class, base...)
	if p.Current {
		attrs["aria-current"] = "page"
	}
	if p.External {
		attrs["rel"] = externalRel
	}
	return attrs
}

// Link renders an underlined anchor.
func Link(props LinkProps) templ.Component {
	err := errors.Join(props.validate(), checkKnown("palette", props.Palette, palettes))
	return validated("Link", err, link(props.Href, props.attributes("gosh-link underline", linkPalettes[props.Palette])))
}

// ButtonLink renders an anchor that looks like a Button, for navigation.
func ButtonLink(props LinkProps, variant ButtonVariant, size ButtonSize) templ.Component {
	err := errors.Join(
		props.validate(),
		checkColors(variant, props.Palette),
		checkKnown("size", size, buttonSizes),
	)
	attrs := props.attributes("gosh-button", buttonColors(variant, props.Palette), buttonSizes[size])
	return validated("ButtonLink", err, link(props.Href, attrs))
}
