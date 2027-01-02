//go:build e2e

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func narrow(t *testing.T, page playwright.Page) {
	t.Helper()
	overflows, err := page.Evaluate("document.documentElement.scrollWidth > 320")
	check(t, err)
	if overflows != false {
		t.Error("the page scrolls horizontally at 320px")
	}
}

func TestRangeAndAngle(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		check(t, page.SetViewportSize(320, 640))
		low, high := role(page, "slider", "Minimum"), role(page, "slider", "Maximum")
		check(t, low.Focus())
		keys(t, page, "ArrowRight")
		check(t, expect.Locator(low).ToHaveValue("21"))
		// Neither thumb passes the other.
		keys(t, page, "End")
		check(t, expect.Locator(low).ToHaveValue("80"))
		check(t, high.Focus())
		keys(t, page, "Home")
		check(t, expect.Locator(high).ToHaveValue("80"))
		keys(t, page, "End")
		check(t, expect.Locator(page.Locator("#budget-field output").Last()).ToHaveText("100"))
		// The upper thumb of a pair can be dragged by the pointer.
		slider := box(t, low)
		check(t, page.Mouse().Move(slider.X+10+(slider.Width-20)*0.8, slider.Y+slider.Height/2))
		check(t, page.Mouse().Down())
		check(t, page.Mouse().Move(slider.X+10+(slider.Width-20)*0.3, slider.Y+slider.Height/2, playwright.MouseMoveOptions{Steps: playwright.Int(5)}))
		check(t, page.Mouse().Up())
		check(t, expect.Locator(low).ToHaveValue("30"))

		tilt := role(page, "slider", "Tilt")
		check(t, tilt.Focus())
		keys(t, page, "ArrowRight")
		check(t, expect.Locator(tilt).ToHaveValue("60"))
		dial := page.Locator("#tilt-field .gosh-dial")
		check(t, dial.ScrollIntoViewIfNeeded())
		face := box(t, dial)
		check(t, page.Mouse().Click(face.X+face.Width/2, face.Y+face.Height-2))
		check(t, expect.Locator(tilt).ToHaveValue("180"))
		check(t, expect.Locator(page.Locator("#tilt-field line")).ToHaveAttribute("transform", "rotate(180 18 18)"))
		narrow(t, page)
	})
}

func TestMultiCombobox(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		check(t, page.SetViewportSize(320, 640))
		input := role(page, "combobox", "Stack")
		field := page.Locator("#stack-field")
		tags := field.Locator("li.gosh-tag span")
		check(t, input.Focus())
		keys(t, page, "ArrowDown")
		// What is chosen is not offered again.
		check(t, expect.Locator(field.GetByRole("option")).ToHaveCount(2))
		keys(t, page, "Enter")
		check(t, expect.Locator(tags).ToHaveText([]string{"Go", "Templ"}))
		// Max is reached.
		keys(t, page, "ArrowDown", "Enter")
		check(t, expect.Locator(tags).ToHaveCount(2))
		check(t, expect.Locator(field.GetByRole("status")).ToHaveText("No more choices allowed."))
		keys(t, page, "Escape", "Backspace", "Backspace")
		check(t, expect.Locator(tags).ToHaveCount(0))
		check(t, expect.Locator(input).ToHaveJSProperty("validationMessage", "Choose at least one option."))
		check(t, input.PressSequentially("ht"))
		check(t, field.GetByRole("option", playwright.LocatorGetByRoleOptions{Name: "HTMX"}).Click())
		check(t, expect.Locator(tags).ToHaveText([]string{"HTMX"}))
		check(t, expect.Locator(input).ToHaveJSProperty("validationMessage", ""))
		check(t, button(page, "Reset controls").Click())
		check(t, expect.Locator(tags).ToHaveText([]string{"Go"}))
		check(t, field.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Remove Go"}).Press("Enter"))
		check(t, expect.Locator(tags).ToHaveCount(0))
		check(t, expect.Locator(input).ToBeFocused())

		// With Source the server searches, and answers the field on each change.
		remote := role(page, "combobox", "Visit")
		visit := page.Locator("#visit-field")
		check(t, remote.PressSequentially("po"))
		check(t, visit.GetByRole("option", playwright.LocatorGetByRoleOptions{Name: "Visit porto"}).Click())
		check(t, expect.Locator(visit).ToContainText("1 chosen"))
		check(t, visit.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Remove Visit porto"}).Click())
		check(t, expect.Locator(visit).ToContainText("0 chosen"))
		narrow(t, page)
	})
}

func TestPasswordStrength(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		input := page.Locator("#newpass")
		field := page.Locator("#newpass-field")
		meter := field.Locator("meter")
		check(t, expect.Locator(meter).ToBeHidden())
		for _, tried := range [][2]string{{"abc", "Weak"}, {"aaaaaaaaaaaaaaaaaaaa", "Weak"}, {"abcdefgh12", "Weak"}, {"Abcdefgh12", "Fair"}, {"Abcdefgh12!?x", "Strong"}} {
			check(t, input.Fill(tried[0]))
			check(t, expect.Locator(field.GetByRole("status")).ToHaveText(tried[1]))
		}
		check(t, expect.Locator(meter).ToHaveJSProperty("value", 4))
		// It works along with Reveal.
		check(t, button(page, "Reveal new password").Click())
		check(t, expect.Locator(input).ToHaveAttribute("type", "text"))
		check(t, input.Fill(""))
		check(t, expect.Locator(meter).ToBeHidden())
	})
}
