// Package class merges Tailwind CSS class lists.
package class

import (
	"slices"
	"strings"

	"github.com/Oudwins/tailwind-merge-go/pkg/twmerge"
)

// stackSpacing lists the --spacing-stack-* tokens declared in theme/goshui.css.
var stackSpacing = []string{"xs", "sm", "md", "lg", "xl"}

var merge = twmerge.CreateTwMerge(config(), nil)

// config teaches the merger about the GoshUI tokens. Without it, a caller's
// gap-2 would not replace a component's gap-stack-md.
func config() *twmerge.TwMergeConfig {
	cfg := twmerge.MakeDefaultConfig()
	gap := cfg.ClassGroups.NextPart["gap"]
	gap.NextPart["stack"] = stackPart("gap")
	for axis, group := range map[string]string{"x": "gap-x", "y": "gap-y"} {
		part := gap.NextPart[axis]
		part.NextPart = map[string]twmerge.ClassPart{"stack": stackPart(group)}
		gap.NextPart[axis] = part
	}
	return cfg
}

func stackPart(group string) twmerge.ClassPart {
	sizes := make(map[string]twmerge.ClassPart, len(stackSpacing))
	for _, size := range stackSpacing {
		sizes[size] = twmerge.ClassPart{ClassGroupId: group}
	}
	return twmerge.ClassPart{NextPart: sizes}
}

// Merge joins class lists, letting later classes replace earlier conflicting
// ones. The surviving classes keep the order in which they were given.
func Merge(lists ...string) string {
	input := strings.Fields(strings.Join(lists, " "))
	if len(input) == 0 {
		return ""
	}

	// The library returns classes in random map order, so it is only used to
	// decide which classes survive.
	keep := make(map[string]bool, len(input))
	for _, name := range strings.Fields(merge(strings.Join(input, " "))) {
		keep[name] = true
	}

	output := make([]string, 0, len(keep))
	for _, name := range slices.Backward(input) {
		if keep[name] {
			output = append(output, name)
			delete(keep, name)
		}
	}
	slices.Reverse(output)
	return strings.Join(output, " ")
}
