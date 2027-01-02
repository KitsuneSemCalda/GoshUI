package ui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/KitsuneSemCalda/GoshUI/internal/class"
	"github.com/a-h/templ"
)

// Status is the meaning of an Alert, Badge or Toast. The zero value is
// StatusInfo. Say the meaning in the text too, since color alone does not.
type Status int

// Statuses.
const (
	StatusInfo Status = iota
	StatusSuccess
	StatusWarning
	StatusDanger
)

var statusClasses = map[Status]string{
	StatusInfo:    "border-info text-info",
	StatusSuccess: "border-success text-success",
	StatusWarning: "border-warning text-warning",
	StatusDanger:  "border-danger text-danger",
}

// AlertProps configures an Alert.
type AlertProps struct {
	Status Status
	// Palette colors it instead of the color of the Status, which still says how
	// it is announced.
	Palette    Palette
	Appearance Appearance
	// Dismissible adds a button that removes the alert.
	Dismissible bool
	// CloseLabel names that button. It defaults to "Dismiss".
	CloseLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Alert renders a message. StatusDanger is announced at once, the others when
// the screen reader is idle.
func Alert(props AlertProps) templ.Component {
	err := errors.Join(
		checkKnown("status", props.Status, statusClasses),
		checkKnown("palette", props.Palette, palettes),
		checkKnown("appearance", props.Appearance, appearances),
		checkClass(props.Attrs),
		checkReserved(props.Attrs, "role"),
	)
	solid := ""
	if props.Appearance == AppearanceSolid {
		solid = "gosh-alert-solid"
	}
	colors := colorClasses(props.Appearance, props.Palette, statusPalettes[props.Status])
	attrs := styled(props.Attrs, props.Class, "gosh-alert", solid, colors)
	attrs["role"] = "status"
	if props.Status == StatusDanger {
		attrs["role"] = "alert"
	}
	if !props.Dismissible {
		return validated("Alert", err, box(BoxProps{Attrs: attrs}))
	}
	err = errors.Join(err, checkReserved(props.Attrs, "x-data", "x-bind"))
	attrs["class"] = class.Merge("flex items-start justify-between gap-3", attrs["class"].(string))
	attrs["x-data"] = "goshDismiss"
	return validated("Alert", err, alert(attrs, orDefault(props.CloseLabel, "Dismiss")))
}

// BadgeProps configures a Badge.
type BadgeProps struct {
	Status Status
	// Palette colors it instead of the color of the Status.
	Palette    Palette
	Appearance Appearance
	Size       Size
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Badge renders a short inline label.
func Badge(props BadgeProps) templ.Component {
	err := errors.Join(
		checkKnown("status", props.Status, statusClasses),
		checkKnown("palette", props.Palette, palettes),
		checkKnown("appearance", props.Appearance, appearances),
		checkKnown("size", props.Size, labelSizes),
		checkClass(props.Attrs),
	)
	colors := colorClasses(props.Appearance, props.Palette, statusPalettes[props.Status])
	attrs := styled(props.Attrs, props.Class, "gosh-badge", colors, labelSizes[props.Size])
	return validated("Badge", err, badge(attrs))
}

// SpinnerProps configures a Spinner.
type SpinnerProps struct {
	Size Size
	// Label is read by screen readers. It defaults to "Loading".
	Label string
	// Class adds classes, such as htmx-indicator.
	Class string
	Attrs templ.Attributes
}

func (p SpinnerProps) label() string {
	if p.Label == "" {
		return "Loading"
	}
	return p.Label
}

// Spinner shows that something is in progress.
func Spinner(props SpinnerProps) templ.Component {
	err := errors.Join(checkKnown("size", props.Size, spinnerSizes), checkClass(props.Attrs), checkReserved(props.Attrs, "role"))
	return validated("Spinner", err, spinner(props.label(), spinnerSizes[props.Size], styled(props.Attrs, props.Class)))
}

// ProgressProps configures a Progress. Label is required.
type ProgressProps struct {
	Label string
	// Value goes from 0 to Max, which defaults to 100.
	Value, Max int
	// Source is a URL that answers with the current Progress.
	Source string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
	// Palette colors it instead of the primary color.
	Palette Palette
}

// Progress renders a native progress bar. With Source, HTMX replaces it with
// the answer every two seconds; answer without Source to stop.
func Progress(props ProgressProps) templ.Component {
	maximum := props.Max
	if maximum == 0 {
		maximum = 100
	}
	errs := []error{checkKnown("palette", props.Palette, palettes), checkClass(props.Attrs), checkReserved(props.Attrs, "value", "max", "aria-label")}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the progress bar"))
	}
	if maximum < 0 || props.Value < 0 || props.Value > maximum {
		errs = append(errs, fmt.Errorf("Value must be between 0 and Max, got %d of %d", props.Value, maximum))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-progress", accentClasses[props.Palette])
	attrs["aria-label"] = props.Label
	attrs["value"] = fmt.Sprint(props.Value)
	attrs["max"] = fmt.Sprint(maximum)
	if props.Source != "" {
		errs = append(errs, checkReserved(props.Attrs, replacingAttributes...))
		addReplacement(attrs, props.Source, "every 2s")
	}
	return validated("Progress", errors.Join(errs...), progress(attrs))
}

// ToastRegionProps configures a ToastRegion. ID is required.
type ToastRegionProps struct {
	ID string
}

// ToastRegion is where toasts appear. Render it once per page, empty, so that
// screen readers announce what is added to it.
func ToastRegion(props ToastRegionProps) templ.Component {
	return validated("ToastRegion", checkID(props.ID), toastRegion(props.ID))
}

// ToastProps configures a Toast. Region is required.
type ToastProps struct {
	// Region is the ID of the ToastRegion.
	Region string
	Status Status
	// Palette colors it instead of the color of the Status, which still says how
	// it is announced.
	Palette Palette
	// CloseLabel names the close button. It defaults to "Dismiss".
	CloseLabel string
	// Duration dismisses the toast by itself. The time restarts while it has the
	// pointer or the focus. Leave it zero for messages that must be read.
	Duration time.Duration
}

func (p ToastProps) attributes() templ.Attributes {
	attrs := templ.Attributes{"class": "gosh-toast " + colorClasses(AppearanceOutline, p.Palette, statusPalettes[p.Status]), "x-data": "goshDismiss"}
	if p.Duration > 0 {
		attrs["data-duration"] = strconv.FormatInt(p.Duration.Milliseconds(), 10)
	}
	return attrs
}

func (p ToastProps) closeLabel() string {
	if p.CloseLabel == "" {
		return "Dismiss"
	}
	return p.CloseLabel
}

// Toast renders a message that HTMX appends to a ToastRegion, out of band. Add
// it to any response.
func Toast(props ToastProps) templ.Component {
	err := errors.Join(checkID(props.Region), checkKnown("status", props.Status, statusClasses), checkKnown("palette", props.Palette, palettes))
	// The browser counts in milliseconds, so less would never dismiss.
	if props.Duration != 0 && props.Duration < time.Millisecond {
		err = errors.Join(err, fmt.Errorf("Duration must be zero or at least 1ms, got %s", props.Duration))
	}
	return validated("Toast", err, toast(props))
}
