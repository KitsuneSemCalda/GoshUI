package ui_test

import (
	"fmt"
	"net/http/httptest"
	"time"

	"github.com/KitsuneSemCalda/GoshUI/ui"
)

var extraItems = []ui.NavItem{{Label: "Home", Href: "/", Current: true}}

func ExampleToggle() {
	render(ui.Toggle(ui.ToggleProps{ID: "bold", Name: "bold", Label: "Bold"}))
	// Output:
	// <span class="flex-col gap-stack-xs inline-flex self-start" id="bold-field"><label class="gosh-toggle"><input class="gosh-overlaid" id="bold" name="bold" type="checkbox" value="on"> <span>Bold</span></label></span>
}

func ExampleToggleGroup() {
	render(ui.ToggleGroup(ui.CheckboxGroupProps{ID: "style", Name: "style", Label: "Style", Options: []ui.Option{{Value: "b", Label: "Bold"}}}))
	// Output:
	// <fieldset class="flex flex-col gap-stack-xs gosh-fieldset" id="style-field"><legend class="gosh-label">Style</legend><div class="gosh-segments"><label class="gosh-segment"><input class="gosh-overlaid" id="style-0" name="style" type="checkbox" value="b"> <span>Bold</span></label></div></fieldset>
}

func ExampleLinkBox() {
	render(ui.LinkBox(ui.BoxProps{}), ui.LinkOverlay(ui.LinkProps{Href: "/post"}))
	// Output:
	// <div class="gosh-link-box"><a href="/post" class="gosh-link gosh-link-overlay"></a></div>
}

func ExampleLinkOverlay() {
	render(ui.LinkOverlay(ui.LinkProps{Href: "/post"}))
	// Output:
	// <a href="/post" class="gosh-link gosh-link-overlay"></a>
}

func ExampleNavbar() {
	render(ui.Navbar(ui.NavbarProps{ID: "main-nav", Items: extraItems}))
	// Output:
	// <header class="gosh-navbar"><button type="button" class="gosh-button border-border text-foreground hover:bg-surface min-h-control-sm px-3 text-sm gosh-nav-toggle" popovertarget="main-nav">Menu</button><nav class="gosh-nav-panel gosh-navbar-links" id="main-nav" popover aria-label="Main"><ul class="gosh-nav-list"><li><a href="/" aria-current="page" class="gosh-nav-link">Home</a></li></ul></nav><div class="gosh-navbar-actions"></div></header>
}

func ExampleSidebar() {
	render(ui.Sidebar(ui.SidebarProps{ID: "side", Sections: []ui.NavSection{{Title: "Team", Items: extraItems}}}))
	// Output:
	// <div class="gosh-sidebar"><button type="button" class="gosh-button border-border text-foreground hover:bg-surface min-h-control-sm px-3 text-sm gosh-nav-toggle" popovertarget="side">Menu</button><nav class="gosh-nav-panel gosh-sidebar-links" id="side" popover aria-label="Sidebar"><div><p class="gosh-nav-title" id="side-section-0">Team</p><ul class="gosh-nav-list" aria-labelledby="side-section-0"><li><a href="/" aria-current="page" class="gosh-nav-link">Home</a></li></ul></div></nav></div>
}

func ExampleColorModeButton() {
	render(ui.ColorModeButton(ui.ColorModeButtonProps{Mode: ui.ColorModeDark}))
	// Output:
	// <button type="button" class="gosh-button border-transparent bg-primary text-on-primary hover:bg-primary-hover min-h-control-md px-4 text-sm" x-data="goshColorMode" x-bind="button" data-mode="dark" data-light="Theme: light" data-dark="Theme: dark" data-system="Theme: system" hidden>Theme: dark</button>
}

func ExampleColorModeFrom() {
	r := httptest.NewRequest("GET", "/", nil)
	fmt.Println(ui.ColorModeFrom(r, ui.ColorModeSystem))
	// Output:
	// system
}

func ExampleColorPicker() {
	render(ui.ColorPicker(ui.ColorPickerProps{ID: "brand", Name: "brand", Label: "Brand color", Value: "#005fcc"}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="brand-field"><label class="gosh-label" for="brand">Brand color</label><div class="flex flex-col gap-stack-xs" x-data="goshColor"><div class="flex items-center gap-2"><input class="gosh-color" id="brand" name="brand" type="color" value="#005fcc" x-bind="input"> <code class="gosh-code" x-bind="text" hidden>#005fcc</code></div></div></div>
}

func ExampleSignaturePad() {
	render(ui.SignaturePad(ui.SignaturePadProps{ID: "sign", Name: "sign", Label: "Signature"}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="sign-field"><span class="gosh-label" id="sign-label">Signature</span><div class="flex flex-col gap-stack-xs" x-data="goshSignature" x-bind="root"><svg viewBox="0 0 600 200" x-bind="pad" aria-labelledby="sign-label" class="gosh-signature" id="sign" role="img"><path d="" x-ref="path"></path></svg> <input type="hidden" name="sign" value="" data-default="" x-ref="value"> <button type="button" class="gosh-button border-border text-foreground hover:bg-surface min-h-control-sm px-3 text-sm self-start" x-bind="clear" hidden>Clear</button></div></div>
}

func ExampleValidateSignature() {
	fmt.Println(ui.ValidateSignature("M1 2L3 4"), ui.ValidateSignature("<script>"))
	// Output:
	// <nil> ui: not a signature
}

func ExampleAvatarGroup() {
	render(ui.AvatarGroup(ui.AvatarGroupProps{Label: "Team", Max: 1, Avatars: []ui.AvatarProps{{Name: "Ana Souza"}, {Name: "Bo Lima"}}}))
	// Output:
	// <ul aria-label="Team" class="gosh-avatar-group"><li><span role="img" aria-label="Ana Souza" class="gosh-avatar size-control-md text-sm">AS</span></li><li><span class="gosh-avatar gosh-avatar-more size-control-md text-sm" role="img" aria-label="1 more">+1</span></li></ul>
}

func ExampleFormatNumber() {
	fmt.Println(ui.FormatNumber(1234.5, ui.NumberFormat{Decimals: 2, Group: ".", Point: ",", Prefix: "R$ "}))
	// Output:
	// R$ 1.234,50
}

func ExampleFormatBytes() {
	fmt.Println(ui.FormatBytes(1_500_000))
	// Output:
	// 1.5 MB
}

func ExampleTime() {
	render(ui.Time(ui.TimeProps{At: time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)}))
	// Output:
	// <time datetime="2027-01-01T00:00:00Z">1 January 2027</time>
}

func ExampleQRCode() {
	render(ui.QRCode(ui.QRCodeProps{Value: "go", Label: "Word go"}))
	// Output:
	// <svg viewBox="0 0 29 29" shape-rendering="crispEdges" aria-label="Word go" class="gosh-qr" role="img"><rect width="29" height="29" fill="#ffffff"></rect> <path d="M4 4h7v1h-7zM15 4h2v1h-2zM18 4h7v1h-7zM4 5h1v1h-1zM10 5h1v1h-1zM13 5h1v1h-1zM15 5h2v1h-2zM18 5h1v1h-1zM24 5h1v1h-1zM4 6h1v1h-1zM6 6h3v1h-3zM10 6h1v1h-1zM12 6h4v1h-4zM18 6h1v1h-1zM20 6h3v1h-3zM24 6h1v1h-1zM4 7h1v1h-1zM6 7h3v1h-3zM10 7h1v1h-1zM12 7h1v1h-1zM16 7h1v1h-1zM18 7h1v1h-1zM20 7h3v1h-3zM24 7h1v1h-1zM4 8h1v1h-1zM6 8h3v1h-3zM10 8h1v1h-1zM12 8h2v1h-2zM15 8h2v1h-2zM18 8h1v1h-1zM20 8h3v1h-3zM24 8h1v1h-1zM4 9h1v1h-1zM10 9h1v1h-1zM12 9h1v1h-1zM14 9h1v1h-1zM16 9h1v1h-1zM18 9h1v1h-1zM24 9h1v1h-1zM4 10h7v1h-7zM12 10h1v1h-1zM14 10h1v1h-1zM16 10h1v1h-1zM18 10h7v1h-7zM12 11h1v1h-1zM14 11h3v1h-3zM4 12h1v1h-1zM6 12h5v1h-5zM14 12h1v1h-1zM16 12h1v1h-1zM18 12h5v1h-5zM4 13h1v1h-1zM6 13h4v1h-4zM16 13h1v1h-1zM19 13h1v1h-1zM21 13h1v1h-1zM24 13h1v1h-1zM7 14h1v1h-1zM9 14h2v1h-2zM12 14h1v1h-1zM14 14h2v1h-2zM17 14h1v1h-1zM20 14h2v1h-2zM23 14h1v1h-1zM5 15h1v1h-1zM7 15h1v1h-1zM9 15h1v1h-1zM13 15h2v1h-2zM19 15h2v1h-2zM22 15h3v1h-3zM6 16h6v1h-6zM14 16h2v1h-2zM17 16h1v1h-1zM20 16h1v1h-1zM22 16h2v1h-2zM12 17h2v1h-2zM15 17h4v1h-4zM21 17h1v1h-1zM24 17h1v1h-1zM4 18h7v1h-7zM13 18h2v1h-2zM16 18h1v1h-1zM18 18h2v1h-2zM23 18h1v1h-1zM4 19h1v1h-1zM10 19h1v1h-1zM12 19h1v1h-1zM14 19h5v1h-5zM21 19h1v1h-1zM24 19h1v1h-1zM4 20h1v1h-1zM6 20h3v1h-3zM10 20h1v1h-1zM12 20h1v1h-1zM16 20h1v1h-1zM19 20h1v1h-1zM22 20h1v1h-1zM4 21h1v1h-1zM6 21h3v1h-3zM10 21h1v1h-1zM12 21h2v1h-2zM16 21h1v1h-1zM19 21h1v1h-1zM22 21h1v1h-1zM4 22h1v1h-1zM6 22h3v1h-3zM10 22h1v1h-1zM12 22h2v1h-2zM15 22h1v1h-1zM17 22h1v1h-1zM20 22h3v1h-3zM4 23h1v1h-1zM10 23h1v1h-1zM13 23h2v1h-2zM19 23h2v1h-2zM22 23h1v1h-1zM4 24h7v1h-7zM12 24h4v1h-4zM17 24h1v1h-1zM20 24h4v1h-4z" fill="#000000"></path></svg>
}

func ExampleMarquee() {
	render(ui.Marquee(ui.MarqueeProps{Label: "Partners"}))
	// Output:
	// <div aria-label="Partners" class="gosh-marquee" role="region"><label class="gosh-marquee-pause"><input class="gosh-check" type="checkbox"> <span>Pause</span></label><div class="gosh-marquee-window"><div class="gosh-marquee-track"><div class="gosh-marquee-copy"></div><div class="gosh-marquee-copy" aria-hidden="true" inert></div></div></div></div>
}

func ExampleTimer() {
	render(ui.Timer(ui.TimerProps{ID: "break", Label: "Break", Duration: 5 * time.Minute}))
	// Output:
	// <div class="gosh-timer" data-done="Time is up." data-pause="Pause" data-seconds="300" data-start="Start" id="break" x-data="goshTimer"><div class="gosh-timer-value" role="timer" aria-label="Break" x-ref="value">05:00</div><p class="sr-only" role="status" x-ref="status"></p><div class="flex gap-2" x-bind="controls" hidden><button type="button" class="gosh-button border-border text-foreground hover:bg-surface min-h-control-sm px-3 text-sm" x-bind="toggleButton">Start</button> <button type="button" class="gosh-button border-transparent text-foreground hover:bg-surface min-h-control-sm px-3 text-sm" x-bind="resetButton">Reset</button></div></div>
}
