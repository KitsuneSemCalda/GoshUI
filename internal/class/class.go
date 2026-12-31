// Package class merges Tailwind CSS class lists.
//
// It is deliberately small: it resolves conflicts only between the utilities
// GoshUI components set. A class it does not recognize is always kept, so the
// failure mode is a conflict left in place, never a class wrongly dropped.
package class

import (
	"slices"
	"strings"
)

// Merge joins class lists, letting later classes replace earlier conflicting
// ones. The surviving classes keep the order in which they were given.
func Merge(lists ...string) string {
	input := strings.Fields(strings.Join(lists, " "))
	output := make([]string, 0, len(input))
	taken := map[string]bool{}

	for _, name := range slices.Backward(input) {
		scope, utility := split(name)
		group := groupOf(utility)
		if group == "" {
			group = "=" + utility // Only an identical class replaces it.
		}
		if taken[scope+group] {
			continue
		}
		taken[scope+group] = true
		for _, covered := range overrides[group] {
			taken[scope+covered] = true
		}
		output = append(output, name)
	}

	slices.Reverse(output)
	return strings.Join(output, " ")
}

// split separates the variants and importance of a class from its utility.
// Classes only conflict when both are the same.
func split(name string) (scope, utility string) {
	depth, start := 0, 0
	for i, r := range name {
		switch r {
		case '[', '(':
			depth++
		case ']', ')':
			depth--
		case ':':
			if depth == 0 {
				start = i + 1
			}
		}
	}
	scope, utility = name[:start], name[start:]
	if trimmed := strings.TrimSuffix(strings.TrimPrefix(utility, "!"), "!"); trimmed != utility {
		scope, utility = scope+"!", trimmed
	}
	return scope, utility
}
