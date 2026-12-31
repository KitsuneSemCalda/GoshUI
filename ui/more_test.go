package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestMoreComponents(t *testing.T) {
	assertContains(t, Accordion(AccordionProps{ID: "faq", Items: []AccordionItem{
		{Title: "One", Content: templ.Raw("1"), Open: true}, {Title: "Two", Source: "/two"}}}),
		`<details class="gosh-accordion-item" name="faq" open>`, `x-data="goshLazy"`, `hx-get="/two"`)
	assertContains(t, NumberField(NumberFieldProps{ID: "n", Name: "n", Label: "N", Value: 2, Max: 5}),
		`min="0"`, `max="5"`, `step="1"`, `type="number"`, `value="2"`, `aria-label="Increase"`)
	assertContains(t, SliderField(SliderFieldProps{ID: "s", Name: "s", Label: "S", Value: 30}),
		`type="range"`, `max="100"`, `x-text="value">30</output>`)
	assertContains(t, TagsField(TagsFieldProps{ID: "t", Name: "skill", Label: "Skills", Values: []string{"<go>"}, ValidateURL: "/v"}),
		`<input type="hidden" name="skill" value="&lt;go&gt;">`, `aria-label="Remove &lt;go&gt;"`, `hx-trigger="gosh:change"`)
	assertContains(t, CopyButton(CopyButtonProps{Text: "abc"}), `data-text="abc"`, `x-bind="button"`, "hidden", ">Copy</span>")
	assertContains(t, ConfirmDialog(ConfirmDialogProps{ID: "c", Title: "Delete?", Message: "Sure?",
		Action: templ.Attributes{"hx-delete": "/x"}}),
		`role="alertdialog"`, `aria-describedby="c-message"`, "autofocus", `hx-delete="/x"`, "bg-danger")
	assertContains(t, Skeleton(SkeletonProps{Source: "/s", Lines: 2}), `role="status"`, `hx-trigger="intersect once"`, "w-2/3")
	assertContains(t, Steps(StepsProps{Items: []string{"A", "B"}, Current: 1}),
		`<li class="gosh-step" data-done>`, `aria-current="step"`, "completed")
	assertContains(t, Stat(StatProps{Label: "Users", Value: "7", Source: "/s"}), `<dt class="text-sm text-muted">Users</dt>`, `hx-trigger="every 5s"`)
	assertContains(t, EmptyState(EmptyStateProps{Title: "Nothing"}), `class="gosh-empty"`, "Nothing", "<p>x</p>")
}

func TestInvalidMoreProps(t *testing.T) {
	two := []AccordionItem{{Title: "a", Source: "/a", Open: true}, {Title: "b", Source: "/b", Open: true}}
	for want, component := range map[string]templ.Component{
		"only one item":       Accordion(AccordionProps{ID: "a", Items: two}),
		"Max cannot be below": NumberField(NumberFieldProps{ID: "n", Name: "n", Label: "N", Min: 2, Max: 1}),
		"between Min and Max": SliderField(SliderFieldProps{ID: "s", Name: "s", Label: "S", Value: 101}),
		"cannot hold":         TagsField(TagsFieldProps{ID: "t", Name: "t", Label: "T", Max: 1, Values: []string{"a", "b"}}),
		"cannot be blank":     TagsField(TagsFieldProps{ID: "t", Name: "t", Label: "T", Values: []string{" "}}),
		"Text is required":    CopyButton(CopyButtonProps{}),
		"Action needs":        ConfirmDialog(ConfirmDialogProps{ID: "c", Title: "T", Message: "M"}),
		"Lines cannot":        Skeleton(SkeletonProps{Lines: -1}),
		"Current 3":           Steps(StepsProps{Items: []string{"a"}, Current: 3}),
		"Label and Value":     Stat(StatProps{}),
		"Title is required":   EmptyState(EmptyStateProps{}),
	} {
		var out strings.Builder
		err := component.Render(context.Background(), &out)
		if err == nil || !strings.Contains(err.Error(), want) || out.Len() != 0 {
			t.Errorf("error = %v, output = %q, want error %q", err, out.String(), want)
		}
	}
}
