//go:build e2e

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestSegmentsAndRating(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		list, board := role(page, "radio", "List"), role(page, "radio", "Board")
		check(t, list.Focus())
		keys(t, page, "ArrowRight")
		check(t, expect.Locator(board).ToBeChecked())
		check(t, expect.Locator(board).ToBeFocused())
		segment := page.Locator(".gosh-segment", playwright.PageLocatorOptions{HasText: "Board"})
		check(t, expect.Locator(segment).ToHaveCSS("background-color", "rgb(23, 23, 23)"))
		check(t, expect.Locator(segment).ToHaveCSS("outline-style", "solid"))

		check(t, role(page, "radio", "3 of 5").Click())
		glyphs := page.Locator("#score-field .gosh-star-glyph")
		for i, want := range []string{"\"★\"", "\"★\"", "\"★\"", "\"☆\"", "\"☆\""} {
			got, err := glyphs.Nth(i).Evaluate("e => getComputedStyle(e, '::before').content", nil)
			check(t, err)
			if got != want {
				t.Errorf("star %d = %v, want %s", i+1, got, want)
			}
		}
		check(t, expect.Locator(role(page, "img", "Average: 4 of 5")).ToBeVisible())

		check(t, button(page, "Submit choices").Click())
		check(t, expect.Locator(page.Locator("#chosen")).ToHaveText("Sent: board+3"))
	})
}

func TestPinInput(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		input := page.GetByLabel("One-time code")
		result := page.Locator("#verified")
		check(t, input.PressSequentially("12345"))
		check(t, expect.Locator(result).ToHaveText(""))
		check(t, input.PressSequentially("6"))
		check(t, expect.Locator(result).ToHaveText("Sent: 123456"))
	})
}

// Editing, cancelling and failing all leave the focus on something useful.
func TestEditable(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		edit := button(page, "Edit Home town")
		input := page.GetByLabel("Home town")

		// swap acts and waits for HTMX to finish replacing the element.
		swap := func(act func() error) {
			t.Helper()
			before, err := page.Evaluate("window.settles")
			check(t, err)
			check(t, act())
			_, err = page.WaitForFunction("before => window.settles > before", before)
			check(t, err)
		}
		press := func(key string) func() error {
			return func() error { return page.Keyboard().Press(key) }
		}

		swap(func() error { return edit.Press("Enter") })
		check(t, expect.Locator(input).ToBeFocused())
		check(t, input.Fill("changed"))
		swap(press("Escape"))
		check(t, expect.Locator(edit).ToBeFocused())
		check(t, expect.Locator(page.Locator("#city-name")).ToContainText("Recife"))

		swap(press("Enter"))
		check(t, expect.Locator(input).ToBeFocused())
		check(t, input.Fill("ab"))
		swap(press("Enter"))
		check(t, expect.Locator(page.Locator("#city-name [role=alert]")).ToHaveText("Too short."))
		check(t, expect.Locator(input).ToBeFocused())

		check(t, input.Fill("Olinda"))
		swap(press("Enter"))
		check(t, expect.Locator(page.Locator("#city-name")).ToContainText("Olinda"))
		check(t, expect.Locator(edit).ToBeFocused())
	})
}
