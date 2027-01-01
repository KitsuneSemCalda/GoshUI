package ui_test

import (
	"github.com/KitsuneSemCalda/GoshUI/ui"
	"github.com/a-h/templ"
)

func ExampleFieldset() {
	render(ui.Fieldset(ui.FieldsetProps{ID: "address", Label: "Address"}), templ.Raw("..."))
	// Output:
	// <fieldset class="flex flex-col gosh-fieldset gap-stack-md" id="address-field"><legend class="gosh-label">Address</legend>...</fieldset>
}

func ExampleCheckboxGroup() {
	render(ui.CheckboxGroup(ui.CheckboxGroupProps{
		ID: "notify", Name: "notify", Label: "Notify by",
		Options: []ui.Option{{Value: "mail", Label: "E-mail"}},
	}))
	// Output:
	// <fieldset class="flex flex-col gap-stack-xs gosh-fieldset" id="notify-field"><legend class="gosh-label">Notify by</legend> <div class="gosh-choice"><input class="gosh-check" id="notify-0" name="notify" type="checkbox" value="mail"> <label for="notify-0">E-mail</label></div></fieldset>
}

func ExampleCheckboxCards() {
	render(ui.CheckboxCards(ui.CheckboxGroupProps{
		ID: "addons", Name: "addon", Label: "Add-ons",
		Options: []ui.Option{{Value: "backup", Label: "Backup", Description: "Daily copies."}},
	}))
	// Output:
	// <fieldset class="flex flex-col gap-stack-xs gosh-fieldset" id="addons-field"><legend class="gosh-label">Add-ons</legend> <div class="gosh-cards"><label class="gosh-choice-card" for="addons-0"><input aria-describedby="addons-0-description" aria-labelledby="addons-0-label" class="gosh-check" id="addons-0" name="addon" type="checkbox" value="backup"> <span class="flex min-w-0 flex-col"><span class="font-medium" id="addons-0-label">Backup</span> <span class="gosh-help text-muted" id="addons-0-description">Daily copies.</span></span></label></div></fieldset>
}

func ExampleRadioCards() {
	render(ui.RadioCards(ui.RadioGroupProps{
		ID: "plan", Name: "plan", Label: "Plan",
		Options: []ui.Option{{Value: "free", Label: "Free", Description: "One user."}},
	}))
	// Output:
	// <fieldset class="flex flex-col gap-stack-xs" id="plan-field"><legend class="gosh-label">Plan</legend><div class="gosh-cards"><label class="gosh-choice-card" for="plan-0"><input aria-describedby="plan-0-description" aria-labelledby="plan-0-label" class="gosh-check" id="plan-0" name="plan" type="radio" value="free"> <span class="flex min-w-0 flex-col"><span class="font-medium" id="plan-0-label">Free</span> <span class="gosh-help text-muted" id="plan-0-description">One user.</span></span></label></div></fieldset>
}

func ExampleStatusDot() {
	render(ui.StatusDot(ui.StatusDotProps{Status: ui.StatusSuccess, Label: "Online"}))
	// Output:
	// <span class="gosh-status"><span class="gosh-status-dot border-success text-success" aria-hidden="true"></span> <span>Online</span></span>
}

func ExampleProgressCircle() {
	render(ui.ProgressCircle(ui.ProgressCircleProps{Label: "Upload", Value: 40}))
	// Output:
	// <span class="gosh-progress-circle"><progress class="sr-only" aria-label="Upload" value="40" max="100"></progress> <svg viewBox="0 0 36 36" aria-hidden="true" focusable="false"><circle class="gosh-ring-track" cx="18" cy="18" r="16"></circle> <circle class="gosh-ring-value" cx="18" cy="18" r="16" pathLength="100" stroke-dasharray="40 100" transform="rotate(-90 18 18)"></circle></svg> </span>
}

func ExampleBlockquote() {
	render(ui.Blockquote(ui.BlockquoteProps{Cite: "Ana"}), templ.Raw("Keep it simple."))
	// Output:
	// <figure class="gosh-quote"><blockquote>Keep it simple.</blockquote><figcaption class="text-sm text-muted">&mdash; <cite>Ana</cite></figcaption></figure>
}

func ExampleHighlight() {
	render(ui.Highlight(ui.HighlightProps{Text: "Rio de Janeiro", Query: []string{"rio"}}))
	// Output:
	// <mark class="gosh-mark">Rio</mark> de Janeiro
}
