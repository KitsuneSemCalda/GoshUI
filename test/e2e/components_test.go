//go:build e2e

package e2e

import (
	"strings"
	"testing"

	"github.com/mxschmitt/playwright-go"
)

// visit opens the components page, failing on any JavaScript error.
func visit(t *testing.T, query string) playwright.Page {
	t.Helper()
	page, _ := open(t)
	_, err := page.Goto(page.URL() + "components" + query)
	check(t, err)
	return page
}

func TestDialog(t *testing.T) {
	page := visit(t, "")
	trigger := button(page, "Edit profile")
	dialog := page.GetByRole("dialog", playwright.PageGetByRoleOptions{Name: "Edit profile"})

	check(t, expect.Locator(dialog).ToBeHidden())
	check(t, trigger.Press("Enter"))
	check(t, expect.Locator(dialog).ToBeVisible())
	check(t, page.Keyboard().Press("Escape"))
	check(t, expect.Locator(dialog).ToBeHidden())
	check(t, expect.Locator(trigger).ToBeFocused())

	check(t, trigger.Click())
	check(t, button(page, "Done").Click())
	check(t, expect.Locator(dialog).ToBeHidden())
}

func TestPopover(t *testing.T) {
	page := visit(t, "")
	trigger := button(page, "Actions")
	link := page.GetByRole("link", playwright.PageGetByRoleOptions{Name: "Go home"})

	check(t, trigger.Press("Enter"))
	check(t, expect.Locator(link).ToBeVisible())
	below, err := page.Evaluate(`() => {
		const popover = document.getElementById("actions").getBoundingClientRect();
		const trigger = document.querySelector("[popovertarget=actions]").getBoundingClientRect();
		return popover.top >= trigger.bottom || popover.bottom <= trigger.top;
	}`)
	check(t, err)
	if below != true {
		t.Error("the popover is not next to its trigger")
	}
	check(t, page.Keyboard().Press("Escape"))
	check(t, expect.Locator(link).ToBeHidden())
}

func TestToast(t *testing.T) {
	page := visit(t, "")
	region := page.Locator("#toasts")

	check(t, button(page, "Save").Click())
	check(t, expect.Locator(region).ToContainText("Saved."))
	settled(t, page, 1)
	check(t, button(page, "Dismiss").Click())
	check(t, expect.Locator(region.GetByText("Saved.")).ToBeHidden())
}

func TestControls(t *testing.T) {
	page := visit(t, "")
	alerts := page.GetByRole("switch", playwright.PageGetByRoleOptions{Name: "E-mail alerts"})
	check(t, alerts.Press("Space"))
	check(t, expect.Locator(alerts).ToBeChecked())
	// The knob moves to the end when the switch is on.
	_, err := page.WaitForFunction(`() => getComputedStyle(document.querySelector("[role=switch]"), "::before").translate === "16px"`, nil)
	check(t, err)
	if got := style(t, alerts, "outlineStyle"); got != "solid" {
		t.Errorf("switch outline = %q", got)
	}
	check(t, page.GetByLabel("Accept the terms").Check())
	check(t, page.GetByLabel("Administrator").Check())
	_, err = page.GetByLabel("Role").SelectOption(playwright.SelectOptionValues{Values: &[]string{"admin"}})
	check(t, err)
}

func TestComponentsNarrowScreen(t *testing.T) {
	page := visit(t, "")
	check(t, page.SetViewportSize(320, 640))
	overflows, err := page.Evaluate("document.documentElement.scrollWidth > 320")
	check(t, err)
	if overflows != false {
		t.Error("the page scrolls horizontally at 320px")
	}
}

func TestDarkTheme(t *testing.T) {
	const dark, light = "rgb(18, 18, 18)", "rgb(255, 255, 255)"
	body := func(page playwright.Page) playwright.Locator { return page.Locator("body") }

	page := visit(t, "?theme=dark")
	check(t, expect.Locator(body(page)).ToHaveCSS("background-color", dark))

	page = visit(t, "?theme=system")
	check(t, expect.Locator(body(page)).ToHaveCSS("background-color", light))
	check(t, page.EmulateMedia(playwright.PageEmulateMediaOptions{ColorScheme: playwright.ColorSchemeDark}))
	check(t, expect.Locator(body(page)).ToHaveCSS("background-color", dark))

	// Without data-theme the operating system is ignored.
	page = visit(t, "")
	check(t, page.EmulateMedia(playwright.PageEmulateMediaOptions{ColorScheme: playwright.ColorSchemeDark}))
	check(t, expect.Locator(body(page)).ToHaveCSS("background-color", light))
}

// Without the command attribute, goshui.js opens and closes the dialog. It
// cancels the click, so the native behavior cannot be what passes the test.
func TestDialogFallback(t *testing.T) {
	page, _ := open(t)
	check(t, page.AddInitScript(playwright.Script{Content: playwright.String(
		`delete HTMLButtonElement.prototype.command;
		document.addEventListener("DOMContentLoaded", () => setTimeout(() =>
			document.addEventListener("click", e => window.canceled = e.defaultPrevented)));`)}))
	_, err := page.Goto(page.URL() + "components")
	check(t, err)
	dialog := page.GetByRole("dialog", playwright.PageGetByRoleOptions{Name: "Edit profile"})
	canceled := func() {
		t.Helper()
		value, err := page.Evaluate("window.canceled")
		check(t, err)
		if value != true {
			t.Error("goshui.js did not handle the click")
		}
	}

	check(t, button(page, "Edit profile").Click())
	check(t, expect.Locator(dialog).ToBeVisible())
	canceled()
	check(t, button(page, "Done").Click())
	check(t, expect.Locator(dialog).ToBeHidden())
	canceled()
}

// The components need no setup, so they work after HTMX replaces them.
func TestSurvivesSwap(t *testing.T) {
	page := visit(t, "")
	_, err := page.Evaluate(`() => {
		document.querySelector("main").dataset.old = "true";
		return htmx.ajax("GET", "/components", {target: "body"});
	}`)
	check(t, err)
	settled(t, page, 1)
	check(t, expect.Locator(page.Locator("[data-old]")).ToHaveCount(0))

	dialog := page.GetByRole("dialog", playwright.PageGetByRoleOptions{Name: "Edit profile"})
	check(t, button(page, "Edit profile").Click())
	check(t, expect.Locator(dialog).ToBeVisible())
	check(t, button(page, "Done").Click())
	check(t, expect.Locator(dialog).ToBeHidden())

	check(t, button(page, "Actions").Click())
	link := page.GetByRole("link", playwright.PageGetByRoleOptions{Name: "Go home"})
	check(t, expect.Locator(link).ToBeVisible())
	check(t, page.Keyboard().Press("Escape"))

	check(t, page.GetByLabel("E-mail alerts").Check())
	check(t, button(page, "Save").Click())
	check(t, button(page, "Dismiss").Click())
	check(t, expect.Locator(page.GetByText("Saved.")).ToBeHidden())
}

// Every stop of the Tab key shows a focus outline.
func TestFocusVisible(t *testing.T) {
	page := visit(t, "")
	seen := map[string]bool{}
	for range 130 {
		check(t, page.Keyboard().Press("Tab"))
		value, err := page.Evaluate(`() => {
			const element = document.activeElement;
			if (element === document.body) return "";
			const name = element.outerHTML.slice(0, 90);
			return getComputedStyle(element).outlineStyle === "none" ? "!" + name : name;
		}`)
		check(t, err)
		name, _ := value.(string)
		if strings.HasPrefix(name, "!") {
			t.Errorf("no focus outline on %s", name[1:])
		}
		seen[name] = true
	}
	if len(seen) < 20 {
		t.Errorf("Tab reached only %d elements", len(seen))
	}
}
