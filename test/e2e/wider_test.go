//go:build e2e

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestSortAndSelect(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		table := role(page, "table", "Roster")
		first := table.Locator("tbody tr").First()
		check(t, expect.Locator(first).ToContainText("Ada"))
		link := role(page, "link", "Member")
		check(t, link.Press("Enter"))
		check(t, expect.Locator(first).ToContainText("Zoe"))
		check(t, expect.Locator(table.Locator("th[aria-sort]")).ToHaveAttribute("aria-sort", "descending"))
		check(t, expect.Locator(link).ToBeFocused())

		all := page.GetByLabel("Select all roster")
		zoe := page.GetByLabel("Select Zoe")
		check(t, zoe.Check())
		check(t, expect.Locator(all).ToHaveJSProperty("indeterminate", true))
		check(t, all.Check())
		check(t, expect.Locator(page.GetByLabel("Select Ada")).ToBeChecked())
		check(t, expect.Locator(first).ToHaveCSS("background-color", "rgb(245, 245, 245)"))
	})
}

func TestTour(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		trigger := button(page, "Start tour")
		tour := role(page, "dialog", "Welcome")
		spot := page.Locator("[data-gosh-spotlight]")
		check(t, trigger.Press("Enter"))
		check(t, expect.Locator(tour).ToContainText("Pages are here."))
		check(t, expect.Locator(tour).Not().ToContainText("Your team", playwright.LocatorAssertionsToContainTextOptions{UseInnerText: playwright.Bool(true)}))
		check(t, expect.Locator(spot).ToHaveAttribute("id", "sections-nav"))
		next := tour.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Next"})
		check(t, expect.Locator(next).ToBeFocused())
		keys(t, page, "Enter")
		check(t, expect.Locator(tour).ToContainText("Your team"))
		check(t, expect.Locator(spot).ToHaveAttribute("id", "crew"))
		check(t, tour.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Done"}).Click())
		check(t, expect.Locator(tour).ToBeHidden())
		check(t, expect.Locator(spot).ToHaveCount(0))

		check(t, trigger.Click())
		check(t, expect.Locator(tour).ToContainText("Pages are here."))
		keys(t, page, "Escape")
		check(t, expect.Locator(tour).ToBeHidden())
	})
}

func TestFloatingPanel(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		panel := role(page, "dialog", "Scratchpad")
		check(t, button(page, "Open scratchpad").Click())
		check(t, expect.Locator(panel).ToBeVisible())
		// It stays open while the page is used.
		check(t, page.GetByLabel("Select Ada").Check())
		check(t, expect.Locator(panel).ToBeVisible())

		move := button(page, "Move panel")
		before := box(t, panel)
		check(t, move.Focus())
		keys(t, page, "ArrowLeft", "ArrowUp")
		if after := box(t, panel); after.X != before.X-20 || after.Y != before.Y-20 {
			t.Errorf("keys moved %+v to %+v", before, after)
		}
		handle := box(t, move)
		check(t, page.Mouse().Move(handle.X+5, handle.Y+5))
		check(t, page.Mouse().Down())
		check(t, page.Mouse().Move(5, 5, playwright.MouseMoveOptions{Steps: playwright.Int(5)}))
		check(t, page.Mouse().Up())
		if after := box(t, panel); after.X != 0 || after.Y != 0 {
			t.Errorf("dragged to %+v", after)
		}
		keys(t, page, "Escape")
		check(t, expect.Locator(panel).ToBeHidden())
	})
}

func TestChartsAndDownload(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		check(t, page.SetViewportSize(320, 640))
		check(t, expect.Locator(role(page, "img", "Visits: 3; 7; 5; 9")).ToBeVisible())
		bars := role(page, "table", "Sales by region")
		full, half := box(t, bars.Locator("rect").Nth(0)), box(t, bars.Locator("rect").Nth(1))
		if half.Width >= full.Width*0.6 || half.Width <= full.Width*0.4 {
			t.Errorf("bars of %v and %v", full.Width, half.Width)
		}
		overflows, err := page.Evaluate("document.documentElement.scrollWidth > 320")
		check(t, err)
		if overflows != false {
			t.Error("the page scrolls horizontally at 320px")
		}

		download, err := page.ExpectDownload(func() error {
			return role(page, "link", "Download report").Click()
		})
		check(t, err)
		if download.SuggestedFilename() != "report.txt" {
			t.Errorf("name = %q", download.SuggestedFilename())
		}
	})
}
