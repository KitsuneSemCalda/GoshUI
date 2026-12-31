package theme

import (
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

// TestContrast checks the text color pairs of the components against WCAG AA.
func TestContrast(t *testing.T) {
	css, err := os.ReadFile("goshui.css")
	if err != nil {
		t.Fatal(err)
	}
	colors := map[string]string{"white": "ffffff"}
	for _, m := range regexp.MustCompile(`--color-([a-z-]+): #([0-9a-f]{6});`).FindAllStringSubmatch(string(css), -1) {
		colors[m[1]] = m[2]
	}

	pairs := [][2]string{
		{"primary-fg", "primary"},
		{"primary-fg", "primary-hover"},
		{"primary", "white"},
		{"primary", "primary-subtle"},
	}
	for _, pair := range pairs {
		if colors[pair[0]] == "" || colors[pair[1]] == "" {
			t.Fatalf("missing color in %v", pair)
		}
		a, b := luminance(t, colors[pair[0]]), luminance(t, colors[pair[1]])
		if ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05); ratio < 4.5 {
			t.Errorf("%s on %s: contrast %.2f, want at least 4.5", pair[0], pair[1], ratio)
		}
	}
}
