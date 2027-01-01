//go:build e2e

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
)

// A removed tag leaves the focus on the next control, not on the body.
func TestTagRemoval(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		local, stored := button(page, "Remove Local"), button(page, "Remove Stored")
		check(t, local.Press("Enter"))
		check(t, expect.Locator(local).ToHaveCount(0))
		check(t, expect.Locator(stored).ToBeFocused())

		keys(t, page, "Enter")
		check(t, expect.Locator(stored).ToHaveCount(0))
		check(t, expect.Locator(page.GetByText("Stored")).ToHaveCount(0))
		check(t, expect.Locator(button(page, "After tags")).ToBeFocused())
	})
}

func TestDataDisplay(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		check(t, expect.Locator(role(page, "list", "Plain")).ToBeVisible())

		term := page.GetByText("Owner", playwright.PageGetByTextOptions{Exact: playwright.Bool(true)})
		value := page.Locator(".gosh-data-list dd").First()
		if a, b := box(t, term), box(t, value); b.X <= a.X+a.Width {
			t.Errorf("the value is not beside its term: %+v %+v", a, b)
		}
		check(t, page.SetViewportSize(320, 640))
		if a, b := box(t, term), box(t, value); b.Y < a.Y+a.Height {
			t.Errorf("the value does not go below its term when narrow: %+v %+v", a, b)
		}

		block := role(page, "region", "Install command")
		check(t, block.Focus())
		check(t, expect.Locator(block).ToHaveCSS("outline-style", "solid"))
		keys(t, page, "ArrowRight")
		_, err := page.WaitForFunction("() => document.querySelector('.gosh-code-block').scrollLeft > 0", nil)
		check(t, err)
		check(t, expect.Locator(button(page, "Copy command")).ToBeVisible())
		overflows, err := page.Evaluate("document.documentElement.scrollWidth > 320")
		check(t, err)
		if overflows != false {
			t.Error("the page scrolls horizontally at 320px")
		}
	})
}
