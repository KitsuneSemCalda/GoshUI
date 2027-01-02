package ui_test

import (
	"context"
	"io"
	"os"

	"github.com/KitsuneSemCalda/GoshUI/ui"
	"github.com/a-h/templ"
)

// render writes component to standard output with the given children. In a
// .templ file, write the children between braces instead.
func render(component templ.Component, children ...templ.Component) {
	ctx := templ.WithChildren(context.Background(), templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for _, child := range children {
			if err := child.Render(templ.ClearChildren(ctx), w); err != nil {
				return err
			}
		}
		return nil
	}))
	if err := component.Render(ctx, os.Stdout); err != nil {
		panic(err)
	}
}

func ExampleBox() {
	render(ui.Box(ui.BoxProps{As: ui.AsNav, Attrs: templ.Attributes{"aria-label": "Main"}}),
		templ.Raw(`<a href="/">Home</a>`))
	// Output:
	// <nav aria-label="Main"><a href="/">Home</a></nav>
}

// A column on small screens that becomes a row from the md breakpoint up.
func ExampleStack() {
	render(ui.Stack(ui.StackProps{Gap: ui.GapSm, Class: "md:flex-row"}),
		templ.Raw("<p>One</p>"), templ.Raw("<p>Two</p>"))
	// Output:
	// <div class="flex flex-col gap-stack-sm md:flex-row"><p>One</p><p>Two</p></div>
}

// An HTMX request that disables the button while it is in flight.
func ExampleButton() {
	render(ui.Button(ui.ButtonProps{
		Variant: ui.Outline,
		Attrs:   templ.Attributes{"hx-post": "/cart", "hx-disabled-elt": "this"},
	}), templ.Raw("Add to cart"))
	// Output:
	// <button class="gosh-button border-border text-foreground hover:bg-surface min-h-control-md px-4 text-sm" hx-disabled-elt="this" hx-post="/cart" type="button">Add to cart</button>
}

// When swapping a Disclosure with HTMX, set Open to keep it expanded.
func ExampleDisclosure() {
	render(ui.Disclosure(ui.DisclosureProps{Open: true}),
		templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			ctx = templ.WithChildren(ctx, templ.Raw("Shipping"))
			return ui.DisclosureSummary(ui.DisclosureSummaryProps{}).Render(ctx, w)
		}),
		templ.Raw("<p>Two business days.</p>"))
	// Output:
	// <details open><summary class="gosh-summary">Shipping</summary><p>Two business days.</p></details>
}

// The server answers with the whole field, which replaces the current one.
func ExampleInputField() {
	render(ui.InputField(ui.InputFieldProps{
		ID:    "email",
		Name:  "email",
		Label: "E-mail",
		Type:  ui.InputEmail,
		Error: "Enter a valid e-mail.",
		Attrs: templ.Attributes{"hx-post": "/email", "hx-target": "#email-field", "hx-swap": "outerHTML"},
	}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="email-field"><label class="gosh-label" for="email">E-mail</label> <input aria-describedby="email-error" aria-invalid="true" class="gosh-input" hx-post="/email" hx-swap="outerHTML" hx-target="#email-field" id="email" name="email" type="email"><p class="gosh-error" id="email-error" role="alert">Enter a valid e-mail.</p></div>
}
