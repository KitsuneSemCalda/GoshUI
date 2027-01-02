package qr

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// decode reads a code with zbarimg, an independent implementation.
func decode(t *testing.T, c *Code) []byte {
	t.Helper()
	const scale, margin = 3, 4
	side := (c.Size + 2*margin) * scale
	picture := image.NewGray(image.Rect(0, 0, side, side))
	for y := range side {
		for x := range side {
			mx, my := x/scale-margin, y/scale-margin
			shade := color.Gray{Y: 255}
			if mx >= 0 && my >= 0 && mx < c.Size && my < c.Size && c.Dark(mx, my) {
				shade.Y = 0
			}
			picture.SetGray(x, y, shade)
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "code.png")
	if err := os.WriteFile(file, encoded.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("zbarimg", "--quiet", "--raw", "--oneshot", "-Sbinary", file).Output()
	if err != nil {
		t.Fatalf("zbarimg: %v", err)
	}
	return out
}

// Every version and level is read back, which checks the tables.
func TestDecodes(t *testing.T) {
	if _, err := exec.LookPath("zbarimg"); err != nil {
		t.Skip("zbarimg is not installed")
	}
	for level := Low; level <= High; level++ {
		for version := 1; version <= 40; version++ {
			t.Run(strconv.Itoa(int(level))+"/"+strconv.Itoa(version), func(t *testing.T) {
				// As much as the version holds.
				size := dataCodewords(version, level) - (4+countBits(version)+7)/8
				data := []byte(strings.Repeat("https://go.dev/x?q=7&", size/21+1)[:size])
				code, err := Encode(data, level)
				if err != nil {
					t.Fatal(err)
				}
				if want := version*4 + 17; code.Size != want {
					t.Fatalf("size = %d, want %d", code.Size, want)
				}
				if got := decode(t, code); !bytes.Equal(got, data) {
					t.Errorf("read %q", got)
				}
			})
		}
	}
}

func TestLimits(t *testing.T) {
	// The largest version holds 2953 bytes at the lowest level.
	if _, err := Encode(make([]byte, 2953), Low); err != nil {
		t.Error(err)
	}
	if _, err := Encode(make([]byte, 2954), Low); err == nil {
		t.Error("accepted more than fits")
	}
	if _, err := Encode(nil, High+1); err == nil {
		t.Error("accepted an unknown level")
	}
}
