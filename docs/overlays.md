# Overlays and disclosure

[All components](README.md)

Built on the native `dialog`, `popover` and `details` elements. Opening them needs no JavaScript in current browsers.

## Dialog

<img src="images/dialog.png" alt="Dialog" width="480">

A modal dialog. The browser keeps focus inside, closes it with Escape and restores focus.

```templ
@ui.DialogTrigger("edit", ui.ButtonProps{}) {
	Edit
}
@ui.Dialog(ui.DialogProps{ID: "edit", Title: "Edit profile"}) {
	@ui.InputField(ui.InputFieldProps{ID: "name", Name: "name", Label: "Name"})
	@ui.DialogClose("edit", ui.ButtonProps{Class: "mt-4"}) {
		Done
	}
}
```

- `Source` loads content when first opened (HTMX and Alpine.js).

## Drawer

<img src="images/drawer-start.png" alt="Drawer" width="320">
<img src="images/drawer-end.png" alt="Drawer" width="320">
<img src="images/drawer-bottom.png" alt="Drawer" width="320">

A `Dialog` with a `Placement`: start, end or bottom, in the order of the pictures.

```templ
@ui.DialogTrigger("menu", ui.ButtonProps{IconLabel: "Open menu"}) {
	&#9776;
}
@ui.Dialog(ui.DialogProps{ID: "menu", Title: "Menu", Placement: ui.PlacementStart}) {
	@ui.Link(ui.LinkProps{Href: "/"}) {
		Home
	}
}
```

- `Placement`: `PlacementCenter` (default), `PlacementStart`, `PlacementEnd`, `PlacementBottom`.

## ConfirmDialog

<img src="images/confirm-dialog.png" alt="ConfirmDialog" width="480">

Asks before an HTMX request that is hard to undo. The focus starts on the cancel button.

```templ
@ui.DialogTrigger("remove", ui.ButtonProps{Variant: ui.Danger}) {
	Delete
}
@ui.ConfirmDialog(ui.ConfirmDialogProps{
	ID: "remove", Title: "Delete the user?", Message: "This cannot be undone.",
	Action: templ.Attributes{"hx-delete": "/users/1"},
})
```

## Popover

<img src="images/popover.png" alt="Popover" width="480">

Free content shown over the page. Escape or a click outside closes it. It is not an ARIA menu.

```templ
@ui.PopoverTrigger("actions", ui.ButtonProps{Variant: ui.Outline}) {
	Actions
}
@ui.Popover(ui.PopoverProps{ID: "actions"}) {
	@ui.ButtonLink(ui.LinkProps{Href: "/"}, ui.Ghost, ui.ButtonMd) {
		Go home
	}
}
```

- `Source` loads content when first opened (HTMX and Alpine.js).

## Menu

<img src="images/menu.png" alt="Menu" width="480">

A button that opens a list of actions, moved through with the arrow keys (Alpine.js).

```templ
@ui.Menu(ui.MenuProps{ID: "file", Label: "File", Items: []ui.MenuItem{
	{Label: "Open home", Href: "/"},
	{Label: "Rename", Attrs: templ.Attributes{"command": "show-modal", "commandfor": "edit"}},
}})
```

## Tooltip

<img src="images/tooltip.png" alt="Tooltip" width="480">

A short hint on a button, shown on hover and focus. Touch screens have no hover, so put nothing essential in it.

```templ
@ui.Tooltip(ui.TooltipProps{ID: "tip", Text: "Sends the report by e-mail"}, ui.ButtonProps{Variant: ui.Outline}) {
	Send
}
```

## Disclosure

<img src="images/disclosure.png" alt="Disclosure" width="480">

Shows and hides content with `details`, without JavaScript.

```templ
@ui.Disclosure(ui.DisclosureProps{Open: true}) {
	@ui.DisclosureSummary(ui.DisclosureSummaryProps{}) {
		Delivery time
	}
	<p>Two business days.</p>
}
```

- `Source` loads content when first shown (HTMX and Alpine.js).

## Accordion

<img src="images/accordion.png" alt="Accordion" width="480">

Sections that open and close, one at a time unless `Multiple` is set.

```templ
@ui.Accordion(ui.AccordionProps{ID: "faq", Items: []ui.AccordionItem{
	{Title: "Who can invite?", Source: "/faq/invite"},
	{Title: "How is it billed?", Source: "/faq/billing"},
}})
```

- An item takes `Content`, a component, or `Source`, loaded when first opened (HTMX and Alpine.js).

## HoverCard

<img src="images/hover-card.png" alt="HoverCard" width="480">

A link that previews its target on hover and focus; Escape hides the card. With `Source`, HTMX loads the card once. Touch screens never show it, so the link must lead to the same information. Keep the card to text and inline elements, as it may sit in a paragraph.

```templ
@ui.HoverCard(ui.HoverCardProps{ID: "ana", Href: "/users/ana", Source: "/users/ana/card"}) {
	Ana Souza
}
```

## ToggleTip

<img src="images/toggle-tip.png" alt="ToggleTip" width="480">

A button that shows a short explanation on click. Unlike a `Tooltip`, touch screens and keyboards reach it. It needs no script.

```templ
@ui.ToggleTip(ui.ToggleTipProps{ID: "billing", Label: "About billing", Text: "Billed every month."})
```

## Tour

<img src="images/tour.png" alt="Tour" width="480">

Steps through parts of the page (Alpine.js), outlining the element with each `Target` id. Without Alpine all the steps are shown.

```templ
@ui.PopoverTrigger("tour", ui.ButtonProps{}) {
	Start tour
}
@ui.Tour(ui.TourProps{ID: "tour", Label: "Welcome", Steps: []ui.TourStep{
	{Title: "Navigation", Text: "Your pages are in the menu.", Target: "menu"},
	{Title: "Team", Text: "Invite people here.", Target: "team"},
}})
```

## FloatingPanel

<img src="images/floating-panel.png" alt="FloatingPanel" width="480">

A window over the page that stays open. With Alpine it moves by dragging its button, or with the arrow keys. The position is not kept after it is rendered again.

```templ
@ui.PopoverTrigger("notes", ui.ButtonProps{}) {
	Open notes
}
@ui.FloatingPanel(ui.FloatingPanelProps{ID: "notes", Title: "Notes"}) {
	<p>It stays open while you use the page.</p>
}
```
