//go:build e2e

package e2e

import "testing"

// The other tests of the components page run under this policy and fail on any
// violation. Here the policy and the HTMX configuration are shown to be active.
func TestStrictPolicy(t *testing.T) {
	page := visit(t, "")
	blocked, err := page.Evaluate(`() => new Promise(resolve => {
		const script = document.createElement("script");
		script.textContent = "window.injected = true";
		document.body.append(script);
		setTimeout(() => resolve(!window.injected), 100);
	})`)
	// The blocked script is reported, which open() would count as a failure.
	check(t, err)
	if blocked != true {
		t.Error("an injected script ran")
	}
	settings, err := page.Evaluate("() => htmx.config.historyCacheSize === 0 && !htmx.config.allowEval")
	check(t, err)
	if settings != true {
		t.Error("the HTMX configuration was not applied")
	}
}

// HTMX must not leave copies of pages in the browser.
func TestNoPagesInLocalStorage(t *testing.T) {
	page := visit(t, "")
	_, err := page.Evaluate(`() => htmx.ajax("GET", "/components", {target: "body", push: "true"})`)
	check(t, err)
	settled(t, page, 1)
	stored, err := page.Evaluate("() => localStorage.length")
	check(t, err)
	if stored != 0 {
		t.Errorf("localStorage has %v entries", stored)
	}
}
