package ui

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/KitsuneSemCalda/GoshUI/internal/qr"
	"github.com/a-h/templ"
)

// NumberFormat says how FormatNumber writes a number. The zero value writes
// whole numbers as 1,234,567.
type NumberFormat struct {
	// Decimals is how many digits follow the point, up to 20.
	Decimals int
	// Group separates thousands, "," by default, and Point the decimals, "." by
	// default.
	Group, Point string
	// NoGroup writes the thousands together.
	NoGroup bool
	// Prefix and Suffix surround the digits, such as "R$ " or "%". The sign
	// comes before both.
	Prefix, Suffix string
}

// FormatNumber writes value as format says, for the text of any component. It
// rounds to the nearest, and halves to even.
func FormatNumber(value float64, format NumberFormat) string {
	digits := strconv.FormatFloat(math.Abs(value), 'f', min(max(format.Decimals, 0), 20), 64)
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "—"
	}
	whole, decimals, _ := strings.Cut(digits, ".")
	var out strings.Builder
	// What rounds to zero has no sign.
	if value < 0 && strings.Trim(digits, "0.") != "" {
		out.WriteByte('-')
	}
	out.WriteString(format.Prefix)
	for i, digit := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 && !format.NoGroup {
			out.WriteString(orDefault(format.Group, ","))
		}
		out.WriteRune(digit)
	}
	if decimals != "" {
		out.WriteString(orDefault(format.Point, ".") + decimals)
	}
	out.WriteString(format.Suffix)
	return out.String()
}

// FormatBytes writes a size with one decimal in units of 1000 bytes, such as
// "1.5 MB".
func FormatBytes(size int64) string {
	if size > -1000 && size < 1000 {
		return strconv.FormatInt(size, 10) + " B"
	}
	units := []string{"kB", "MB", "GB", "TB", "PB", "EB"}
	value, unit := float64(size)/1000, 0
	// 999.95 would be written as 1000.0.
	for math.Abs(value) >= 999.95 && unit < len(units)-1 {
		value /= 1000
		unit++
	}
	return strings.TrimSuffix(strconv.FormatFloat(value, 'f', 1, 64), ".0") + " " + units[unit]
}

// TimeProps configures a Time. At is required.
type TimeProps struct {
	At time.Time
	// Layout is that of time.Format. It defaults to "2 January 2006".
	Layout string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Time renders a moment in a time element, which also carries it in a form that
// machines read. It is written in the zone of At.
func Time(props TimeProps) templ.Component {
	err := errors.Join(checkClass(props.Attrs), checkReserved(props.Attrs, "datetime"))
	if props.At.IsZero() {
		err = errors.Join(err, errors.New("At is required"))
	}
	attrs := styled(props.Attrs, props.Class)
	attrs["datetime"] = props.At.Format(time.RFC3339)
	return validated("Time", err, timeElement(attrs, props.At.Format(orDefault(props.Layout, "2 January 2006"))))
}

// QRLevel is how much of a QR code can be damaged and still be read. The zero
// value is QRMedium.
type QRLevel int

// Error correction levels, which recover about 15, 7, 25 and 30 percent.
const (
	QRMedium QRLevel = iota
	QRLow
	QRQuartile
	QRHigh
)

var qrLevels = map[QRLevel]qr.Level{QRLow: qr.Low, QRMedium: qr.Medium, QRQuartile: qr.Quartile, QRHigh: qr.High}

// QRCodeProps configures a QRCode. Value and Label are required.
type QRCodeProps struct {
	// Value is what a reader gets. Anyone who sees the code can read it.
	Value string
	// Label says what the code is for, since it cannot be read by eye.
	Label string
	Level QRLevel
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// quietZone is the blank margin, in modules, that readers expect.
const quietZone = 4

// QRCode draws Value as a QR code in SVG, on the server. It is always black on
// white, whatever the theme, so that readers can read it. Show the same address
// or text nearby for those who cannot scan it.
func QRCode(props QRCodeProps) templ.Component {
	errs := []error{
		checkClass(props.Attrs),
		checkKnown("level", props.Level, qrLevels),
		checkReserved(props.Attrs, "role", "aria-label", "viewbox", "shape-rendering"),
	}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the code"))
	}
	if props.Value == "" {
		errs = append(errs, errors.New("Value is required"))
	}
	var path strings.Builder
	side := 0
	code, err := qr.Encode([]byte(props.Value), qrLevels[props.Level])
	if err != nil {
		errs = append(errs, err)
	} else {
		side = code.Size + 2*quietZone
		// One rectangle for each run of dark modules in a row.
		for y := range code.Size {
			for x := 0; x < code.Size; x++ {
				run := 0
				for x+run < code.Size && code.Dark(x+run, y) {
					run++
				}
				if run > 0 {
					fmt.Fprintf(&path, "M%d %dh%dv1h-%dz", x+quietZone, y+quietZone, run, run)
					x += run
				}
			}
		}
	}
	attrs := styled(props.Attrs, props.Class, "gosh-qr")
	attrs["role"] = "img"
	attrs["aria-label"] = props.Label
	return validated("QRCode", errors.Join(errs...), qrCode(attrs, strconv.Itoa(side), path.String()))
}

// MarqueeSpeed is how fast a Marquee goes round. The zero value is
// MarqueeNormal.
type MarqueeSpeed int

// Marquee speeds.
const (
	MarqueeNormal MarqueeSpeed = iota
	MarqueeSlow
	MarqueeFast
)

var marqueeSpeeds = map[MarqueeSpeed]string{
	MarqueeNormal: "gosh-marquee",
	MarqueeSlow:   "gosh-marquee gosh-marquee-slow",
	MarqueeFast:   "gosh-marquee gosh-marquee-fast",
}

// MarqueeProps configures a Marquee. Label is required.
type MarqueeProps struct {
	Label string
	Speed MarqueeSpeed
	// PauseLabel names the box that stops it. It defaults to "Pause".
	PauseLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// Marquee scrolls its children in a loop, with CSS only. It stops with the
// pointer or the focus on it or with its Pause box, and does not move for those
// who ask for less motion. The children are rendered twice, the copy being
// inert, so they must not have ids.
func Marquee(props MarqueeProps) templ.Component {
	errs := []error{
		checkClass(props.Attrs),
		checkKnown("speed", props.Speed, marqueeSpeeds),
		checkReserved(props.Attrs, "role", "aria-label"),
	}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the region"))
	}
	attrs := styled(props.Attrs, props.Class, marqueeSpeeds[props.Speed])
	attrs["role"] = "region"
	attrs["aria-label"] = props.Label
	return validated("Marquee", errors.Join(errs...), marquee(attrs, orDefault(props.PauseLabel, "Pause")))
}

// TimerProps configures a Timer. ID and Label are required.
type TimerProps struct {
	ID, Label string
	// Duration is where a countdown starts, in whole seconds. With CountUp it is
	// where the count starts, usually zero.
	Duration time.Duration
	CountUp  bool
	// AutoStart starts as soon as Alpine does.
	AutoStart bool
	// Source is loaded below the timer when a countdown ends. It needs HTMX.
	Source string
	// DoneLabel is announced then. It defaults to "Time is up.".
	DoneLabel string
	// StartLabel, PauseLabel and ResetLabel are the text of the buttons.
	StartLabel, PauseLabel, ResetLabel string
	// Class adds classes. They replace conflicting ones set by the component.
	Class string
	Attrs templ.Attributes
}

// clock writes seconds as 05:00 or 1:05:00.
func clock(seconds int) string {
	text := fmt.Sprintf("%02d:%02d", seconds/60%60, seconds%60)
	if seconds >= 3600 {
		text = strconv.Itoa(seconds/3600) + ":" + text
	}
	return text
}

func (p TimerProps) attributes() templ.Attributes {
	attrs := styled(p.Attrs, p.Class, "gosh-timer")
	attrs["id"] = p.ID
	attrs["x-data"] = "goshTimer"
	attrs["data-seconds"] = strconv.Itoa(int(p.Duration / time.Second))
	attrs["data-start"] = orDefault(p.StartLabel, "Start")
	attrs["data-pause"] = orDefault(p.PauseLabel, "Pause")
	attrs["data-done"] = orDefault(p.DoneLabel, "Time is up.")
	if p.CountUp {
		attrs["data-up"] = true
	}
	if p.AutoStart {
		attrs["data-autostart"] = true
	}
	return attrs
}

// Timer counts down or up in the browser. Without Alpine it shows where it
// starts. Check deadlines on the server: the browser's count is only a display.
func Timer(props TimerProps) templ.Component {
	errs := []error{
		checkID(props.ID),
		checkClass(props.Attrs),
		checkReserved(props.Attrs, "id", "x-data", "data-seconds", "data-start", "data-pause", "data-done", "data-up", "data-autostart"),
	}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the timer"))
	}
	if props.Duration < 0 || props.Duration%time.Second != 0 {
		errs = append(errs, errors.New("Duration must be whole seconds, and not negative"))
	}
	if !props.CountUp && props.Duration == 0 {
		errs = append(errs, errors.New("a countdown needs a Duration"))
	}
	if props.CountUp && props.Source != "" {
		errs = append(errs, errors.New("Source is only for a countdown, which ends"))
	}
	return validated("Timer", errors.Join(errs...), timer(props))
}
