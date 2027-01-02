package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestShell(t *testing.T) {
	for name, test := range map[string]struct {
		component templ.Component
		want      []string
	}{
		"icon trigger": {
			DialogTrigger("menu", ButtonProps{IconLabel: "Open menu"}),
			[]string{`aria-label="Open menu"`, `command="show-modal"`, `<span class="gosh-icon" aria-hidden="true">`},
		},
		"small icon": {IconButton("Add", ButtonProps{Size: ButtonSm}), []string{"min-h-control-sm", "min-w-control-sm px-0"}},
		"icon override": {
			IconButton("Add", ButtonProps{Class: "min-w-16"}), []string{"px-0 min-w-16"},
		},
		"spinning icon": {IconButton("Add", ButtonProps{Indicator: true}), []string{"htmx-indicator"}},
		"start drawer": {
			Dialog(DialogProps{ID: "a", Title: "A", Placement: PlacementStart}),
			[]string{`class="gosh-dialog gosh-drawer gosh-drawer-start"`},
		},
		"bottom drawer": {
			Dialog(DialogProps{ID: "a", Title: "A", Placement: PlacementBottom}),
			[]string{`class="gosh-dialog gosh-drawer-bottom"`},
		},
		"group": {
			ButtonGroup(ButtonGroupProps{Label: "View", Class: "self-end", Attrs: templ.Attributes{"id": "v"}}),
			[]string{`role="group"`, `aria-label="View"`, `id="v"`, "self-end", "<p>x</p>"},
		},
		"skip target": {
			SkipNav(SkipNavProps{Target: "content", Label: "Pular"}), []string{`href="#content"`, ">Pular</a>"},
		},
	} {
		got := render(t, test.component)
		for _, want := range test.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %q in %s", name, want, got)
			}
		}
	}
}

func TestInvalidShellProps(t *testing.T) {
	named := templ.Attributes{"Aria-Label": "other"}
	for name, component := range map[string]templ.Component{
		"icon without label": IconButton("", ButtonProps{}),
		"blank label":        Button(ButtonProps{IconLabel: " "}),
		"two names":          IconButton("A", ButtonProps{Attrs: named}),
		"close size":         CloseButton(CloseButtonProps{Size: 9}),
		"close name":         CloseButton(CloseButtonProps{Attrs: named}),
		"group label":        ButtonGroup(ButtonGroupProps{}),
		"group role":         ButtonGroup(ButtonGroupProps{Label: "A", Attrs: templ.Attributes{"role": "toolbar"}}),
		"skip target":        SkipNav(SkipNavProps{Target: "a b"}),
		"skip href":          SkipNav(SkipNavProps{Attrs: templ.Attributes{"HREF": "//evil.test"}}),
		"menu icon":          Menu(MenuProps{ID: "a", Label: "A", Items: []MenuItem{{Label: "a"}}, Button: ButtonProps{IconLabel: "A"}}),
		"copy icon":          CopyButton(CopyButtonProps{Text: "a", Button: ButtonProps{IconLabel: "A"}}),
		"placement":          Dialog(DialogProps{ID: "a", Title: "A", Placement: 9}),
	} {
		var out strings.Builder
		if err := component.Render(context.Background(), &out); err == nil || out.Len() != 0 {
			t.Errorf("%s: rendered %q", name, out.String())
		}
	}
}
