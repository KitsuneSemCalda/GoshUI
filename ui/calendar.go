package ui

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/a-h/templ"
)

// dateLayout is how dates travel in forms, as a native date input sends them.
const dateLayout = "2006-01-02"

// day drops the time of day and the time zone, so that dates compare by what is
// written on them. The zero time stays zero.
func day(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	year, month, date := t.Date()
	return time.Date(year, month, date, 0, 0, 0, 0, time.UTC)
}

func formatDay(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(dateLayout)
}

func checkRange(value, low, high time.Time) error {
	low, high, value = day(low), day(high), day(value)
	if !low.IsZero() && !high.IsZero() && high.Before(low) {
		return errors.New("Max cannot be before Min")
	}
	if !value.IsZero() && (!low.IsZero() && value.Before(low) || !high.IsZero() && value.After(high)) {
		return errors.New("the date is outside Min and Max")
	}
	return nil
}

// CalendarProps configures a Calendar. ID, Name, Label and Month are required.
type CalendarProps struct {
	ID, Name, Label string
	// Month is any day of the month shown.
	Month time.Time
	// Selected is the chosen day. The zero time means none.
	Selected time.Time
	// Today marks a day as the current one. The zero time marks none.
	Today time.Time
	// Min and Max limit what can be chosen. The zero time means no limit.
	Min, Max time.Time
	// Unavailable reports days that cannot be chosen. Check them on the server
	// too.
	Unavailable func(time.Time) bool
	// URL gives the address that answers with the Calendar of a month. With it,
	// HTMX moves between months, sending the chosen day under Name.
	URL func(month time.Time) string
	// WeekStart is the first column. The zero value is Sunday.
	WeekStart time.Weekday
	// Weekdays names the days, starting on Sunday. It defaults to English.
	Weekdays []string
	// MonthLabel and DayLabel write a month and a day. They default to
	// "January 2006" and "2 January 2006".
	MonthLabel, DayLabel func(time.Time) string
	// PreviousLabel and NextLabel name the month buttons.
	PreviousLabel, NextLabel string
	Help, Error              string
	Required, Disabled       bool
	// Class adds classes to the fieldset.
	Class string
	// Attrs adds attributes to the fieldset.
	Attrs templ.Attributes
}

func (p CalendarProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p CalendarProps) first() time.Time {
	year, month, _ := p.Month.Date()
	return time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
}

func (p CalendarProps) attributes() templ.Attributes {
	attrs := groupAttributes(p.field(), p.Attrs, p.Class, p.Disabled, "gosh-calendar")
	attrs["x-data"] = "goshCalendar"
	attrs["x-bind"] = "grid"
	return attrs
}

func (p CalendarProps) monthLabel() string {
	if p.MonthLabel != nil {
		return p.MonthLabel(p.first())
	}
	return p.first().Format("January 2006")
}

// weekdays are the column headers, from WeekStart.
func (p CalendarProps) weekdays() []calendarHeader {
	headers := make([]calendarHeader, 7)
	for i := range headers {
		weekday := (int(p.WeekStart) + i) % 7
		name := time.Weekday(weekday).String()
		if len(p.Weekdays) == 7 {
			name = p.Weekdays[weekday]
		}
		short := []rune(name)
		headers[i] = calendarHeader{full: name, short: string(short[:min(2, len(short))])}
	}
	return headers
}

type calendarHeader struct{ full, short string }

type calendarDay struct {
	number, value, label string
	input                templ.Attributes
}

// weeks lays out the month in rows of seven; days of other months are empty.
func (p CalendarProps) weeks() [][]calendarDay {
	first := p.first()
	lead := (int(first.Weekday()) - int(p.WeekStart) + 7) % 7
	cells := make([]calendarDay, lead)
	for date := first; date.Month() == first.Month(); date = date.AddDate(0, 0, 1) {
		label := date.Format("2 January 2006")
		if p.DayLabel != nil {
			label = p.DayLabel(date)
		}
		input := templ.Attributes{
			"class": "gosh-overlaid", "type": "radio", "name": p.Name,
			"id": p.ID + "-" + formatDay(date), "value": formatDay(date), "aria-label": label,
		}
		if date.Equal(day(p.Selected)) {
			input["checked"] = true
		}
		if date.Equal(day(p.Today)) {
			input["aria-current"] = "date"
		}
		if checkRange(date, p.Min, p.Max) != nil || p.Unavailable != nil && p.Unavailable(date) {
			input["disabled"] = true
		}
		if p.Required && !p.keeps() {
			input["required"] = true
		}
		cells = append(cells, calendarDay{number: date.Format("2"), value: formatDay(date), input: input})
	}
	for len(cells)%7 != 0 {
		cells = append(cells, calendarDay{})
	}
	return slices.Collect(slices.Chunk(cells, 7))
}

// keeps reports whether the chosen day is in another month, and so is sent by a
// hidden input.
func (p CalendarProps) keeps() bool {
	selected := day(p.Selected)
	return !selected.IsZero() && (selected.Year() != p.first().Year() || selected.Month() != p.first().Month())
}

// monthButton moves by step months, and is disabled past Min or Max.
func (p CalendarProps) monthButton(step int, name, label string) templ.Attributes {
	month := p.first().AddDate(0, step, 0)
	attrs := templ.Attributes{
		"type": "button", "class": "gosh-button gosh-calendar-move", "id": p.ID + "-" + name, "aria-label": label,
		"hx-get": p.URL(month), "hx-target": "#" + p.ID + "-field", "hx-swap": "outerHTML",
		"hx-include": "#" + p.ID + "-field", "hx-push-url": "false",
	}
	low, high := day(p.Min), day(p.Max)
	if step < 0 && !low.IsZero() && month.AddDate(0, 1, -1).Before(low) ||
		step > 0 && !high.IsZero() && month.After(high) {
		attrs["disabled"] = true
	}
	return attrs
}

// Calendar renders the days of a month as native radio buttons, so that the
// chosen one is sent with the form. Alpine.js makes the up and down arrows move
// by a week.
func Calendar(props CalendarProps) templ.Component {
	errs := []error{
		props.field().validate(props.Attrs, "id", "disabled", "aria-describedby", "x-data", "x-bind"),
		checkRange(props.Selected, props.Min, props.Max),
	}
	if props.Month.IsZero() {
		errs = append(errs, errors.New("Month is required"))
	}
	if len(props.Weekdays) != 0 && (len(props.Weekdays) != 7 || slices.ContainsFunc(props.Weekdays, func(s string) bool { return strings.TrimSpace(s) == "" })) {
		errs = append(errs, errors.New("Weekdays must name all seven days"))
	}
	if props.WeekStart < time.Sunday || props.WeekStart > time.Saturday {
		errs = append(errs, errors.New("unknown WeekStart"))
	}
	if err := errors.Join(errs...); err != nil {
		return validated("Calendar", err, nil)
	}
	return calendar(props)
}

// DatePickerProps configures a DatePicker. ID, Name and Label are required.
type DatePickerProps struct {
	ID, Name, Label string
	// Value is the chosen day. The zero time means none.
	Value time.Time
	// Min and Max limit the date. Check them on the server too.
	Min, Max           time.Time
	Help, Error        string
	Required, Disabled bool
	// CalendarURL answers with a Calendar whose ID is ID + "-calendar". With it,
	// a button shows that calendar in a popover, loaded by HTMX. Without it, the
	// picker of the browser is the only one.
	CalendarURL string
	// OpenLabel names that button. It defaults to "Open calendar".
	OpenLabel string
	// LoadError is shown when CalendarURL fails.
	LoadError string
	// ValidateURL is posted by HTMX when the date changes. It answers with the
	// whole field.
	ValidateURL string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the input.
	Attrs templ.Attributes
	// Size is that of the control.
	Size Size
}

func (p DatePickerProps) field() formField {
	return formField{p.ID, p.Name, p.Label, p.Help, p.Error}
}

func (p DatePickerProps) popoverID() string { return p.ID + "-popover" }

func (p DatePickerProps) wrapperAttributes() templ.Attributes {
	attrs := p.field().wrapper(p.Class)
	if p.CalendarURL != "" {
		attrs["x-data"] = "goshDatePicker"
		attrs["x-bind"] = "root"
	}
	return attrs
}

func (p DatePickerProps) inputAttributes() templ.Attributes {
	attrs := p.field().control("gosh-input "+controlSizes[p.Size], p.Attrs, p.Required, p.Disabled)
	attrs["type"] = "date"
	for name, value := range map[string]string{"value": formatDay(p.Value), "min": formatDay(p.Min), "max": formatDay(p.Max)} {
		if value != "" {
			attrs[name] = value
		}
	}
	if p.CalendarURL != "" {
		attrs["x-ref"] = "input"
	}
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

func (p DatePickerProps) trigger() ButtonProps {
	return ButtonProps{
		Variant: Outline, Size: p.Size, Disabled: p.Disabled, IconLabel: orDefault(p.OpenLabel, "Open calendar"),
		Attrs: templ.Attributes{"hidden": true, "x-bind": "trigger"},
	}
}

// DatePicker renders a native date input and, with CalendarURL, a calendar of
// the server to choose from.
func DatePicker(props DatePickerProps) templ.Component {
	if err := checkKnown("size", props.Size, controlSizes); err != nil {
		return validated("DatePicker", err, nil)
	}
	err := errors.Join(
		props.field().validate(props.Attrs, "id", "name", "type", "value", "min", "max",
			"required", "disabled", "aria-invalid", "aria-describedby", "x-ref"),
		checkValidation(props.ValidateURL, props.Attrs),
		checkRange(props.Value, props.Min, props.Max),
	)
	return validated("DatePicker", err, datePicker(props))
}

// withAttr returns props with one more attribute.
func (p ButtonProps) withAttr(name string, value any) ButtonProps {
	attrs := maps.Clone(p.Attrs)
	if attrs == nil {
		attrs = templ.Attributes{}
	}
	attrs[name] = value
	p.Attrs = attrs
	return p
}
