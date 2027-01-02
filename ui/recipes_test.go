package ui

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// Every appearance and variant has classes for every palette, and every color
// they name is a token of the theme.
func TestRecipesAreComplete(t *testing.T) {
	css, err := os.ReadFile("../theme/goshui.css")
	if err != nil {
		t.Fatal(err)
	}
	colors := regexp.MustCompile(`\b(?:bg|text|border)-((?:on-)?(?:primary|danger|success|warning|info|foreground|background|surface|border|muted)(?:-subtle|-hover)?)\b`)
	check := func(name string, classes string) {
		if classes == "" {
			t.Errorf("%s has no classes", name)
		}
		for _, m := range colors.FindAllStringSubmatch(classes, -1) {
			if !strings.Contains(string(css), "--color-"+m[1]+":") {
				t.Errorf("%s: %s is not a token", name, m[0])
			}
		}
	}
	for appearance, byPalette := range appearances {
		for palette := range palettes {
			if palette != PaletteAuto {
				check("appearance "+string(rune('0'+appearance))+" palette "+string(rune('0'+palette)), byPalette[palette])
			}
		}
	}
	for variant := range buttonRecipes {
		for palette := range palettes {
			if variant == Danger && palette != PaletteAuto && palette != PaletteDanger {
				continue
			}
			check("variant "+string(rune('0'+variant))+" palette "+string(rune('0'+palette)), buttonColors(variant, palette))
		}
	}
}

func TestPalettesAndSizes(t *testing.T) {
	// The zero values render what the components always did.
	assertContains(t, Badge(BadgeProps{}), `class="gosh-badge border-info text-info"`)
	assertContains(t, Tag(TagProps{Label: "a"}), `class="gosh-tag"`)
	assertContains(t, Button(ButtonProps{}), "bg-primary text-on-primary hover:bg-primary-hover")

	assertContains(t, Button(ButtonProps{Palette: PaletteSuccess}), "bg-success text-on-success")
	assertContains(t, Button(ButtonProps{Variant: Subtle, Palette: PaletteDanger}), "bg-danger-subtle text-danger")
	assertContains(t, Button(ButtonProps{Variant: Plain}), "border-transparent text-foreground hover:underline")
	assertContains(t, Button(ButtonProps{Palette: PaletteInfo, Class: "bg-surface"}), "bg-surface")
	assertContainsNone(t, Button(ButtonProps{Palette: PaletteInfo, Class: "bg-surface"}), "bg-info ")
	assertContains(t, ButtonLink(LinkProps{Href: "/", Palette: PaletteWarning}, Outline, ButtonLg), "border-warning", "min-h-control-lg")
	assertContains(t, Link(LinkProps{Href: "/", Palette: PaletteDanger}), "text-danger")

	assertContains(t, Badge(BadgeProps{Status: StatusSuccess, Appearance: AppearanceSolid, Size: SizeSm}), "bg-success text-on-success px-1 text-xs")
	assertContains(t, Badge(BadgeProps{Palette: PaletteNeutral}), "border-border text-foreground")
	assertContains(t, Alert(AlertProps{Status: StatusDanger, Appearance: AppearanceSolid}), "gosh-alert-solid", "bg-danger", `role="alert"`)
	assertContains(t, Tag(TagProps{Label: "a", Appearance: AppearanceSubtle}), "bg-surface")
	assertContains(t, Avatar(AvatarProps{Name: "a", Appearance: AppearanceSolid, Palette: PalettePrimary, Size: SizeLg}), "bg-primary", "size-control-lg")
	assertContains(t, Spinner(SpinnerProps{Size: SizeLg}), `<span class="gosh-spinner size-8"`)

	for name, component := range map[string]templ.Component{
		"input":    InputField(InputFieldProps{ID: "a", Name: "a", Label: "a", Size: SizeSm}),
		"textarea": TextareaField(TextareaFieldProps{ID: "a", Name: "a", Label: "a", Size: SizeSm}),
		"select":   SelectField(SelectFieldProps{ID: "a", Name: "a", Label: "a", Size: SizeSm, Options: []Option{{Value: "a"}}}),
		"number":   NumberField(NumberFieldProps{ID: "a", Name: "a", Label: "a", Size: SizeSm, Max: 1}),
		"combobox": Combobox(ComboboxProps{ID: "a", Name: "a", Label: "a", Size: SizeSm, Options: []Option{{Value: "a", Label: "a"}}}),
	} {
		if got := render(t, component); !strings.Contains(got, "min-h-control-sm") {
			t.Errorf("%s: no small size in %s", name, got)
		}
	}
}

func TestInvalidRecipes(t *testing.T) {
	for name, component := range map[string]templ.Component{
		"palette":        Button(ButtonProps{Palette: 99}),
		"danger palette": Button(ButtonProps{Variant: Danger, Palette: PaletteSuccess}),
		"badge look":     Badge(BadgeProps{Appearance: 9}),
		"badge size":     Badge(BadgeProps{Size: 9}),
		"alert palette":  Alert(AlertProps{Palette: 99}),
		"tag look":       Tag(TagProps{Label: "a", Appearance: 9}),
		"avatar palette": Avatar(AvatarProps{Name: "a", Palette: 99}),
		"spinner size":   Spinner(SpinnerProps{Size: 9}),
		"link palette":   Link(LinkProps{Href: "/", Palette: 99}),
		"input size":     InputField(InputFieldProps{ID: "a", Name: "a", Label: "a", Size: 9}),
		"combobox size":  Combobox(ComboboxProps{ID: "a", Name: "a", Label: "a", Size: 9}),
		"download":       DownloadButton(DownloadButtonProps{Href: "/a", Variant: Danger, Palette: PaletteInfo}),
		"color mode":     ColorModeButton(ColorModeButtonProps{Palette: 99}),
	} {
		var out strings.Builder
		if err := component.Render(context.Background(), &out); err == nil || out.Len() != 0 {
			t.Errorf("%s: rendered %q", name, out.String())
		}
	}
}
