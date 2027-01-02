package ui

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestIcon(t *testing.T) {
	assertContains(t, Icon(IconProps{}), `viewBox="0 0 24 24"`, `focusable="false"`, `aria-hidden="true"`, `fill="currentColor"`, `size-5`, `<p>x</p></svg>`)
	assertContains(t, Icon(IconProps{Label: "Done", Size: SizeLg, ViewBox: "0 0 16 16", Class: "size-10"}), `role="img"`, `aria-label="Done"`, `viewBox="0 0 16 16"`, `size-10`)
	html := render(t, Icon(IconProps{Attrs: templ.Attributes{"Fill": "none", "stroke": "currentColor"}}))
	if strings.Contains(html, `fill="currentColor"`) || strings.Contains(html, "aria-label") {
		t.Errorf("unexpected attribute in %s", html)
	}
}

func TestField(t *testing.T) {
	props := FieldProps{ID: "time", Name: "time", Label: "Time", Help: "Local", Error: "Late", Required: true, Disabled: true, ValidateURL: "/time", Class: "gap-4", Attrs: templ.Attributes{"data-x": "1"}}
	assertContains(t, Field(props), `id="time-field"`, `class="flex flex-col gap-4"`, `data-x="1"`, `for="time"`, `<p>x</p>`, `id="time-help"`, `id="time-error" role="alert"`)

	control := props.ControlAttributes()
	for name, want := range map[string]any{
		"id": "time", "name": "time", "required": true, "disabled": true,
		"aria-describedby": "time-help time-error", "aria-invalid": "true",
		"hx-post": "/time", "hx-target": "#time-field", "hx-swap": "outerHTML", "hx-trigger": "change",
	} {
		if control[name] != want {
			t.Errorf("%s = %v, want %v", name, control[name], want)
		}
	}
	if _, found := control["class"]; found {
		t.Error("the control keeps its own class")
	}
}

func TestPieAndStyledSelect(t *testing.T) {
	parts := []ChartPoint{{"A", 3}, {"B", 1}}
	assertContains(t, PieChart(DonutChartProps{Label: "Disk", Points: parts}), `class="gosh-donut gosh-pie"`, `r="8"`, `stroke-dasharray="74.2 100"`)
	// A single part is a whole disk.
	assertContains(t, PieChart(DonutChartProps{Label: "Disk", Points: parts[:1]}), `stroke-dasharray="100 100"`)
	props := SelectFieldProps{ID: "a", Name: "a", Label: "a", Options: []Option{{Value: "a", Label: "a"}}, Styled: true}
	assertContains(t, SelectField(props), `class="gosh-input gosh-select"`)
}

func TestInvalidNewComponents(t *testing.T) {
	for name, component := range map[string]templ.Component{
		"icon size":     Icon(IconProps{Size: 9}),
		"icon role":     Icon(IconProps{Attrs: templ.Attributes{"ARIA-Hidden": "false"}}),
		"icon class":    Icon(IconProps{Attrs: templ.Attributes{"class": 1}}),
		"field id":      Field(FieldProps{ID: "a b", Name: "a", Label: "a"}),
		"field label":   Field(FieldProps{ID: "a", Name: "a"}),
		"field name":    Field(FieldProps{ID: "a", Label: "a"}),
		"field attr id": Field(FieldProps{ID: "a", Name: "a", Label: "a", Attrs: templ.Attributes{"id": "b"}}),
		"field hx":      Field(FieldProps{ID: "a", Name: "a", Label: "a", ValidateURL: "/a", Attrs: templ.Attributes{"hx-target": "body"}}),
		"pie empty":     PieChart(DonutChartProps{Label: "a"}),
	} {
		if err := component.Render(context.Background(), io.Discard); err == nil {
			t.Errorf("%s: rendered", name)
		}
	}
}
