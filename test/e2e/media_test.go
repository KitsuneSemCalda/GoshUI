//go:build e2e

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestMedia(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		check(t, page.SetViewportSize(320, 640))
		outer, inner := box(t, page.Locator("#centered")), box(t, page.Locator("#centered span"))
		if off := (inner.X + inner.Width/2) - (outer.X + outer.Width/2); off < -1 || off > 1 {
			t.Errorf("not centered: %+v in %+v", inner, outer)
		}
		badges := page.Locator("#wrapped > *")
		if first, last := box(t, badges.First()), box(t, badges.Last()); last.Y <= first.Y {
			t.Errorf("the row did not wrap: %+v %+v", first, last)
		}

		// A wide picture fills a square.
		wide := role(page, "img", "Wide picture")
		check(t, wide.ScrollIntoViewIfNeeded())
		if got := box(t, wide); got.Width != 160 || got.Height != 160 {
			t.Errorf("picture of %vx%v, want 160x160", got.Width, got.Height)
		}

		replaced := role(page, "img", "Replaced picture")
		check(t, replaced.ScrollIntoViewIfNeeded())
		check(t, expect.Locator(replaced).ToHaveAttribute("src", "/wide.svg"))
		check(t, expect.Locator(replaced).ToHaveJSProperty("naturalWidth", 400))

		hidden := page.GetByText("Only for screen readers")
		if got := box(t, hidden); got.Width > 1 || got.Height > 1 {
			t.Errorf("hidden text takes %+v", got)
		}
		overflows, err := page.Evaluate("document.documentElement.scrollWidth > 320")
		check(t, err)
		if overflows != false {
			t.Error("the page scrolls horizontally at 320px")
		}
	})
}
