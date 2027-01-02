//go:build e2e

package e2e

import (
	"regexp"
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestRecipes(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		approve, discard := button(page, "Approve"), button(page, "Discard")
		check(t, expect.Locator(approve).ToHaveCSS("background-color", "rgb(22, 101, 52)"))
		check(t, expect.Locator(approve).ToHaveCSS("color", "rgb(255, 255, 255)"))
		if got := style(t, discard, "backgroundColor"); got == "rgba(0, 0, 0, 0)" {
			t.Error("a subtle button has no tint")
		}
		heights := func(want map[playwright.Locator]float64) {
			t.Helper()
			for locator, height := range want {
				if got := box(t, locator).Height; got != height {
					t.Errorf("height = %v, want %v", got, height)
				}
			}
		}
		compact, roomy := page.GetByLabel("Compact"), page.GetByLabel("Roomy")
		heights(map[playwright.Locator]float64{discard: 32, approve: 40, button(page, "Later"): 48, compact: 32, roomy: 48})

		// A brand changes the scale and the colors through tokens alone.
		if got := box(t, page.Locator("#recipes .gosh-spinner")).Height; got < 31 {
			t.Errorf("large spinner of %v", got)
		}
		live := page.GetByLabel("Live mode")
		check(t, expect.Locator(live).ToHaveCSS("background-color", "rgb(185, 28, 28)"))
		check(t, expect.Locator(page.GetByLabel("Quota")).ToHaveClass(regexp.MustCompile("gosh-accent-warning")))
		if got := box(t, page.GetByLabel("Big code")).Height; got != 48 {
			t.Errorf("large code of %v", got)
		}
		// Through CSSOM, since the strict policy refuses a style element.
		_, err := page.Evaluate(`() => {
			const root = document.documentElement.style;
			root.setProperty("--gosh-control-sm", "2.25rem");
			root.setProperty("--gosh-color-success", "#7c3aed");
		}`)
		check(t, err)
		check(t, expect.Locator(approve).ToHaveCSS("background-color", "rgb(124, 58, 237)"))
		heights(map[playwright.Locator]float64{discard: 36, compact: 36})
	})
}
