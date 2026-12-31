//go:build e2e

package e2e

import (
	"strings"
	"sync/atomic"
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func role(page playwright.Page, role playwright.AriaRole, name string) playwright.Locator {
	return page.GetByRole(role, playwright.PageGetByRoleOptions{Name: name, Exact: playwright.Bool(true)})
}

func keys(t *testing.T, page playwright.Page, names ...string) {
	t.Helper()
	for _, name := range names {
		check(t, page.Keyboard().Press(name))
	}
}

// reload replaces the whole page content with HTMX.
func reload(t *testing.T, page playwright.Page) {
	t.Helper()
	_, err := page.Evaluate(`() => htmx.ajax("GET", "/components", {target: "body"})`)
	check(t, err)
	settled(t, page, 1)
}

// swapped runs test on the loaded page and again after an HTMX swap.
func swapped(t *testing.T, test func(*testing.T, playwright.Page)) {
	t.Run("loaded", func(t *testing.T) { test(t, visit(t, "")) })
	t.Run("swapped", func(t *testing.T) {
		page := visit(t, "")
		reload(t, page)
		test(t, page)
	})
}

func TestTabs(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		summary, history, billing := role(page, "tab", "Summary"), role(page, "tab", "History"), role(page, "tab", "Billing")
		panel := page.GetByRole("tabpanel")
		selected := func(tab playwright.Locator, text string) {
			t.Helper()
			check(t, expect.Locator(tab).ToBeFocused())
			check(t, expect.Locator(tab).ToHaveAttribute("aria-selected", "true"))
			check(t, expect.Locator(panel).ToHaveText(text))
			// The selected tab is marked by more than the focus outline.
			check(t, expect.Locator(tab).ToHaveCSS("border-bottom-color", "rgb(23, 23, 23)"))
			check(t, expect.Locator(tab).ToHaveCSS("font-weight", "700"))
		}

		check(t, history.Click())
		selected(history, "History panel.")
		keys(t, page, "ArrowRight")
		selected(billing, "Billing panel.")
		// The last tab asks the server for its panel, once.
		var requests atomic.Int32
		page.OnRequest(func(r playwright.Request) {
			if strings.HasSuffix(r.URL(), "/activity") {
				requests.Add(1)
			}
		})
		activity := role(page, "tab", "Activity")
		keys(t, page, "ArrowRight")
		selected(activity, "Loaded from the server.")
		keys(t, page, "ArrowRight")
		selected(summary, "Summary panel.")
		keys(t, page, "ArrowLeft")
		selected(activity, "Loaded from the server.")
		if got := requests.Load(); got != 1 {
			t.Errorf("activity requests = %d", got)
		}
		keys(t, page, "ArrowLeft")
		selected(billing, "Billing panel.")
		keys(t, page, "Home")
		selected(summary, "Summary panel.")
		// Only the selected tab is a Tab stop, so the panel comes next.
		keys(t, page, "Tab")
		check(t, expect.Locator(panel).ToBeFocused())
	})
}

func TestMenu(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		trigger := role(page, "button", "File")
		home, rename, save := role(page, "menuitem", "Open home"), role(page, "menuitem", "Rename"), role(page, "menuitem", "Save file")

		check(t, trigger.Press("ArrowDown"))
		check(t, expect.Locator(home).ToBeFocused())
		keys(t, page, "ArrowDown")
		check(t, expect.Locator(rename).ToBeFocused())
		keys(t, page, "ArrowUp", "ArrowUp")
		check(t, expect.Locator(save).ToBeFocused())
		keys(t, page, "r")
		check(t, expect.Locator(rename).ToBeFocused())
		keys(t, page, "Escape")
		check(t, expect.Locator(rename).ToBeHidden())
		check(t, expect.Locator(trigger).ToBeFocused())

		check(t, trigger.Press("ArrowUp"))
		check(t, expect.Locator(save).ToBeFocused())
		keys(t, page, "Enter")
		check(t, expect.Locator(save).ToBeHidden())
		check(t, expect.Locator(page.GetByText("Saved.")).ToBeVisible())

		check(t, trigger.Press("Enter"))
		check(t, expect.Locator(home).ToBeFocused())
		keys(t, page, "Tab")
		check(t, expect.Locator(home).ToBeHidden())

		check(t, trigger.Click())
		check(t, rename.Click())
		check(t, expect.Locator(role(page, "dialog", "Edit profile")).ToBeVisible())
	})
}

func TestTooltip(t *testing.T) {
	page := visit(t, "")
	trigger := button(page, "Send")
	hint := page.GetByRole("tooltip")

	check(t, expect.Locator(trigger).ToHaveAccessibleDescription("Sends the report by e-mail"))
	check(t, expect.Locator(hint).ToBeHidden())
	check(t, trigger.Focus())
	check(t, expect.Locator(hint).ToBeVisible())
	keys(t, page, "Escape")
	check(t, expect.Locator(hint).ToBeHidden())
	check(t, trigger.Blur())
	check(t, trigger.Hover())
	check(t, expect.Locator(hint).ToBeVisible())
	// The pointer can move onto the hint.
	check(t, hint.Hover())
	check(t, expect.Locator(hint).ToBeVisible())
}

func TestCombobox(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		input := role(page, "combobox", "Country")
		value := page.Locator("input[type=hidden][name=country]")
		list := role(page, "listbox", "Country")

		check(t, input.Fill("can"))
		check(t, expect.Locator(list.GetByRole("option")).ToHaveCount(1))
		keys(t, page, "ArrowDown", "Enter")
		check(t, expect.Locator(input).ToHaveValue("Canadá"))
		check(t, expect.Locator(value).ToHaveValue("ca"))
		check(t, expect.Locator(list).ToBeHidden())

		// The arrows reopen the list with every option.
		keys(t, page, "ArrowDown")
		check(t, expect.Locator(list.GetByRole("option")).ToHaveCount(3))
		keys(t, page, "Escape")
		check(t, expect.Locator(list).ToBeHidden())

		check(t, input.Fill("bra"))
		check(t, role(page, "option", "Brasil").Click())
		check(t, expect.Locator(value).ToHaveValue("br"))
		check(t, expect.Locator(input).ToBeFocused())

		// Leaving accepts a whole label, ignoring accents, and drops the rest.
		check(t, input.Fill("austria"))
		check(t, input.Blur())
		check(t, expect.Locator(value).ToHaveValue("at"))
		check(t, expect.Locator(input).ToHaveValue("Áustria"))
		check(t, input.Fill("nowhere"))
		check(t, input.Blur())
		check(t, expect.Locator(value).ToHaveValue(""))
		check(t, expect.Locator(input).ToHaveValue(""))
	})
}

func TestRemoteCombobox(t *testing.T) {
	swapped(t, func(t *testing.T, page playwright.Page) {
		input := role(page, "combobox", "City")
		list := role(page, "listbox", "City")

		check(t, input.PressSequentially("r"))
		check(t, expect.Locator(list.GetByRole("option")).ToHaveCount(2))
		check(t, input.PressSequentially("io"))
		check(t, expect.Locator(list.GetByRole("option")).ToHaveCount(1))
		keys(t, page, "ArrowDown", "Enter")
		check(t, expect.Locator(input).ToHaveValue("Rio de Janeiro"))
		check(t, expect.Locator(page.Locator("input[type=hidden][name=city]")).ToHaveValue("rio de janeiro"))
	})
}

func TestFileField(t *testing.T) {
	page := visit(t, "")
	input := page.GetByLabel("Photo")
	check(t, input.SetInputFiles([]playwright.InputFile{{Name: "me.png", MimeType: "image/png", Buffer: []byte("png")}}))
	count, err := input.Evaluate("element => element.files.length", nil)
	check(t, err)
	if count != 1 {
		t.Errorf("files = %v", count)
	}
}
