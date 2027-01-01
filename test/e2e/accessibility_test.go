//go:build e2e

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
)

// without loads the components page with Alpine.js blocked.
func without(t *testing.T) playwright.Page {
	t.Helper()
	page := visit(t, "")
	check(t, page.Route("**/alpine.min.js", func(route playwright.Route) {
		route.Fulfill(playwright.RouteFulfillOptions{ContentType: playwright.String("text/javascript"), Body: ""})
	}))
	_, err := page.Reload()
	check(t, err)
	return page
}

// visitFailing loads the components page with the requests to pattern failing.
func visitFailing(t *testing.T, pattern string) playwright.Page {
	t.Helper()
	page := visit(t, "")
	check(t, page.Route(pattern, func(route playwright.Route) {
		route.Fulfill(playwright.RouteFulfillOptions{Status: playwright.Int(500)})
	}))
	return page
}

func TestWithoutAlpine(t *testing.T) {
	page := without(t)
	check(t, expect.Locator(page.Locator("#file-trigger")).ToBeHidden())
	check(t, expect.Locator(page.Locator("#days-all")).ToBeHidden())
	check(t, expect.Locator(page.Locator("#tabs [role=tablist]")).ToBeHidden())
	for _, text := range []string{"Summary panel.", "History panel.", "Billing panel."} {
		check(t, expect.Locator(page.GetByText(text)).ToBeVisible())
	}
}

func TestDismissKeepsTheFocus(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		check(t, button(page, "Close notice").Press("Enter"))
		check(t, expect.Locator(button(page, "Run slowly")).ToBeFocused())
	})
}

func TestPaginationKeepsTheFocus(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		link := page.Locator("#pages-page-6")
		check(t, link.Press("Enter"))
		check(t, expect.Locator(link).ToHaveAttribute("aria-current", "page"))
		check(t, expect.Locator(link).ToBeFocused())
	})
}

func TestComboboxWithoutResults(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		for _, name := range []string{"Country", "City"} {
			input := role(page, "combobox", name)
			status := page.Locator("#" + map[string]string{"Country": "country", "City": "city"}[name] + "-field [role=status]")
			check(t, input.PressSequentially("zz"))
			check(t, expect.Locator(status).ToHaveText("No results"))
			check(t, expect.Locator(role(page, "listbox", name)).ToBeHidden())
			check(t, expect.Locator(input).ToHaveAttribute("aria-expanded", "false"))
			check(t, input.Blur())
			check(t, expect.Locator(status).ToHaveText(""))
		}
	})
}

// Text that chose no option is not sent as an empty value.
func TestComboboxBlocksUnchosenText(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		input := role(page, "combobox", "Country")
		valid := func(want bool) {
			t.Helper()
			got, err := input.Evaluate("element => element.validity.valid", nil)
			check(t, err)
			if got != want {
				t.Errorf("valid = %v, want %v", got, want)
			}
		}
		check(t, input.Fill("can"))
		keys(t, page, "Escape")
		valid(false)
		keys(t, page, "ArrowDown", "ArrowDown", "Enter")
		valid(true)
		check(t, input.Fill("nowhere"))
		check(t, input.Blur())
		valid(true)
	})
}

func TestLazyFailure(t *testing.T) {
	// The browser and HTMX both report the failed request.
	for name, open := range map[string]func(*testing.T, playwright.Page) playwright.Locator{
		"popover": func(t *testing.T, page playwright.Page) playwright.Locator {
			check(t, button(page, "Open lazy popover").Click())
			return page.Locator("#more")
		},
		"tab": func(t *testing.T, page playwright.Page) playwright.Locator {
			check(t, role(page, "tab", "Activity").Click())
			return page.Locator("#tabs-panel-3")
		},
	} {
		t.Run(name, func(t *testing.T) {
			page := visitFailing(t, "**/activity")
			container := open(t, page)
			check(t, expect.Locator(container.GetByRole("alert")).ToHaveText("Could not load."))
			check(t, expect.Locator(container.Locator(".gosh-loading")).ToBeHidden())
		})
	}
}
