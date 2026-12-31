package theme

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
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
	colors := map[string]string{}
	for _, m := range regexp.MustCompile(`--gosh-color-([a-z-]+): #([0-9a-f]{6});`).FindAllStringSubmatch(string(css), -1) {
		colors[m[1]] = m[2]
	}
	// Mirrors the color-mix of --gosh-color-primary-hover.
	colors["primary-hover"] = mix(t, colors["primary"], colors["background"], 0.85)

	pairs := []struct {
		front, back string
		minimum     float64
	}{
		{"foreground", "background", 4.5},
		{"foreground", "surface", 4.5},
		{"on-primary", "primary", 4.5},
		{"on-primary", "primary-hover", 4.5},
		{"border", "background", 3},
		{"focus", "background", 3},
		{"focus", "surface", 3},
		{"danger", "background", 4.5},
		{"danger", "surface", 4.5},
	}
	for _, pair := range pairs {
		if colors[pair.front] == "" || colors[pair.back] == "" {
			t.Fatalf("missing color in %v", pair)
		}
		a, b := luminance(t, colors[pair.front]), luminance(t, colors[pair.back])
		if ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05); ratio < pair.minimum {
			t.Errorf("%s on %s: contrast %.2f, want at least %.1f", pair.front, pair.back, ratio, pair.minimum)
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
