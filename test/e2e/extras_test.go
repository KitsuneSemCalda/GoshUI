//go:build e2e

package e2e

import (
	"regexp"
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestInputComposition(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		price := page.GetByLabel("Price")
		check(t, expect.Locator(price).ToHaveAccessibleDescription("R$ .00"))
		check(t, price.Fill("12"))

		bold := page.GetByRole("checkbox", playwright.PageGetByRoleOptions{Name: "Bold"})
		check(t, bold.Focus())
		keys(t, page, "Space")
		check(t, expect.Locator(bold).ToBeChecked())
		check(t, expect.Locator(page.Locator("#bold-field label")).ToHaveCSS("background-color", "rgb(23, 23, 23)"))

		// Max disables the third toggle.
		check(t, page.GetByRole("checkbox", playwright.PageGetByRoleOptions{Name: "Italic"}).Check())
		check(t, page.GetByRole("checkbox", playwright.PageGetByRoleOptions{Name: "Underline"}).Check())
		check(t, expect.Locator(page.GetByRole("checkbox", playwright.PageGetByRoleOptions{Name: "Strike"})).ToBeDisabled())

		check(t, button(page, "Submit extras").Click())
		check(t, expect.Locator(page.Locator("#new-sent")).ToHaveText("Sent: 12|on|i,u|#005fcc|false"))
	})
}

func TestColorPickerAndSignature(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		// Room to leave the pad without leaving the window, where Firefox under
		// Playwright delivers no pointerup.
		check(t, page.SetViewportSize(1280, 1200))
		input := page.GetByLabel("Brand color")
		swatch := button(page, "#b91c1c")
		check(t, swatch.Press("Enter"))
		check(t, expect.Locator(input).ToHaveValue("#b91c1c"))
		check(t, expect.Locator(swatch).ToHaveAttribute("aria-pressed", "true"))
		check(t, expect.Locator(page.Locator("#brand-field code")).ToHaveText("#b91c1c"))

		pad := role(page, "img", "Signature")
		check(t, pad.ScrollIntoViewIfNeeded())
		at := box(t, pad)
		check(t, page.Mouse().Move(at.X+20, at.Y+20))
		check(t, page.Mouse().Down())
		check(t, page.Mouse().Move(at.X+120, at.Y+60, playwright.MouseMoveOptions{Steps: playwright.Int(5)}))
		// Leaving the pad keeps the stroke inside it.
		check(t, page.Mouse().Move(at.X+at.Width+200, at.Y+at.Height+200))
		check(t, page.Mouse().Up())
		check(t, button(page, "Submit extras").Click())
		check(t, expect.Locator(page.Locator("#new-sent")).ToHaveText("Sent: |||#b91c1c|true"))

		check(t, button(page, "Erase signature").Press("Enter"))
		check(t, expect.Locator(page.Locator("input[name=sign]")).ToHaveValue(""))
	})
}

func TestNavigationOnNarrowScreens(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		check(t, page.SetViewportSize(320, 640))
		for trigger, name := range map[string]string{"Open navigation": "Application", "Open workspace": "Workspace"} {
			menu := button(page, trigger)
			panel := role(page, "navigation", name)
			check(t, expect.Locator(panel).ToBeHidden())
			check(t, menu.Press("Enter"))
			check(t, expect.Locator(panel).ToBeVisible())
			keys(t, page, "Escape")
			check(t, expect.Locator(panel).ToBeHidden())
			check(t, expect.Locator(menu).ToBeFocused())
		}
		overflows, err := page.Evaluate("document.documentElement.scrollWidth > 320")
		check(t, err)
		if overflows != false {
			t.Error("the page scrolls horizontally at 320px")
		}

		check(t, page.SetViewportSize(1024, 700))
		check(t, expect.Locator(role(page, "navigation", "Application")).ToBeVisible())
		check(t, expect.Locator(role(page, "navigation", "Workspace")).ToBeVisible())
		check(t, expect.Locator(button(page, "Open navigation")).ToBeHidden())
	})
}

func TestColorMode(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		root := page.Locator("html")
		check(t, button(page, "Theme: light").Press("Enter"))
		check(t, expect.Locator(root).ToHaveAttribute("data-theme", "dark"))
		check(t, expect.Locator(button(page, "Theme: dark")).ToBeFocused())
		cookies, err := page.Context().Cookies()
		check(t, err)
		if len(cookies) != 1 || cookies[0].Name != "gosh-theme" || cookies[0].Value != "dark" {
			t.Errorf("cookies = %+v", cookies)
		}
	})
}

func TestLinkBox(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		check(t, page.GetByText("The whole card is clickable.").Click(playwright.LocatorClickOptions{Force: playwright.Bool(true)}))
		check(t, expect.Page(page).ToHaveURL(regexp.MustCompile(`#story$`)))
		check(t, role(page, "link", "Author").Click())
		check(t, expect.Page(page).ToHaveURL(regexp.MustCompile(`#main$`)))
	})
}

func TestTimer(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		timer := role(page, "timer", "Break")
		loaded := page.Locator("#break [x-ref=done]")
		check(t, expect.Locator(loaded).ToBeEmpty())
		check(t, button(page, "Start break").Press("Enter"))
		check(t, expect.Locator(timer).ToHaveText("00:00"))
		check(t, expect.Locator(page.Locator("#break [role=status]")).ToHaveText("Time is up."))
		check(t, expect.Locator(loaded).ToHaveText("Loaded from the server."))
		check(t, button(page, "Reset break").Click())
		check(t, expect.Locator(timer).ToHaveText("00:01"))
	})
}

func TestMarqueeAndDropzone(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		track := page.Locator(".gosh-marquee-track")
		state := func(want string) {
			t.Helper()
			if got := style(t, track, "animationPlayState"); got != want {
				t.Errorf("animation is %s, want %s", got, want)
			}
		}
		state("running")
		check(t, page.GetByLabel("Pause partners").Check())
		state("paused")
		check(t, page.EmulateMedia(playwright.PageEmulateMediaOptions{ReducedMotion: playwright.ReducedMotionReduce}))
		if got := style(t, track, "animationName"); got != "none" {
			t.Errorf("animation %q with reduced motion", got)
		}

		input := page.GetByLabel("Attachment")
		check(t, input.DispatchEvent("dragenter", nil))
		check(t, expect.Locator(input).ToHaveCSS("border-top-style", "solid"))
		check(t, input.DispatchEvent("dragleave", nil))
		check(t, expect.Locator(input).ToHaveCSS("border-top-style", "dashed"))
	})
}

// A signature can be given without a pointer.
func TestTypedSignature(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		name := page.GetByLabel("Typed signature")
		check(t, name.Focus())
		check(t, page.Keyboard().Type("Ana Souza"))
		keys(t, page, "Tab")
		check(t, expect.Locator(button(page, "Submit extras")).ToBeFocused())
		keys(t, page, "Enter")
		check(t, expect.Locator(page.Locator("#new-sent")).ToHaveText("Sent: |||#005fcc|false|Ana Souza"))
	})
}
