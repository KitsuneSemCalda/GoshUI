package ui

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
)

// NavbarProps configures a Navbar. ID and Items are required.
type NavbarProps struct {
	// ID identifies the panel of links, which a button opens on narrow screens.
	ID string
	// Label names the navigation landmark. It defaults to "Main".
	Label string
	// Brand goes first, such as a Link with the name of the application.
	Brand templ.Component
	Items []NavItem
	// MenuLabel is the text of the button. It defaults to "Menu".
	MenuLabel string
	// Class adds classes to the header.
	Class string
	// Attrs adds attributes to the header, such as hx-boost.
	Attrs templ.Attributes
}

func checkNavItems(items []NavItem) []error {
	var errs []error
	if len(items) == 0 {
		errs = append(errs, errors.New("Items is required"))
	}
	for i, item := range items {
		if item.Label == "" || item.Href == "" {
			errs = append(errs, fmt.Errorf("item %d needs Label and Href", i))
		}
		if err := checkExternal(item.Href, item.External); err != nil {
			errs = append(errs, fmt.Errorf("item %d: %w", i, err))
		}
	}
	return errs
}

// Navbar is the header of an application: a brand, links and, as its children,
// actions at the end. On screens narrower than 48rem the links are in a popover
// that a button opens, with no script.
func Navbar(props NavbarProps) templ.Component {
	errs := append(checkNavItems(props.Items), checkID(props.ID), checkClass(props.Attrs))
	attrs := styled(props.Attrs, props.Class, "gosh-navbar")
	return validated("Navbar", errors.Join(errs...), navbar(props, attrs))
}

// NavSection is a titled list of links of a Sidebar.
type NavSection struct {
	// Title is optional.
	Title string
	Items []NavItem
}

// SidebarProps configures a Sidebar. ID and Sections are required.
type SidebarProps struct {
	ID string
	// Label names the navigation landmark. It defaults to "Sidebar".
	Label    string
	Sections []NavSection
	// MenuLabel is the text of the button shown on narrow screens. It defaults
	// to "Menu".
	MenuLabel string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the wrapper, such as hx-boost.
	Attrs templ.Attributes
}

func (p SidebarProps) titleID(i int) string { return p.ID + "-section-" + strconv.Itoa(i) }

// Sidebar is a column of links in sections. On screens narrower than 48rem it
// is a panel at the side that a button opens, with no script.
func Sidebar(props SidebarProps) templ.Component {
	errs := []error{checkID(props.ID), checkClass(props.Attrs)}
	if len(props.Sections) == 0 {
		errs = append(errs, errors.New("Sections is required"))
	}
	for _, section := range props.Sections {
		errs = append(errs, checkNavItems(section.Items)...)
	}
	attrs := styled(props.Attrs, props.Class, "gosh-sidebar")
	return validated("Sidebar", errors.Join(errs...), sidebar(props, attrs))
}

// ColorMode is the theme of a page. The zero value is ColorModeLight.
type ColorMode int

// Color modes.
const (
	ColorModeLight ColorMode = iota
	ColorModeDark
	// ColorModeSystem follows the operating system.
	ColorModeSystem
)

var colorModes = map[ColorMode]string{
	ColorModeLight:  "light",
	ColorModeDark:   "dark",
	ColorModeSystem: "system",
}

// String returns the value of the data-theme attribute of <html>.
func (m ColorMode) String() string { return colorModes[m] }

// colorModeCookie is written by ColorModeButton.
const colorModeCookie = "gosh-theme"

// ColorModeFrom returns the mode the user chose with a ColorModeButton, or
// fallback. Write it in data-theme of <html>, so that the page does not change
// colors after it shows.
func ColorModeFrom(r *http.Request, fallback ColorMode) ColorMode {
	cookie, err := r.Cookie(colorModeCookie)
	if err != nil {
		return fallback
	}
	for mode, name := range colorModes {
		if cookie.Value == name {
			return mode
		}
	}
	return fallback
}

// ColorModeButtonProps configures a ColorModeButton.
type ColorModeButtonProps struct {
	// Mode is the mode of the page, as ColorModeFrom returns it.
	Mode ColorMode
	// LightLabel, DarkLabel and SystemLabel are the text of the button in each
	// mode. They default to "Theme: light", "Theme: dark" and "Theme: system".
	LightLabel, DarkLabel, SystemLabel string
	Variant                            ButtonVariant
	Size                               ButtonSize
	Palette                            Palette
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
}

func (p ColorModeButtonProps) labels() [3]string {
	return [3]string{
		orDefault(p.LightLabel, "Theme: light"),
		orDefault(p.DarkLabel, "Theme: dark"),
		orDefault(p.SystemLabel, "Theme: system"),
	}
}

// ColorModeButton cycles between light, dark and system, and keeps the choice
// in a cookie. It needs Alpine, and stays hidden without it.
func ColorModeButton(props ColorModeButtonProps) templ.Component {
	err := errors.Join(
		checkKnown("mode", props.Mode, colorModes),
		checkColors(props.Variant, props.Palette),
		checkKnown("size", props.Size, buttonSizes),
	)
	return validated("ColorModeButton", err, colorModeButton(props))
}
