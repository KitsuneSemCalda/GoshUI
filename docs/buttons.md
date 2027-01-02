# Buttons and app shell

[All components](README.md)

Actions, and the link that skips the navigation. Drawers are in [Overlays](overlays.md#drawer).

## Button

<img src="images/button.png" alt="Button" width="480">

A native button. It only submits a form with `Type: ui.TypeSubmit`.

```templ
@ui.Button(ui.ButtonProps{Variant: ui.Danger, Size: ui.ButtonSm}) {
	Delete
}
```

- `Variant`: `Solid` (default), `Outline`, `Ghost`, `Danger`.
- `Size`: `ButtonMd` (default), `ButtonSm`, `ButtonLg`.
- `Disabled` disables it.
- `Indicator` shows a spinner during an HTMX request.

## IconButton

<img src="images/icon-button.png" alt="IconButton" width="480">

A square button with only an icon. The label names it for assistive technology. `ButtonProps.IconLabel` does the same on `DialogTrigger`, `DialogClose` and `PopoverTrigger`.

```templ
@ui.IconButton("Refresh", ui.ButtonProps{Variant: ui.Outline}) {
	&#8635;
}
```

- `Menu` and `CopyButton` reject `IconLabel`, since they show their own text.

## CloseButton

<img src="images/close-button.png" alt="CloseButton" width="480">

A discreet button with a cross. By itself it closes nothing: say what it does in `Attrs`.

```templ
@ui.CloseButton(ui.CloseButtonProps{
	Attrs: templ.Attributes{"command": "close", "commandfor": "menu"},
})
```

- `Label` defaults to "Close".

## ButtonGroup

<img src="images/button-group.png" alt="ButtonGroup" width="480">

Buttons or button links announced as one group. Each keeps its own place in the Tab order.

```templ
@ui.ButtonGroup(ui.ButtonGroupProps{Label: "View", Attached: true}) {
	@ui.Button(ui.ButtonProps{Variant: ui.Outline}) {
		List
	}
	@ui.Button(ui.ButtonProps{Variant: ui.Outline}) {
		Board
	}
}
```

- `Label` is required.
- `Attached` joins the buttons into one bar, which does not wrap.

## CopyButton

<img src="images/copy-button.png" alt="CopyButton" width="480">

Copies a text to the clipboard and says so. Needs Alpine.js, and HTTPS or localhost.

```templ
@ui.CopyButton(ui.CopyButtonProps{Text: "INVITE-2027", Label: "Copy invite code"})
```

- `Copied` and `Failed` change the messages.

## SkipNav

<img src="images/skip-nav.png" alt="SkipNav" width="480">

A link past the navigation, visible only when focused. Put it first in the body.

```templ
@ui.SkipNav(ui.SkipNavProps{})
@ui.Container(ui.ContainerProps{As: ui.AsMain, Attrs: templ.Attributes{"id": "main", "tabindex": "-1"}}) {
	Content
}
```

- `Target` is the id to jump to, `main` by default.

## ColorModeButton

<img src="images/color-mode-button.png" alt="ColorModeButton" width="480">

Cycles between the light, dark and system themes (Alpine.js) and keeps the choice in the `gosh-theme` cookie. Render the page with it, so that colors do not change after it shows:

```templ
<html data-theme={ ui.ColorModeFrom(r, ui.ColorModeSystem).String() }>
```

```templ
@ui.ColorModeButton(ui.ColorModeButtonProps{Variant: ui.Outline})
```

## DownloadButton

<img src="images/download-button.png" alt="DownloadButton" width="480">

A native download link drawn as a button, for files of this site. The server checks that the user may have the file.

```templ
@ui.DownloadButton(ui.DownloadButtonProps{Href: "/report.csv", Filename: "report.csv", Variant: ui.Outline}) {
	Download report
}
```
