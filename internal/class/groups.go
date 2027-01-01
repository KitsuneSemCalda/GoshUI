package class

import (
	"slices"
	"strings"
)

// overrides lists the groups a shorthand replaces besides its own.
var overrides = map[string][]string{
	"m":         {"mx", "my", "mt", "mr", "mb", "ml", "ms", "me"},
	"mx":        {"mr", "ml", "ms", "me"},
	"my":        {"mt", "mb"},
	"gap":       {"gap-x", "gap-y"},
	"p":         {"px", "py", "pt", "pr", "pb", "pl", "ps", "pe"},
	"px":        {"pr", "pl", "ps", "pe"},
	"py":        {"pt", "pb"},
	"size":      {"w", "h"},
	"rounded":   {"rounded-t", "rounded-r", "rounded-b", "rounded-l"},
	"font-size": {"leading"},
	"border-w":  {"border-w-x", "border-w-y", "border-w-t", "border-w-r", "border-w-b", "border-w-l"},
}

// exact maps utilities that take no value to their group.
var exact = map[string]string{
	"block": "display", "inline-block": "display", "inline": "display",
	"flex": "display", "inline-flex": "display", "grid": "display",
	"inline-grid": "display", "contents": "display", "hidden": "display",

	"flex-row": "direction", "flex-row-reverse": "direction",
	"flex-col": "direction", "flex-col-reverse": "direction",

	"underline": "decoration-line", "no-underline": "decoration-line",
	"line-through": "decoration-line", "overline": "decoration-line",

	"flex-wrap": "flex-wrap", "flex-nowrap": "flex-wrap", "flex-wrap-reverse": "flex-wrap",

	"object-cover": "object-fit", "object-contain": "object-fit", "object-fill": "object-fit",
	"object-none": "object-fit", "object-scale-down": "object-fit",

	"rounded": "rounded", "border": "border-w", "outline": "outline-w",
	"outline-none": "outline-style", "outline-hidden": "outline-style",
	"outline-solid": "outline-style", "outline-dashed": "outline-style",
}

// prefixes maps utilities whose group does not depend on the value. Longer
// prefixes come before the shorter ones they start with.
var prefixes = []struct{ prefix, group string }{
	{"gap-x-", "gap-x"}, {"gap-y-", "gap-y"}, {"gap-", "gap"},
	{"items-", "items"},
	{"justify-items-", "justify-items"}, {"justify-self-", "justify-self"},
	{"justify-", "justify"},
	{"px-", "px"}, {"py-", "py"}, {"pt-", "pt"}, {"pr-", "pr"},
	{"pb-", "pb"}, {"pl-", "pl"}, {"ps-", "ps"}, {"pe-", "pe"}, {"p-", "p"},
	{"min-w-", "min-w"}, {"min-h-", "min-h"}, {"max-w-", "max-w"}, {"max-h-", "max-h"},
	{"size-", "size"}, {"w-", "w"}, {"h-", "h"},
	{"rounded-t-", "rounded-t"}, {"rounded-r-", "rounded-r"},
	{"rounded-b-", "rounded-b"}, {"rounded-l-", "rounded-l"},
	{"leading-", "leading"},
	{"mx-", "mx"}, {"my-", "my"}, {"mt-", "mt"}, {"mr-", "mr"},
	{"mb-", "mb"}, {"ml-", "ml"}, {"ms-", "ms"}, {"me-", "me"}, {"m-", "m"},
	{"grid-cols-", "grid-cols"},
	{"cursor-", "cursor"},
	{"aspect-", "aspect"},
	{"opacity-", "opacity"},
	{"outline-offset-", "outline-offset"},
}

var (
	textSizes = []string{"xs", "sm", "base", "lg", "xl", "2xl", "3xl", "4xl", "5xl", "6xl", "7xl", "8xl", "9xl"}
	textOther = []string{"left", "center", "right", "justify", "start", "end", "wrap", "nowrap", "balance", "pretty", "ellipsis", "clip"}
	weights   = []string{"thin", "extralight", "light", "normal", "medium", "semibold", "bold", "extrabold", "black"}
	borders   = []string{"solid", "dashed", "dotted", "double", "hidden", "none", "collapse", "separate"}
)

// groupOf returns the conflict group of a utility, or "" if it is unknown.
func groupOf(utility string) string {
	utility = strings.TrimPrefix(utility, "-")
	if group, ok := exact[utility]; ok {
		return group
	}
	for _, p := range prefixes {
		if strings.HasPrefix(utility, p.prefix) {
			return p.group
		}
	}

	kind, value, ok := strings.Cut(utility, "-")
	if !ok {
		return ""
	}
	switch kind {
	case "rounded":
		// Single corners and logical sides are left alone.
		if slices.Contains([]string{"t", "r", "b", "l"}, value) {
			return "rounded-" + value
		}
		if slices.Contains([]string{"none", "xs", "sm", "md", "lg", "xl", "2xl", "3xl", "4xl", "full"}, value) {
			return "rounded"
		}
	case "text":
		return textGroup(value)
	case "font":
		if slices.Contains(weights, value) {
			return "font-weight"
		}
	case "bg":
		return bgGroup(value)
	case "border":
		return borderGroup(value)
	case "outline":
		if isNumber(value) {
			return "outline-w"
		}
		return colorGroup("outline-color", value)
	}
	return ""
}

func textGroup(value string) string {
	size, _, _ := strings.Cut(value, "/") // text-sm/6 also sets the line height.
	switch {
	case slices.Contains(textSizes, size), isLength(value):
		return "font-size"
	case slices.Contains(textOther, value), strings.HasPrefix(value, "shadow"):
		return ""
	}
	return colorGroup("text-color", value)
}

func bgGroup(value string) string {
	for _, image := range []string{"linear-", "radial", "conic", "gradient-", "none", "[url("} {
		if strings.HasPrefix(value, image) {
			return "bg-image"
		}
	}
	for _, other := range []string{"cover", "contain", "auto", "center", "top", "bottom", "left", "right",
		"repeat", "no-repeat", "fixed", "local", "scroll", "clip-", "origin-", "blend-", "position-", "size-"} {
		if strings.HasPrefix(value, other) {
			return ""
		}
	}
	return colorGroup("bg-color", value)
}

func borderGroup(value string) string {
	if isNumber(value) || isLength(value) {
		return "border-w"
	}
	side, width, _ := strings.Cut(value, "-")
	if slices.Contains([]string{"x", "y", "t", "r", "b", "l"}, side) {
		if width == "" || isNumber(width) || isLength(width) {
			return "border-w-" + side
		}
		return ""
	}
	if slices.Contains(borders, value) || strings.HasPrefix(value, "spacing-") {
		return ""
	}
	return colorGroup("border-color", value)
}

// colorGroup accepts a value as a color unless it is an arbitrary value or
// variable that could stand for something else.
func colorGroup(group, value string) string {
	if strings.HasPrefix(value, "[") && !strings.HasPrefix(value, "[#") &&
		!strings.HasPrefix(value, "[rgb") && !strings.HasPrefix(value, "[hsl") &&
		!strings.HasPrefix(value, "[oklch") {
		return ""
	}
	if strings.HasPrefix(value, "(") {
		return ""
	}
	return group
}

func isNumber(value string) bool {
	return value != "" && strings.Trim(value, "0123456789.") == ""
}

// isLength reports whether value is an arbitrary length, such as [3px].
func isLength(value string) bool {
	inner, ok := strings.CutPrefix(value, "[")
	if !ok {
		return false
	}
	inner, _, _ = strings.Cut(inner, "]")
	for _, unit := range []string{"px", "rem", "em", "%", "vh", "vw", "ch"} {
		if number, found := strings.CutSuffix(inner, unit); found && isNumber(number) {
			return true
		}
	}
	return false
}
