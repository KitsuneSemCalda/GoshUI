# Dates

[All components](README.md)

Dates are sent as `2027-01-14`, as a native date input does.

## Calendar

<img src="images/calendar.png" alt="Calendar" width="480">

The days of a month as native radio buttons, so the chosen one is sent with the form. With Alpine, the up and down arrows move by a week.

- `URL` gives the address of another month. With it, HTMX swaps the calendar and sends the chosen day under `Name`; the handler answers with a `Calendar` that has it as `Selected`.
- `Min`, `Max` and `Unavailable` disable days. Check them on the server too.
- `Today` marks the current day. The component never reads the clock, so that the application decides the time zone.
- `WeekStart`, `Weekdays`, `MonthLabel`, `DayLabel`, `PreviousLabel` and `NextLabel` translate it.

```templ
@ui.Calendar(ui.CalendarProps{
	ID: "due", Name: "due", Label: "Due date", Month: month, Selected: chosen,
	URL: func(m time.Time) string { return "/due?month=" + m.Format("2006-01") },
})
```

## DatePicker

<img src="images/date-picker.png" alt="DatePicker" width="480">

A native date input, which works without scripts. With `CalendarURL`, a button opens a calendar of the server in a popover, loaded by HTMX. A click or Enter copies the day into the input.

The address answers with a `Calendar` whose `ID` is the picker's followed by `-calendar`. Give it another `Name`, such as the picker's followed by `-day`, and ignore that value when the form arrives. The address is fixed when the page is rendered, so put the month to open in it.

```templ
@ui.DatePicker(ui.DatePickerProps{
	ID: "birth", Name: "birth", Label: "Birth date", CalendarURL: "/birth?month=1990-01",
})
```
