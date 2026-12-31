// Package theme ships the GoshUI design tokens in goshui.css and the script in
// goshui.js.
//
// The components import it so that "go mod vendor" copies both files into
// applications, which only vendors the directories of imported packages.
package theme

import _ "embed"

// Script is goshui.js: the Alpine.js components used by the interactive
// components, and a fallback that opens dialogs in browsers without the HTML
// command attribute. Applications serve it and load it before Alpine.js.
//
//go:embed goshui.js
var Script []byte
