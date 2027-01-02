//go:build e2e

package e2e

import (
	"math"
	"testing"

	"github.com/mxschmitt/playwright-go"
)

// box returns where an element is on the screen.
func box(t *testing.T, locator playwright.Locator) *playwright.Rect {
	t.Helper()
	rect, err := locator.BoundingBox()
	check(t, err)
	if rect == nil {
		t.Fatal("the element is not visible")
	}
	return rect
}

func TestDrawers(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		check(t, page.SetViewportSize(320, 640))
		trigger := button(page, "Open menu")
		menu := role(page, "dialog", "Menu")
		check(t, trigger.Press("Enter"))
		check(t, expect.Locator(menu).ToBeVisible())
		if got := box(t, menu); got.X != 0 || got.Y != 0 || got.Height != 640 || got.Width >= 320 {
			t.Errorf("side drawer at %+v", got)
		}
		keys(t, page, "Escape")
		check(t, expect.Locator(menu).ToBeHidden())
		check(t, expect.Locator(trigger).ToBeFocused())

		sheet := role(page, "dialog", "Sheet")
		check(t, button(page, "Open sheet").Click())
		if got := box(t, sheet); got.X != 0 || got.Width != 320 || got.Y+got.Height != 640 {
			t.Errorf("bottom drawer at %+v", got)
		}
		check(t, button(page, "Dismiss sheet").Click())
		check(t, expect.Locator(sheet).ToBeHidden())
	})
}

// The spinner replaces the icon without changing the size of the button.
func TestIconButton(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		refresh := button(page, "Refresh")
		before := box(t, refresh)
		if before.Width != before.Height {
			t.Errorf("not square: %+v", before)
		}
		check(t, refresh.Click())
		icon := refresh.Locator(".gosh-icon")
		check(t, expect.Locator(icon).ToBeHidden())
		if during := box(t, refresh); during.Width != before.Width {
			t.Errorf("width %v became %v", before.Width, during.Width)
		}
		check(t, expect.Locator(icon).ToBeVisible())
	})
}

func TestButtonGroup(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		group := role(page, "group", "View")
		first := group.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "List"})
		second := group.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Board"})
		left, right := box(t, first), box(t, second)
		if gap := right.X - (left.X + left.Width); math.Round(gap) != -1 {
			t.Errorf("gap = %v, want the borders to overlap", gap)
		}
		check(t, first.Focus())
		keys(t, page, "Tab")
		check(t, expect.Locator(second).ToBeFocused())
	})
}

func TestSkipNav(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		link := role(page, "link", "Skip to content")
		check(t, expect.Locator(link).Not().ToBeInViewport())
		// A swapped page keeps no place in the Tab order, so focus the link.
		check(t, link.Focus())
		check(t, expect.Locator(link).ToBeInViewport())
		keys(t, page, "Enter")
		check(t, expect.Locator(page.Locator("#main")).ToBeFocused())
		check(t, expect.Locator(link).Not().ToBeInViewport())
	})
}
