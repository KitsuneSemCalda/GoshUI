package ui

import (
	"errors"
	"regexp"
	"strings"
)

// otherSite matches an address that leaves the site: with a scheme of the web,
// or starting with two slashes.
var otherSite = regexp.MustCompile(`(?i)^(https?:|ftps?:|//)`)

// isExternal reports whether a browser would take href to another site. Like
// browsers, it ignores surrounding spaces and controls and any tab or line
// break, and reads a backslash as a slash.
func isExternal(href string) bool {
	href = strings.TrimFunc(href, func(r rune) bool { return r <= ' ' })
	href = strings.NewReplacer("\t", "", "\n", "", "\r", "", `\`, "/").Replace(href)
	return otherSite.MatchString(href)
}

// externalRel keeps the other site from reaching this window or learning the
// address it came from.
const externalRel = "noopener noreferrer"

// checkExternal requires a link to another site to say so. The message leaves
// the address out, since it may hold user data.
func checkExternal(href string, external bool) error {
	if !external && isExternal(href) {
		return errors.New("the address leads to another site; set External if that is intended")
	}
	return nil
}
