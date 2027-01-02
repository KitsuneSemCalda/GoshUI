package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
)

func TestComposition(t *testing.T) {
	assertContains(t, InputField(InputFieldProps{ID: "a", Name: "a", Label: "A", Prefix: "R$", Suffix: ".00", Help: "h", Action: Button(ButtonProps{})}),
		`class="gosh-input-group"`, `<span class="gosh-addon" id="a-prefix">R$</span>`, `aria-describedby="a-prefix a-suffix a-help"`, "<button")
	assertContainsNone(t, InputField(InputFieldProps{ID: "a", Name: "a", Label: "A"}), "gosh-input-group", "aria-describedby")

	assertContains(t, Toggle(ToggleProps{ID: "b", Name: "bold", Label: "Bold", Checked: true}),
		`id="b-field"`, `type="checkbox"`, `value="on"`, "checked", "<span>Bold</span>")
	assertContains(t, Toggle(ToggleProps{ID: "b", Name: "bold", Label: "Bold", Icon: true, ValidateURL: "/v"}),
		`aria-label="Bold"`, `aria-hidden="true"`, "<p>x</p>", `hx-post="/v"`, `hx-target="#b-field"`)

	assertContains(t, ToggleGroup(CheckboxGroupProps{ID: "f", Name: "f", Label: "F", Max: 1, Values: []string{"a"}, Options: []Option{{Value: "a", Label: "A"}}}),
		"<legend", `class="gosh-segment"`, `class="gosh-overlaid"`, `data-max="1"`, `x-data="goshChecks"`)

	assertContains(t, LinkBox(BoxProps{As: AsArticle}), `<article class="gosh-link-box"`)
	assertContains(t, LinkOverlay(LinkProps{Href: "/a"}), `href="/a"`, `class="gosh-link gosh-link-overlay"`)
	assertContainsNone(t, LinkOverlay(LinkProps{Href: "javascript:x()"}), "javascript:")
}

func TestAppNavigation(t *testing.T) {
	items := []NavItem{{Label: "Home", Href: "/"}, {Label: "Docs", Href: "/docs", Current: true}}
	assertContains(t, Navbar(NavbarProps{ID: "main-nav", Items: items, Brand: templ.Raw("Acme")}),
		"<header", `popovertarget="main-nav"`, `id="main-nav" popover aria-label="Main"`, `aria-current="page"`, "Acme", "<p>x</p>")
	assertContains(t, Sidebar(SidebarProps{ID: "side", Sections: []NavSection{{Title: "Team", Items: items}, {Items: items}}}),
		`popovertarget="side"`, `aria-labelledby="side-section-0"`, `id="side-section-0">Team</p>`, `aria-label="Sidebar"`)
	assertContains(t, ColorModeButton(ColorModeButtonProps{Mode: ColorModeDark}),
		`data-mode="dark"`, ">Theme: dark</button>", "hidden", `x-data="goshColorMode"`)

	request := httptest.NewRequest("GET", "/", nil)
	if got := ColorModeFrom(request, ColorModeSystem); got != ColorModeSystem {
		t.Errorf("without a cookie: %v", got)
	}
	for value, want := range map[string]ColorMode{"dark": ColorModeDark, "light": ColorModeLight, `"><script>`: ColorModeSystem, "DARK": ColorModeSystem} {
		request := httptest.NewRequest("GET", "/", nil)
		request.AddCookie(&http.Cookie{Name: "gosh-theme", Value: value})
		if got := ColorModeFrom(request, ColorModeSystem); got != want {
			t.Errorf("cookie %q: %v", value, got)
		}
	}
}

func TestEntries(t *testing.T) {
	assertContains(t, ColorPicker(ColorPickerProps{ID: "c", Name: "c", Label: "C", Value: "#AABBCC", Swatches: []string{"#ff0000"}}),
		`type="color"`, `value="#aabbcc"`, `data-color="#ff0000"`, `fill="#ff0000"`, `aria-label="Suggested colors"`)
	assertContains(t, FileField(FileFieldProps{ID: "f", Name: "f", Label: "F", Dropzone: true, MaxSize: 1}),
		"gosh-dropzone", `x-data="goshDrop"`, `x-data="goshFile"`, "drop it here")
	assertContainsNone(t, FileField(FileFieldProps{ID: "f", Name: "f", Label: "F"}), "gosh-dropzone", "goshDrop")
	assertContains(t, SignaturePad(SignaturePadProps{ID: "s", Name: "sign", Label: "Sign", Value: "M1 2L3 4", Error: "Again"}),
		`viewBox="0 0 600 200"`, `d="M1 2L3 4"`, `type="hidden" name="sign" value="M1 2L3 4"`, `aria-labelledby="s-label"`, `aria-describedby="s-error"`, "data-invalid")
	assertContainsNone(t, SignaturePad(SignaturePadProps{ID: "s", Name: "s", Label: "S", Disabled: true}), ">Clear<")

	assertContains(t, SignaturePad(SignaturePadProps{ID: "s", Name: "sign", Label: "Sign", Typed: true, TypedValue: "Ana", Error: "Again"}),
		`<label for="s-typed">Or type your full name</label>`, `name="sign-typed"`, `value="Ana"`, `id="s-typed"`, `aria-invalid="true"`)
	assertContainsNone(t, SignaturePad(SignaturePadProps{ID: "s", Name: "sign", Label: "Sign"}), "sign-typed")

	people := []AvatarProps{{Name: "Ana Souza"}, {Name: "Bo Lima"}, {Name: "Cy Reis"}}
	assertContains(t, AvatarGroup(AvatarGroupProps{Label: "Team", Avatars: people, Max: 1}),
		`aria-label="Team"`, `aria-label="Ana Souza"`, `aria-label="2 more">+2</span>`, "gosh-avatar gosh-avatar-more size-control-md")
	assertContainsNone(t, AvatarGroup(AvatarGroupProps{Label: "Team", Avatars: people}), "gosh-avatar-more")
}

func TestSignatureValues(t *testing.T) {
	for _, value := range []string{"", "M0 0L0 0", "M600 200L1 2L3 4M5 6L7 8"} {
		if err := ValidateSignature(value); err != nil {
			t.Errorf("%q: %v", value, err)
		}
	}
	for _, value := range []string{"M1 2", "L1 2", "M1 2L3 4Z", "M-1 2L3 4", "M1000 2L3 4", `M1 2L3 4"/>`, " ", "M1,2L3,4",
		strings.Repeat("M1 2L3 4", 20000)} {
		if ValidateSignature(value) == nil {
			t.Errorf("accepted %.40q", value)
		}
	}
}

func TestUtility(t *testing.T) {
	for _, test := range []struct {
		value  float64
		format NumberFormat
		want   string
	}{
		{0, NumberFormat{}, "0"},
		{1234567, NumberFormat{}, "1,234,567"},
		{-1234.5, NumberFormat{Decimals: 2, Group: ".", Point: ",", Prefix: "R$ "}, "-R$ 1.234,50"},
		{-0.001, NumberFormat{Decimals: 2}, "0.00"},
		{1234, NumberFormat{NoGroup: true, Suffix: "%"}, "1234%"},
		{100, NumberFormat{}, "100"},
	} {
		if got := FormatNumber(test.value, test.format); got != test.want {
			t.Errorf("FormatNumber(%v) = %q, want %q", test.value, got, test.want)
		}
	}
	for size, want := range map[int64]string{0: "0 B", 999: "999 B", 1000: "1 kB", 1500: "1.5 kB", 999_999: "1 MB", -2_000_000: "-2 MB", 1 << 62: "4.6 EB"} {
		if got := FormatBytes(size); got != want {
			t.Errorf("FormatBytes(%d) = %q, want %q", size, got, want)
		}
	}

	assertContains(t, Time(TimeProps{At: on(3, 4)}), `datetime="2027-03-04T00:00:00Z"`, ">4 March 2027</time>")
	assertContains(t, QRCode(QRCodeProps{Value: "https://go.dev", Label: "Site"}),
		`role="img"`, `aria-label="Site"`, `viewBox="0 0 29 29"`, `fill="#000000"`, "M4 4h7v1h-7z")
	assertContains(t, Marquee(MarqueeProps{Label: "News", Speed: MarqueeFast}),
		`class="gosh-marquee gosh-marquee-fast"`, `role="region"`, `aria-hidden="true" inert`, "<span>Pause</span>")
	assertContains(t, Timer(TimerProps{ID: "t", Label: "Left", Duration: time.Hour + 5*time.Second, Source: "/over"}),
		`data-seconds="3605"`, ">1:00:05</div>", `role="timer"`, `hx-get="/over"`, `hx-trigger="gosh:show"`)
	assertContainsNone(t, Timer(TimerProps{ID: "t", Label: "Up", CountUp: true}), "hx-get")
}

func TestInvalidNewProps(t *testing.T) {
	for name, component := range map[string]templ.Component{
		"toggle id":        Toggle(ToggleProps{ID: "a b", Name: "a", Label: "a"}),
		"toggle type":      Toggle(ToggleProps{ID: "a", Name: "a", Label: "a", Attrs: templ.Attributes{"type": "radio"}}),
		"toggles all":      ToggleGroup(CheckboxGroupProps{ID: "a", Name: "a", Label: "a", SelectAll: "All", Options: []Option{{Value: "a"}}}),
		"overlay href":     LinkOverlay(LinkProps{}),
		"navbar items":     Navbar(NavbarProps{ID: "a"}),
		"sidebar sections": Sidebar(SidebarProps{ID: "a"}),
		"mode":             ColorModeButton(ColorModeButtonProps{Mode: 9}),
		"color":            ColorPicker(ColorPickerProps{ID: "a", Name: "a", Label: "a", Value: "red"}),
		"swatch":           ColorPicker(ColorPickerProps{ID: "a", Name: "a", Label: "a", Swatches: []string{"#fff"}}),
		"signature":        SignaturePad(SignaturePadProps{ID: "a", Name: "a", Label: "a", Value: "M0 0Z"}),
		"typed value":      SignaturePad(SignaturePadProps{ID: "a", Name: "a", Label: "a", TypedValue: "a"}),
		"avatars":          AvatarGroup(AvatarGroupProps{Label: "a"}),
		"avatar max":       AvatarGroup(AvatarGroupProps{Label: "a", Max: -1, Avatars: []AvatarProps{{Name: "a"}}}),
		"time":             Time(TimeProps{}),
		"qr value":         QRCode(QRCodeProps{Label: "a"}),
		"qr label":         QRCode(QRCodeProps{Value: "a"}),
		"qr long":          QRCode(QRCodeProps{Value: strings.Repeat("secret", 500), Label: "a"}),
		"qr level":         QRCode(QRCodeProps{Value: "a", Label: "a", Level: 9}),
		"marquee":          Marquee(MarqueeProps{}),
		"timer duration":   Timer(TimerProps{ID: "a", Label: "a"}),
		"timer fraction":   Timer(TimerProps{ID: "a", Label: "a", Duration: time.Millisecond}),
		"timer source":     Timer(TimerProps{ID: "a", Label: "a", CountUp: true, Source: "/a"}),
	} {
		var out strings.Builder
		err := component.Render(context.Background(), &out)
		if err == nil || out.Len() != 0 {
			t.Errorf("%s: rendered %q", name, out.String())
		} else if strings.Contains(err.Error(), "secretsecret") {
			t.Errorf("%s: the error repeats the value", name)
		}
	}
}
