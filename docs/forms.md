

## SegmentedControl

<img src="images/segmented-control.png" alt="SegmentedControl" width="480">

A choice of one drawn as a bar of segments, made of native radio buttons. Same props as `RadioGroup`; use it for a few short options.

```templ
@ui.SegmentedControl(ui.RadioGroupProps{
	ID: "view", Name: "view", Label: "View", Value: "list",
	Options: []ui.Option{{Value: "list", Label: "List"}, {Value: "board", Label: "Board"}},
})
```

## Rating

<img src="images/rating.png" alt="Rating" width="480">

A number of stars to choose, made of native radio buttons, so the arrow keys work without scripts. `RatingDisplay` only shows one.

```templ
@ui.Rating(ui.RatingProps{ID: "score", Name: "score", Label: "Score", Value: 3})
@ui.RatingDisplay(ui.RatingDisplayProps{Label: "Average", Value: 4})
```

- `Max` is the number of stars, 5 by default and at most 10.
- `ValueLabel` words each star for screen readers, "3 of 5" by default.

## PinInput

<img src="images/pin-input.png" alt="PinInput" width="480">

A short code, such as a one-time password. It is a single native input, so pasting and browser autofill work.

```templ
@ui.PinInput(ui.PinInputProps{ID: "code", Name: "code", Label: "One-time code", AutoSubmit: true})
```

- `Length` is 3 to 12, 6 by default. `Alphanumeric` accepts letters and `Mask` hides them.
- `AutoSubmit` sends the form once complete (Alpine.js).
- There is no `Value`: a code is never written back. The server must check it and limit the attempts.

## Editable

<img src="images/editable.png" alt="Editable" width="480">
<img src="images/editable-form.png" alt="Editable" width="480">

A value edited in place (HTMX). `Editable` shows it with a button that asks the server for the `EditableForm`; saving or cancelling asks for the `Editable` again.

```templ
// The page:
@ui.Editable(ui.EditableProps{ID: "town", Label: "Home town", Value: "Recife", EditURL: "/town/edit"})

// GET /town/edit answers with the form:
@ui.EditableForm(ui.EditableFormProps{
	ID: "town", Name: "town", Label: "Home town", Value: "Recife",
	SaveURL: "/town", CancelURL: "/town",
})
```

- Both share the `ID`, which is what gets replaced.
- After a save or a cancel, answer with `Focus: true` so that the focus returns to the button.
- Answer an invalid value with the form and its `Error`, with status 200.
- Escape cancels when `theme.Script` and Alpine.js are loaded.
- `Type` picks the input; passwords are rejected.
