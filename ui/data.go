package ui

import (
	"errors"
	"strings"
	"unicode"

	"github.com/a-h/templ"
)

// TableProps configures a Table. Caption is required.
type TableProps struct {
	// Caption names the table. It is read by screen readers and not shown.
	Caption string
	// Selectable makes a SelectAllHeader work over the SelectCell boxes (Alpine).
	Selectable bool
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Table renders a native table that scrolls sideways on narrow screens. Its
// children are thead, tbody and tfoot.
func Table(props TableProps) templ.Component {
	errs := []error{checkClass(props.Attrs)}
	if strings.TrimSpace(props.Caption) == "" {
		errs = append(errs, errors.New("Caption is required to name the table"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-table")
	if props.Selectable {
		errs = append(errs, checkReserved(props.Attrs, "x-data", "x-bind"))
		attrs["x-data"] = "goshChecks"
		attrs["x-bind"] = "group"
	}
	return validated("Table", errors.Join(errs...), table(props.Caption, attrs))
}

// AvatarSize is the size of an Avatar. The zero value is AvatarMd.
type AvatarSize int

// Avatar sizes.
const (
	AvatarMd AvatarSize = iota
	AvatarSm
	AvatarLg
)

var avatarSizes = map[AvatarSize]string{
	AvatarMd: "size-10 text-sm",
	AvatarSm: "size-8 text-sm",
	AvatarLg: "size-12 text-base",
}

// AvatarProps configures an Avatar. Name is required.
type AvatarProps struct {
	Name string
	// Src is the picture. Without it, or if it fails to load, the initials of
	// Name are shown.
	Src  string
	Size AvatarSize
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	// Attrs adds attributes to the avatar. With Src they go on the element
	// that holds the picture and the initials.
	Attrs templ.Attributes
}

// initials returns the first letters of the first and last words of name.
func initials(name string) string {
	words := strings.Fields(name)
	if len(words) == 0 {
		return ""
	}
	first := func(word string) string { return string(unicode.ToUpper([]rune(word)[0])) }
	if len(words) == 1 {
		return first(words[0])
	}
	return first(words[0]) + first(words[len(words)-1])
}

// Avatar represents a person or account.
func Avatar(props AvatarProps) templ.Component {
	errs := []error{
		checkKnown("size", props.Size, avatarSizes), checkClass(props.Attrs),
		checkReserved(props.Attrs, "src", "alt", "role", "aria-label"),
	}
	if strings.TrimSpace(props.Name) == "" {
		errs = append(errs, errors.New("Name is required to name the avatar"))
	}
	if props.Src != "" {
		errs = append(errs, checkReserved(props.Attrs, "x-data"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-avatar", avatarSizes[props.Size])
	return validated("Avatar", errors.Join(errs...), avatar(props, attrs, pictureWrapper(props.Attrs)))
}

// pictureWrapper holds the picture and its fallback. The attributes of the
// caller go on it, so that they appear once.
func pictureWrapper(caller templ.Attributes) templ.Attributes {
	attrs := BoxProps{Attrs: caller}.attributes()
	attrs["class"] = "contents"
	attrs["x-data"] = "goshAvatar"
	return attrs
}
