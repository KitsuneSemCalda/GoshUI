//go:build e2e

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestSelectAll(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		all, monday := page.GetByLabel("Every day"), page.GetByLabel("Monday")
		check(t, monday.Check())
		check(t, expect.Locator(all).ToHaveJSProperty("indeterminate", true))
		check(t, all.Press("Space"))
		check(t, expect.Locator(page.GetByLabel("Tuesday")).ToBeChecked())
		check(t, expect.Locator(page.GetByLabel("Sunday")).Not().ToBeChecked())
		check(t, button(page, "Submit picks").Click())
		check(t, expect.Locator(page.Locator("#picked")).ToHaveText("Sent: mon,tue||free"))
		check(t, all.Uncheck())
		check(t, expect.Locator(monday).Not().ToBeChecked())
	})
}

func TestChoiceCards(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		backup := role(page, "checkbox", "Backup")
		audit := role(page, "checkbox", "Audit log")
		sso := role(page, "checkbox", "Single sign-on")
		// The whole card is the target.
		check(t, page.GetByText("Daily copies.").Click())
		check(t, expect.Locator(backup).ToBeChecked())
		check(t, audit.Press("Space"))
		check(t, expect.Locator(sso).ToBeDisabled())
		check(t, audit.Uncheck())
		check(t, expect.Locator(sso).ToBeEnabled())

		free := role(page, "radio", "Free")
		check(t, free.Press("ArrowDown"))
		check(t, expect.Locator(role(page, "radio", "Team")).ToBeChecked())
		check(t, button(page, "Submit picks").Click())
		check(t, expect.Locator(page.Locator("#picked")).ToHaveText("Sent: |backup|team"))
	})
}

func TestCheckboxValidation(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		jazz, samba := page.GetByLabel("Jazz"), page.GetByLabel("Samba")
		check(t, jazz.Press("Space"))
		check(t, expect.Locator(page.Locator("#genres-error")).ToHaveText("Choose both."))
		check(t, expect.Locator(jazz).ToBeFocused())
		// HTMX binds the new group only when it settles it.
		_, err := page.WaitForFunction("() => !document.querySelector('#genres-field.htmx-added, #genres-field.htmx-settling')", nil)
		check(t, err)
		check(t, samba.Check())
		check(t, expect.Locator(page.Locator("#genres-error")).ToHaveCount(0))
		check(t, expect.Locator(jazz).ToBeChecked())
	})
}

func TestIndicators(t *testing.T) {
	page := visit(t, "")
	ring := page.Locator(".gosh-progress-circle")
	check(t, ring.ScrollIntoViewIfNeeded())
	check(t, expect.Locator(ring).ToContainText("100%"))
	check(t, expect.Locator(page.GetByRole("progressbar", playwright.PageGetByRoleOptions{Name: "Sync"})).ToHaveAttribute("value", "100"))
	check(t, expect.Locator(page.Locator(".gosh-status")).ToHaveText("Online", playwright.LocatorAssertionsToHaveTextOptions{Timeout: playwright.Float(8000)}))
	check(t, expect.Locator(page.Locator("mark").Filter(playwright.LocatorFilterOptions{HasText: "Rio"})).ToHaveText("Rio"))
}
