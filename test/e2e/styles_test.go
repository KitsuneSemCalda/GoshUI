//go:build e2e

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
)

// sentBy returns what the form would send under name.
func sentBy(t *testing.T, page playwright.Page, form, name string) string {
	t.Helper()
	value, err := page.Evaluate("([form, name]) => new FormData(document.getElementById(form)).getAll(name).join('/')", []string{form, name})
	check(t, err)
	return value.(string)
}

// level finds a select of a cascade by role, which skips the hidden ones.
func level(page playwright.Page, label string) playwright.Locator {
	return page.GetByRole("combobox", playwright.PageGetByRoleOptions{Name: label, Exact: playwright.Bool(true)})
}

func choose(t *testing.T, page playwright.Page, label, value string) {
	t.Helper()
	_, err := level(page, label).SelectOption(playwright.SelectOptionValues{Values: &[]string{value}})
	check(t, err)
}

func TestThemeScopeAndSurfaces(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		// The scope is dark while the page stays light.
		check(t, expect.Locator(page.Locator("#night")).ToHaveCSS("background-color", "rgb(18, 18, 18)"))
		check(t, expect.Locator(page.Locator("#night-panel")).ToHaveCSS("background-color", "rgb(38, 38, 38)"))
		check(t, expect.Locator(button(page, "Clock in")).ToHaveCSS("background-color", "rgb(245, 245, 245)"))
		check(t, expect.Locator(page.Locator("body")).Not().ToHaveCSS("background-color", "rgb(18, 18, 18)"))
		check(t, expect.Locator(page.GetByText("Night shift")).ToHaveCSS("text-transform", "uppercase"))
		check(t, expect.Locator(page.Locator("#ticked")).ToHaveCSS("background-color", "rgb(245, 245, 245)"))
		check(t, expect.Locator(page.Locator("#unpicked")).ToHaveCSS("border-radius", "50%"))
	})
}

func TestCascadeSelect(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		state := level(page, "Origin state")
		city := level(page, "Origin city")
		check(t, expect.Locator(state).ToBeHidden())

		choose(t, page, "Origin country", "br")
		check(t, expect.Locator(state).ToBeVisible())
		check(t, expect.Locator(city).ToBeHidden())
		choose(t, page, "Origin state", "pe")
		choose(t, page, "Origin city", "recife")
		if got := sentBy(t, page, "places-form", "origin"); got != "br/pe/recife" {
			t.Errorf("sent %q", got)
		}

		// Changing a level above drops what was below it.
		choose(t, page, "Origin country", "pt")
		check(t, expect.Locator(city).ToBeHidden())
		if got := sentBy(t, page, "places-form", "origin"); got != "pt/" {
			t.Errorf("sent %q", got)
		}

		check(t, button(page, "Reset places").Click())
		check(t, expect.Locator(state).ToBeHidden())
		if got := sentBy(t, page, "places-form", "origin"); got != "" {
			t.Errorf("sent %q after reset", got)
		}
	})
}

func TestCascadeSelectWithSource(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		country := level(page, "Destination country")
		state := level(page, "Destination state")
		_, err := page.Evaluate("() => { window.settles = 0 }")
		check(t, err)
		check(t, expect.Locator(state).ToHaveCount(0))

		check(t, country.Focus())
		choose(t, page, "Destination country", "br")
		settled(t, page, 1)
		// The swap keeps the focus on the select that changed.
		check(t, expect.Locator(country).ToBeFocused())
		choose(t, page, "Destination state", "ba")
		settled(t, page, 2)
		choose(t, page, "Destination city", "salvador")
		settled(t, page, 3)
		if got := sentBy(t, page, "places-form", "destination"); got != "br/ba/salvador" {
			t.Errorf("sent %q", got)
		}

		choose(t, page, "Destination country", "pt")
		settled(t, page, 4)
		check(t, expect.Locator(state).ToHaveValue(""))
		check(t, expect.Locator(level(page, "Destination city")).ToHaveCount(0))
	})
}
