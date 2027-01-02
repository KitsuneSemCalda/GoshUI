package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ"
)

// StatusDotProps configures a StatusDot. Label is required.
type StatusDotProps struct {
	// Status colors the dot.
	Status Status
	// Label says the state, since color alone does not.
	Label string
	// Source is a URL that answers with the current StatusDot.
	Source string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// StatusDot renders a colored dot next to the name of a state. With Source,
// HTMX replaces it with the answer every five seconds; answer without Source to
// stop.
func StatusDot(props StatusDotProps) templ.Component {
	errs := []error{checkKnown("status", props.Status, statusClasses), checkClass(props.Attrs)}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to say the state"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-status")
	if props.Source != "" {
		errs = append(errs, checkReserved(props.Attrs, replacingAttributes...))
		addReplacement(attrs, props.Source, "every 5s")
	}
	return validated("StatusDot", errors.Join(errs...), statusDot(attrs, statusClasses[props.Status], props.Label))
}

// ProgressCircleProps configures a ProgressCircle. Label is required.
type ProgressCircleProps struct {
	Label string
	// Value goes from 0 to Max, which defaults to 100.
	Value, Max int
	// ShowValue writes the percentage inside the circle.
	ShowValue bool
	// Source is a URL that answers with the current ProgressCircle.
	Source string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
	// Palette colors it instead of the primary color.
	Palette Palette
}

// ProgressCircle draws a native progress bar as a ring. With Source, HTMX
// replaces it with the answer every two seconds; answer without Source to stop.
func ProgressCircle(props ProgressCircleProps) templ.Component {
	maximum := props.Max
	if maximum == 0 {
		maximum = 100
	}
	errs := []error{checkKnown("palette", props.Palette, palettes), checkClass(props.Attrs)}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the progress bar"))
	}
	percent := 0
	if maximum < 0 || props.Value < 0 || props.Value > maximum {
		errs = append(errs, fmt.Errorf("Value must be between 0 and Max, got %d of %d", props.Value, maximum))
	} else {
		percent = int(float64(props.Value) / float64(maximum) * 100)
	}
	attrs := styled(props.Attrs, props.Class, "gosh-progress-circle", accentClasses[props.Palette])
	if props.Source != "" {
		errs = append(errs, checkReserved(props.Attrs, replacingAttributes...))
		addReplacement(attrs, props.Source, "every 2s")
	}
	view := progressCircle(attrs, props, fmt.Sprint(maximum), percent)
	return validated("ProgressCircle", errors.Join(errs...), view)
}

// BlockquoteProps configures a Blockquote.
type BlockquoteProps struct {
	// Cite names who or what is quoted, below the quote.
	Cite string
	// Href is the address of the source. It needs Cite, which links to it.
	Href string
	// External allows an address on another site.
	External bool
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds attributes to the figure.
	Attrs templ.Attributes
}

// Blockquote renders a quotation and, below it, where it comes from.
func Blockquote(props BlockquoteProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkExternal(props.Href, props.External)}
	if props.Href != "" && strings.TrimSpace(props.Cite) == "" {
		errs = append(errs, errors.New("Cite is required to name the link to Href"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-quote")
	return validated("Blockquote", errors.Join(errs...), blockquote(attrs, props))
}

// HighlightProps configures a Highlight.
type HighlightProps struct {
	// Text is shown whole.
	Text string
	// Query lists what to mark in Text, ignoring case. Blank ones are skipped.
	Query []string
}

// Highlight renders Text with the parts that match Query in mark elements, such
// as the terms of a search in its results.
func Highlight(props HighlightProps) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		var out strings.Builder
		text, plain := props.Text, 0
		for at := 0; at < len(text); {
			length := longestMatch(text[at:], props.Query)
			if length == 0 {
				_, size := utf8.DecodeRuneInString(text[at:])
				at += size
				continue
			}
			out.WriteString(templ.EscapeString(text[plain:at]))
			out.WriteString(`<mark class="gosh-mark">` + templ.EscapeString(text[at:at+length]) + `</mark>`)
			at += length
			plain = at
		}
		out.WriteString(templ.EscapeString(text[plain:]))
		_, err := io.WriteString(w, out.String())
		return err
	})
}

// longestMatch is the number of bytes at the start of text taken by the longest
// of queries, ignoring case, or zero.
func longestMatch(text string, queries []string) int {
	longest := 0
	for _, query := range queries {
		if strings.TrimSpace(query) == "" {
			continue
		}
		// Cases of a letter may differ in bytes, so count runes.
		end := 0
		for range utf8.RuneCountInString(query) {
			_, size := utf8.DecodeRuneInString(text[end:])
			end += size
		}
		if end > longest && strings.EqualFold(text[:end], query) {
			longest = end
		}
	}
	return longest
}
