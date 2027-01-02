package theme

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func luminance(t *testing.T, hex string) float64 {
	t.Helper()
	n, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	channel := func(shift int) float64 {
		c := float64(n>>shift&0xff) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(16) + 0.7152*channel(8) + 0.0722*channel(0)
}

// TestContrast checks the color pairs of the default theme against WCAG AA:
// 4.5 for text and 3 for borders and focus indicators.
func TestContrast(t *testing.T) {
	css, err := os.ReadFile("goshui.css")
	if err != nil {
		t.Fatal(err)
	}
	// Each rule block that declares the background is one theme.
	blocks := regexp.MustCompile(`\{[^{}]*--gosh-color-background: #[^{}]*\}`).FindAllString(string(css), -1)
	if len(blocks) != 3 {
		t.Fatalf("found %d themes, want light, dark and system", len(blocks))
	}
	if strings.Join(strings.Fields(blocks[1]), " ") != strings.Join(strings.Fields(blocks[2]), " ") {
		t.Error("the dark and system themes differ")
	}

	pairs := []struct {
		front, back string
		minimum     float64
	}{
		{"on-primary", "primary", 4.5},
		{"on-primary", "primary-hover", 4.5},
		{"on-danger", "danger", 4.5},
		{"border", "background", 3},
		{"focus", "background", 3},
		{"focus", "surface", 3},
		{"foreground", "highlight", 4.5},
		{"on-success", "success", 4.5},
		{"on-warning", "warning", 4.5},
		{"on-info", "info", 4.5},
		{"background", "foreground", 4.5},
		{"foreground", "primary-subtle", 4.5},
	}
	// Each status color is also the text on its own tint.
	for _, name := range []string{"danger", "success", "warning", "info"} {
		pairs = append(pairs, struct {
			front, back string
			minimum     float64
		}{name, name + "-subtle", 4.5})
	}
	for _, text := range []string{"foreground", "muted", "danger", "success", "warning", "info"} {
		for _, back := range []string{"background", "surface"} {
			pairs = append(pairs, struct {
				front, back string
				minimum     float64
			}{text, back, 4.5})
		}
	}
	for i, block := range blocks[:2] {
		colors := map[string]string{}
		for _, m := range regexp.MustCompile(`--gosh-color-([a-z-]+): #([0-9a-f]{6});`).FindAllStringSubmatch(block, -1) {
			colors[m[1]] = m[2]
		}
		// Mirrors the color-mix of --gosh-color-primary-hover.
		colors["primary-hover"] = mix(t, colors["primary"], colors["background"], 0.85)
		colors["highlight"] = mix(t, colors["warning"], colors["background"], 0.25)

		for _, name := range []string{"primary", "danger", "success", "warning", "info"} {
			colors[name+"-subtle"] = mix(t, colors[name], colors["background"], 0.12)
		}

		// The shades of a Heatmap, under the color of the text on each.
		for shade, share := range []float64{0.15, 0.3, 0.75} {
			back := mix(t, colors["primary"], colors["background"], share)
			front := "foreground"
			if shade == 2 {
				front = "on-primary"
			}
			a, b := luminance(t, colors[front]), luminance(t, back)
			if ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05); ratio < 4.5 {
				t.Errorf("theme %d: %s on a shade of %.0f%%: contrast %.2f", i, front, share*100, ratio)
			}
		}

		for _, pair := range pairs {
			if colors[pair.front] == "" || colors[pair.back] == "" {
				t.Fatalf("theme %d: missing color in %v", i, pair)
			}
			a, b := luminance(t, colors[pair.front]), luminance(t, colors[pair.back])
			if ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05); ratio < pair.minimum {
				t.Errorf("theme %d: %s on %s: contrast %.2f, want at least %.1f", i, pair.front, pair.back, ratio, pair.minimum)
			}
		}
	}
}

// mix blends two sRGB colors, taking share of the first one.
func mix(t *testing.T, first, second string, share float64) string {
	t.Helper()
	a, errA := strconv.ParseUint(first, 16, 32)
	b, errB := strconv.ParseUint(second, 16, 32)
	if errA != nil || errB != nil {
		t.Fatalf("invalid colors %q and %q", first, second)
	}
	var mixed uint64
	for _, shift := range []int{16, 8, 0} {
		c := share*float64(a>>shift&0xff) + (1-share)*float64(b>>shift&0xff)
		mixed |= uint64(math.Round(c)) << shift
	}
	return fmt.Sprintf("%06x", mixed)
}
