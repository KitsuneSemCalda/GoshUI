//go:build e2e

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestFieldValidation(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		input := page.GetByLabel("Nickname")
		check(t, input.Fill("ab"))
		check(t, input.Press("Tab"))
		check(t, expect.Locator(page.GetByText("Too short.")).ToBeVisible())
		check(t, expect.Locator(input).ToHaveAttribute("aria-invalid", "true"))
		// HTMX binds the new field only when it settles it.
		_, err := page.WaitForFunction("() => !document.querySelector('.htmx-added, .htmx-settling')", nil)
		check(t, err)
		check(t, input.Fill("abc"))
		check(t, input.Press("Tab"))
		check(t, expect.Locator(page.GetByText("Too short.")).ToHaveCount(0))
	})
}

func TestBrowserBehaviors(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		secret := page.Locator("#secret")
		reveal := button(page, "Reveal secret")
		check(t, expect.Locator(secret).ToHaveAttribute("type", "password"))
		check(t, reveal.Click())
		check(t, expect.Locator(secret).ToHaveAttribute("type", "text"))
		check(t, expect.Locator(reveal).ToHaveAttribute("aria-pressed", "true"))

		check(t, page.GetByLabel("Note").Fill("hello"))
		check(t, expect.Locator(page.Locator("#note-count")).ToHaveText("5/20"))

		document := page.GetByLabel("Document")
		large := []playwright.InputFile{{Name: "a.txt", MimeType: "text/plain", Buffer: []byte("too large")}}
		check(t, document.SetInputFiles(large))
		check(t, expect.Locator(page.GetByText("The file is too large.")).ToBeVisible())
		check(t, expect.Locator(document).ToHaveAttribute("aria-invalid", "true"))
		large[0].Buffer = []byte("ok")
		check(t, document.SetInputFiles(large))
		check(t, expect.Locator(page.GetByText("The file is too large.")).ToBeHidden())

		check(t, button(page, "Close notice").Click())
		check(t, expect.Locator(page.GetByText("A notice.")).ToHaveCount(0))

		check(t, expect.Locator(role(page, "img", "Broken Picture")).ToHaveText("BP"))

		check(t, button(page, "Brief toast").Click())
		check(t, expect.Locator(page.GetByText("Gone soon.")).ToBeVisible())
		check(t, expect.Locator(page.GetByText("Gone soon.")).ToHaveCount(0))
	})
}

func TestIndicatorAndPolling(t *testing.T) {
	page := visit(t, "")
	run := button(page, "Run slowly")
	spinner := run.Locator(".htmx-indicator")

	check(t, expect.Locator(spinner).ToHaveCSS("opacity", "0"))
	check(t, run.Click())
	check(t, expect.Locator(run).ToBeDisabled())
	check(t, expect.Locator(spinner).ToHaveCSS("opacity", "1"))
	check(t, expect.Locator(page.Locator("#slow")).ToHaveText("Fragment loaded."))
	check(t, expect.Locator(run).ToBeEnabled())

	job := page.GetByRole("progressbar", playwright.PageGetByRoleOptions{Name: "Job"})
	check(t, expect.Locator(job).ToHaveAttribute("value", "100"))
}

func TestLazyContent(t *testing.T) {
	text := "Loaded from the server."
	for name, open := range map[string]func(*testing.T, playwright.Page) playwright.Locator{
		"disclosure": func(t *testing.T, page playwright.Page) playwright.Locator {
			summary := page.Locator("summary", playwright.PageLocatorOptions{HasText: "History"})
			check(t, summary.Click())
			return page.Locator("details", playwright.PageLocatorOptions{Has: summary})
		},
		"dialog": func(t *testing.T, page playwright.Page) playwright.Locator {
			check(t, button(page, "Open lazy dialog").Click())
			return page.Locator("#lazy")
		},
		"popover": func(t *testing.T, page playwright.Page) playwright.Locator {
			check(t, button(page, "Open lazy popover").Click())
			return page.Locator("#more")
		},
	} {
		t.Run(name, func(t *testing.T) {
			swapped(t, func(t *testing.T, page playwright.Page) {
				container := open(t, page)
				check(t, expect.Locator(container.GetByText(text)).ToBeVisible())
			})
		})
	}
}
