package ui

import (
	"errors"
	"strings"

	"github.com/a-h/templ"
)

// Optional behavior shared by several components: HTMX for what comes from the
// server, and the Alpine.js components of theme.Script for what stays in the
// browser.

// lazyAttributes make HTMX load source into an element the first time it is
// shown, or as soon as the page loads when it starts visible.
func lazyAttributes(source string, visible bool) templ.Attributes {
	trigger := "gosh:show"
	if visible {
		trigger = "load, gosh:show"
	}
	return templ.Attributes{
		"data-gosh-pending": true,
		"hx-get":            source,
		"hx-trigger":        trigger,
		"hx-target":         "this",
		"hx-swap":           "innerHTML",
		"hx-sync":           "this:drop",
		"hx-push-url":       "false",
	}
}

// replacingAttributes are what addReplacement sets.
var replacingAttributes = []string{"hx-get", "hx-trigger", "hx-target", "hx-swap", "hx-push-url"}

// addReplacement makes HTMX replace the element with the answer of source.
func addReplacement(attrs templ.Attributes, source, trigger string) {
	attrs["hx-get"] = source
	attrs["hx-trigger"] = trigger
	attrs["hx-target"] = "this"
	attrs["hx-swap"] = "outerHTML"
	attrs["hx-push-url"] = "false"
}

// checkValidation reports attributes that ValidateURL would overwrite.
func checkValidation(url string, attrs templ.Attributes) error {
	if url == "" {
		return nil
	}
	return checkReserved(attrs, "hx-post", "hx-trigger", "hx-target", "hx-swap")
}

// addValidation makes HTMX post the control with id when it changes, and
// replace its field with the answer.
func addValidation(attrs templ.Attributes, url, id string) {
	if url == "" {
		return
	}
	attrs["hx-post"] = url
	attrs["hx-trigger"] = "change"
	attrs["hx-target"] = "#" + id + "-field"
	attrs["hx-swap"] = "outerHTML"
}

// hasRequest reports whether attrs make the element call the server.
func hasRequest(attrs templ.Attributes) bool {
	for name := range attrs {
		switch strings.TrimPrefix(strings.ToLower(name), "data-") {
		case "hx-get", "hx-post", "hx-put", "hx-patch", "hx-delete":
			return true
		}
	}
	return false
}

var errPasswordValidation = errors.New("ValidateURL would clear a password; validate it with the form")
