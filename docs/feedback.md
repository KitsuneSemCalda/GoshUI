# Feedback and status

[All components](README.md)

Say the meaning in the text too, since color alone does not. `Status` is `StatusInfo` (default), `StatusSuccess`, `StatusWarning` or `StatusDanger`.

## Alert

<img src="images/alert.png" alt="Alert" width="480">

A message. `StatusDanger` is announced at once.

```templ
@ui.Alert(ui.AlertProps{Status: ui.StatusWarning, Dismissible: true}) {
	The trial ends tomorrow.
}
```

- `Dismissible` adds a close button (Alpine.js).

## Badge

<img src="images/badge.png" alt="Badge" width="480">

A short inline label.

```templ
@ui.Badge(ui.BadgeProps{Status: ui.StatusSuccess}) {
	Active
}
```

## Toast

<img src="images/toast.png" alt="Toast" width="480">

A message appended to a `ToastRegion` out of band. Render the region once per page, and add the toast to any HTMX response.

```templ
// In the layout:
@ui.ToastRegion(ui.ToastRegionProps{ID: "toasts"})

// In a response:
@ui.Toast(ui.ToastProps{Region: "toasts", Status: ui.StatusSuccess}) {
	Saved.
}
```

- `Duration` closes it by itself; leave it zero for messages that must be read.

## Spinner

<img src="images/spinner.png" alt="Spinner" width="480">

Shows that something is in progress. The picture is still; on screen it turns.

```templ
@ui.Spinner(ui.SpinnerProps{})
```

- `Label` defaults to "Loading".

## Progress

<img src="images/progress.png" alt="Progress" width="480">

A native progress bar.

```templ
@ui.Progress(ui.ProgressProps{Label: "Upload", Value: 40})
```

- `Source` refreshes it every two seconds (HTMX).

## ProgressCircle

<img src="images/progress-circle.png" alt="ProgressCircle" width="480">

A native progress bar drawn as a ring. `ShowValue` writes the percentage. With `Source`, HTMX refreshes it every two seconds; answer without `Source` to stop.

```templ
@ui.ProgressCircle(ui.ProgressCircleProps{Label: "Upload", Value: 40, ShowValue: true})
```

## StatusDot

<img src="images/status-dot.png" alt="StatusDot" width="480">

A dot and the name of a state. With `Source`, HTMX refreshes it every five seconds.

```templ
@ui.StatusDot(ui.StatusDotProps{Status: ui.StatusSuccess, Label: "Online", Source: "/health"})
```

## Skeleton

<img src="images/skeleton.png" alt="Skeleton" width="480">

Holds the place of content that is loading.

```templ
@ui.Skeleton(ui.SkeletonProps{})
```

- `Source` loads the content when it comes into view (HTMX). `Lines` defaults to 3.

## EmptyState

<img src="images/empty-state.png" alt="EmptyState" width="480">

Says there is nothing to show. The children are the actions that help.

```templ
@ui.EmptyState(ui.EmptyStateProps{Title: "No invoices", Description: "They appear after the first payment."}) {
	@ui.Button(ui.ButtonProps{}) {
		Choose a plan
	}
}
```

## Timer

<img src="images/timer.png" alt="Timer" width="480">

Counts down, or up with `CountUp` (Alpine.js). `Source` is loaded with HTMX when a countdown ends. Check deadlines on the server.

```templ
@ui.Timer(ui.TimerProps{ID: "break", Label: "Break", Duration: 5 * time.Minute})
```
