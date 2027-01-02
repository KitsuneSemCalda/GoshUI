//go:build e2e

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestAccordion(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		summary := func(text string) playwright.Locator {
			return page.Locator("summary", playwright.PageLocatorOptions{HasText: text})
		}
		check(t, summary("First question").Click())
		check(t, expect.Locator(page.GetByText("First answer.")).ToBeVisible())
		check(t, summary("Second question").Press("Enter"))
		check(t, expect.Locator(page.Locator("#faq").GetByText("Loaded from the server.")).ToBeVisible())
		// Only one section stays open.
		check(t, expect.Locator(page.GetByText("First answer.")).ToBeHidden())
	})
}

func TestNumberAndSlider(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		seats := page.GetByLabel("Seats")
		for range 4 {
			check(t, button(page, "Increase").Click())
		}
		check(t, expect.Locator(seats).ToHaveValue("3"))
		check(t, button(page, "Decrease").Click())
		check(t, expect.Locator(seats).ToHaveValue("2"))

		volume := page.GetByLabel("Volume")
		check(t, volume.Press("ArrowRight"))
		check(t, expect.Locator(page.Locator("output[for=volume]")).ToHaveText("51"))
	})
}

func TestTags(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		input := page.GetByLabel("Skills")
		sent := page.Locator("#sent")
		check(t, input.Fill("HTMX"))
		check(t, input.Press("Enter"))
		check(t, input.Fill("go"))
		check(t, input.Press(",")) // Already there.
		check(t, input.Fill("Alpine"))
		check(t, input.Press("Enter"))
		check(t, input.Fill("Fourth"))
		check(t, input.Press("Enter")) // Over the limit.
		check(t, input.Fill(""))
		check(t, button(page, "Remove HTMX").Click())
		check(t, expect.Locator(input).ToBeFocused())
		check(t, button(page, "Submit skills").Click())
		check(t, expect.Locator(sent).ToHaveText("Sent: Go+Alpine"))

		check(t, input.Press("Backspace"))
		check(t, button(page, "Submit skills").Click())
		check(t, expect.Locator(sent).ToHaveText("Sent: Go"))
	})
}

func TestCopy(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		// The real clipboard needs permissions that differ between browsers.
		_, err := page.Evaluate("() => navigator.clipboard.writeText = async text => window.copied = text")
		check(t, err)
		check(t, button(page, "Copy code").Click())
		check(t, expect.Locator(button(page, "Copied")).ToBeVisible())
		copied, err := page.Evaluate("window.copied")
		check(t, err)
		if copied != "secret code" {
			t.Errorf("copied = %v", copied)
		}
		check(t, expect.Locator(button(page, "Copy code")).ToBeVisible())
	})
}

func TestConfirmDialog(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		dialog := role(page, "alertdialog", "Erase?")
		check(t, button(page, "Erase data").Click())
		check(t, expect.Locator(dialog.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Cancel"})).ToBeFocused())
		keys(t, page, "Enter")
		check(t, expect.Locator(dialog).ToBeHidden())
		check(t, expect.Locator(page.Locator("#erased")).ToHaveText(""))

		check(t, button(page, "Erase data").Click())
		check(t, button(page, "Yes, erase").Click())
		check(t, expect.Locator(dialog).ToBeHidden())
		check(t, expect.Locator(page.Locator("#erased")).ToHaveText("Fragment loaded."))
	})
}

func TestSkeleton(t *testing.T) {
	page := visit(t, "")
	skeleton := page.Locator(".gosh-skeleton")
	check(t, skeleton.First().ScrollIntoViewIfNeeded())
	check(t, expect.Locator(skeleton).ToHaveCount(0))
}
