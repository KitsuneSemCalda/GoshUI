//go:build e2e

package e2e

import (
	"strings"
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestCalendar(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		calendar := page.Locator("#due-field")
		day := func(name string) playwright.Locator {
			return calendar.GetByRole("radio", playwright.LocatorGetByRoleOptions{Name: name, Exact: playwright.Bool(true)})
		}
		check(t, calendar.Locator(".gosh-day", playwright.LocatorLocatorOptions{HasText: "6"}).First().Click())
		check(t, expect.Locator(day("6 January 2027")).ToBeChecked())
		check(t, page.Keyboard().Press("ArrowDown"))
		check(t, expect.Locator(day("13 January 2027")).ToBeFocused())
		check(t, expect.Locator(day("13 January 2027")).ToBeChecked())
		check(t, page.Keyboard().Press("ArrowLeft"))
		check(t, page.Keyboard().Press("ArrowUp"))
		check(t, expect.Locator(day("5 January 2027")).ToBeChecked())

		next := calendar.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Next month"})
		check(t, next.Press("Enter"))
		check(t, expect.Locator(calendar).ToContainText("February 2027"))
		check(t, expect.Locator(next).ToBeFocused())
		// The day chosen in January is still sent.
		check(t, button(page, "Submit dates").Click())
		check(t, expect.Locator(page.Locator("#due-out")).ToHaveText("Sent: 2027-01-05|2027-01-05|"))
		check(t, calendar.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Previous month"}).Click())
		check(t, expect.Locator(day("5 January 2027")).ToBeChecked())
	})
}

func TestDatePicker(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		input := page.Locator("#birth")
		popover := page.Locator("#birth-popover")
		open := button(page, "Open calendar")
		day := func(name string) playwright.Locator {
			return popover.GetByRole("radio", playwright.LocatorGetByRoleOptions{Name: name, Exact: playwright.Bool(true)})
		}
		check(t, open.Click())
		check(t, expect.Locator(day("5 January 2027")).ToBeChecked())
		// Arrows move without closing; Enter chooses.
		check(t, day("5 January 2027").Press("ArrowDown"))
		check(t, expect.Locator(popover).ToBeVisible())
		check(t, page.Keyboard().Press("Enter"))
		check(t, expect.Locator(popover).ToBeHidden())
		check(t, expect.Locator(input).ToHaveValue("2027-01-12"))
		check(t, expect.Locator(input).ToBeFocused())

		check(t, open.Click())
		check(t, popover.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Next month"}).Click())
		check(t, expect.Locator(popover).ToContainText("February 2027"))
		check(t, popover.Locator(".gosh-day", playwright.LocatorLocatorOptions{HasText: "9"}).First().Click())
		check(t, expect.Locator(input).ToHaveValue("2027-02-09"))
	})
}

func TestListboxAndTree(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		_, err := page.GetByLabel("Squads").SelectOption(playwright.SelectOptionValues{Values: &[]string{"core", "ops"}})
		check(t, err)
		check(t, expect.Locator(page.GetByText("2 squads chosen")).ToBeVisible())

		tree := page.Locator(".gosh-tree")
		sources := tree.Locator("summary", playwright.LocatorLocatorOptions{HasText: "sources"})
		check(t, sources.Press("ArrowRight"))
		check(t, expect.Locator(page.GetByText("license")).ToBeVisible())
		check(t, page.Keyboard().Press("ArrowDown"))
		check(t, expect.Locator(page.GetByRole("link", playwright.PageGetByRoleOptions{Name: "main file"})).ToBeFocused())
		check(t, page.Keyboard().Press("ArrowLeft"))
		check(t, expect.Locator(sources).ToBeFocused())
		check(t, page.Keyboard().Press("ArrowLeft"))
		check(t, expect.Locator(page.GetByText("license")).ToBeHidden())

		check(t, tree.Locator("summary", playwright.LocatorLocatorOptions{HasText: "remote folder"}).Click())
		check(t, expect.Locator(page.GetByText("remote file")).ToBeVisible())
	})
}

func TestFieldsAndIcon(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		check(t, expect.Locator(page.GetByRole("img", playwright.PageGetByRoleOptions{Name: "Verified"})).ToBeVisible())
		check(t, expect.Locator(page.GetByText("Traffic sources")).ToBeVisible())

		plan := page.GetByLabel("Plan", playwright.PageGetByLabelOptions{Exact: playwright.Bool(true)})
		themed, err := page.Evaluate(`() => CSS.supports("appearance", "base-select")`)
		check(t, err)
		if themed == true {
			check(t, plan.Focus())
			check(t, page.Keyboard().Press("Space"))
			check(t, page.Keyboard().Press("ArrowDown"))
			check(t, page.Keyboard().Press("Enter"))
			check(t, expect.Locator(plan).ToBeFocused())
		} else {
			// The list of the browser is out of reach of the test.
			_, err := plan.SelectOption(playwright.SelectOptionValues{Values: &[]string{"pro"}})
			check(t, err)
		}
		check(t, expect.Locator(plan).ToHaveValue("pro"))

		meeting := page.GetByLabel("Meeting time")
		check(t, expect.Locator(meeting).ToHaveAccessibleDescription("Local time"))
		check(t, meeting.Fill("09:30"))
		check(t, meeting.DispatchEvent("change", nil))
		check(t, expect.Locator(page.Locator("#meeting-field")).ToContainText("Too early."))
		check(t, expect.Locator(page.GetByLabel("Meeting time")).ToHaveAttribute("aria-invalid", "true"))
	})
}

func TestFloating(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		link := page.GetByRole("link", playwright.PageGetByRoleOptions{Name: "Ana profile"})
		card := page.Locator("#ana-card")
		check(t, expect.Locator(card).ToBeHidden())
		check(t, link.Focus())
		check(t, expect.Locator(card).ToHaveText("Loaded from the server."))
		check(t, expect.Locator(card).ToBeVisible())
		check(t, page.Keyboard().Press("Escape"))
		check(t, expect.Locator(card).ToBeHidden())

		check(t, button(page, "About billing").Press("Enter"))
		check(t, expect.Locator(page.GetByText("Billed every month.")).ToBeVisible())
		check(t, page.Keyboard().Press("Escape"))

		bar := page.GetByRole("region", playwright.PageGetByRoleOptions{Name: "Row actions"})
		check(t, expect.Locator(bar).ToBeHidden())
		check(t, page.GetByLabel("Row one").Check())
		check(t, page.GetByLabel("Row two").Check())
		check(t, expect.Locator(bar).ToContainText("2 selected"))
		check(t, button(page, "Clear").Click())
		check(t, expect.Locator(bar).ToBeHidden())
		check(t, expect.Locator(page.GetByLabel("Row one")).ToBeFocused())
	})
}

func TestPanels(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		previous, next := button(page, "Previous slide"), button(page, "Next slide")
		check(t, expect.Locator(previous).ToHaveAttribute("aria-disabled", "true"))
		check(t, next.Click())
		check(t, expect.Locator(previous).ToHaveAttribute("aria-disabled", "false"))
		check(t, next.Click())
		check(t, expect.Locator(page.Locator("#tour")).ToContainText("Loaded from the server."))
		check(t, expect.Locator(next).ToHaveAttribute("aria-disabled", "true"))
		check(t, expect.Locator(next).ToBeFocused())

		log := page.GetByRole("region", playwright.PageGetByRoleOptions{Name: "History log"})
		check(t, log.Focus())
		check(t, page.Keyboard().Press("End"))
		check(t, expect.Locator(log).ToContainText("Loaded entry."))

		var saved []string
		page.OnRequest(func(r playwright.Request) {
			if strings.HasSuffix(r.URL(), "/width") {
				body, _ := r.PostData()
				saved = append(saved, body)
			}
		})
		handle := page.GetByRole("separator", playwright.PageGetByRoleOptions{Name: "Resize panes"})
		check(t, handle.Press("ArrowRight"))
		check(t, expect.Locator(handle).ToHaveAttribute("aria-valuenow", "55"))
		check(t, handle.Press("End"))
		check(t, expect.Locator(handle).ToHaveAttribute("aria-valuenow", "90"))
		check(t, handle.Press("Home"))
		check(t, expect.Locator(handle).ToHaveAttribute("aria-valuenow", "10"))

		check(t, handle.ScrollIntoViewIfNeeded())
		box, err := handle.BoundingBox()
		check(t, err)
		area, err := page.Locator("#panes").BoundingBox()
		check(t, err)
		check(t, page.Mouse().Move(box.X+box.Width/2, box.Y+box.Height/2))
		check(t, page.Mouse().Down())
		check(t, page.Mouse().Move(area.X+area.Width*0.4, box.Y+box.Height/2))
		check(t, page.Mouse().Up())
		check(t, expect.Locator(handle).ToHaveAttribute("aria-valuenow", "40"))
		_, err = page.WaitForFunction("() => window.settles > 0", nil)
		check(t, err)
		if len(saved) == 0 || saved[len(saved)-1] != "width=40" {
			t.Errorf("saved = %v", saved)
		}
	})
}
