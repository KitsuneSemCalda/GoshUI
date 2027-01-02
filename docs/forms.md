# Forms

[All components](README.md)

Every field has a visible label and accepts `Help` and `Error`; most also accept `Required`, `Disabled` and `ValidateURL`. With `ValidateURL`, HTMX posts a changed value and the server answers with the whole field, with status 200.

## InputField

<img src="images/input-field.png" alt="InputField" width="480">

A labeled input.

```templ
@ui.InputField(ui.InputFieldProps{
	ID: "email", Name: "email", Label: "E-mail",
	Type: ui.InputEmail, Value: "ana@", Error: "Enter a valid e-mail.",
})
```

- `Type`: `InputText` (default), `InputEmail`, `InputPassword`, `InputNumber`, `InputSearch`, `InputTel`, `InputURL`, `InputDate`.
- `Reveal` adds a button that shows a password (Alpine.js).
- A password is never written back: `Value` and `ValidateURL` are rejected.

## TextareaField

<img src="images/textarea-field.png" alt="TextareaField" width="480">

A labeled multiline input.

```templ
@ui.TextareaField(ui.TextareaFieldProps{ID: "bio", Name: "bio", Label: "Biography", MaxLength: 200})
```

- `MaxLength` limits the text and shows a counter (Alpine.js).

## SelectField

<img src="images/select-field.png" alt="SelectField" width="480">

A native select.

```templ
@ui.SelectField(ui.SelectFieldProps{
	ID: "role", Name: "role", Label: "Role", Placeholder: "Choose a role",
	Options: []ui.Option{{Value: "admin", Label: "Administrator"}},
})
```

## Styled SelectField

<img src="images/styled-select.png" alt="SelectField with Styled" width="480">

With `Styled`, the list of options follows the theme in browsers that support `appearance: base-select`. It is still the native `select`, so the keyboard, forms and screen readers work as before, and other browsers show their own list.

```templ
@ui.SelectField(ui.SelectFieldProps{ID: "role", Name: "role", Label: "Role", Styled: true, Options: roles})
```

## Field

<img src="images/field.png" alt="Field" width="480">

The label, hint and error of a field around a control of your own. Spread `ControlAttributes` on it: they carry the id, name, state, messages and, with `ValidateURL`, the HTMX request. The server answers with the whole `Field`.

```templ
templ meeting(props ui.FieldProps) {
	@ui.Field(props) {
		<input type="time" class="gosh-input" { props.ControlAttributes()... }/>
	}
}
```

## Checkbox

<img src="images/checkbox.png" alt="Checkbox" width="480">

A native checkbox.

```templ
@ui.Checkbox(ui.CheckboxProps{ID: "terms", Name: "terms", Label: "Accept the terms", Checked: true})
```

## Switch

<img src="images/switch.png" alt="Switch" width="480">

A checkbox announced and drawn as an on/off switch. Same props as `Checkbox`.

```templ
@ui.Switch(ui.CheckboxProps{ID: "alerts", Name: "alerts", Label: "E-mail alerts"})
```

## RadioGroup

<img src="images/radio-group.png" alt="RadioGroup" width="480">

Radio buttons in a fieldset named by its legend.

```templ
@ui.RadioGroup(ui.RadioGroupProps{
	ID: "access", Name: "access", Label: "Access", Value: "reader",
	Options: []ui.Option{{Value: "admin", Label: "Administrator"}, {Value: "reader", Label: "Reader"}},
})
```

## Fieldset

<img src="images/fieldset.png" alt="Fieldset" width="480">

Groups related fields under one legend. `Disabled` disables them all.

```templ
@ui.Fieldset(ui.FieldsetProps{ID: "address", Label: "Address"}) {
	@ui.InputField(ui.InputFieldProps{ID: "street", Name: "street", Label: "Street"})
}
```

## CheckboxGroup

<img src="images/checkbox-group.png" alt="CheckboxGroup" width="480">

Checkboxes that share a name: the server receives every checked value. An `Option` may have a `Description`.

- `Max` limits how many can be checked. It needs Alpine; check the limit on the server too.
- `SelectAll` adds a box that checks or clears the others. It needs Alpine, and cannot be used with `Max`.
- `ValidateURL` posts the group when it changes, and swaps in the answer.

There is no `Required`, which on a checkbox demands that very box. Validate on the server and answer with `Error`.

```templ
@ui.CheckboxGroup(ui.CheckboxGroupProps{
	ID: "notify", Name: "notify", Label: "Notify by", SelectAll: "All channels",
	Options: []ui.Option{{Value: "mail", Label: "E-mail"}, {Value: "sms", Label: "SMS"}},
})
```

## CheckboxCards and RadioCards

<img src="images/checkbox-cards.png" alt="CheckboxCards" width="480">

<img src="images/radio-cards.png" alt="RadioCards" width="480">

The same groups drawn as cards. The whole card is clickable, and the native box stays visible. `CheckboxCards` takes the props of `CheckboxGroup`, and `RadioCards` those of `RadioGroup`.

```templ
@ui.RadioCards(ui.RadioGroupProps{
	ID: "plan", Name: "plan", Label: "Plan",
	Options: []ui.Option{{Value: "free", Label: "Free", Description: "One user."}},
})
```

## NumberField

<img src="images/number-field.png" alt="NumberField" width="480">

A number input with buttons to decrease and increase it (Alpine.js).

```templ
@ui.NumberField(ui.NumberFieldProps{ID: "seats", Name: "seats", Label: "Seats", Value: 5, Min: 1, Max: 50})
```

- `Step` defaults to 1.

## SliderField

<img src="images/slider-field.png" alt="SliderField" width="480">

A native range input that shows its value (Alpine.js).

```templ
@ui.SliderField(ui.SliderFieldProps{ID: "quota", Name: "quota", Label: "Storage quota", Value: 40})
```

- `Min`, `Max` (default 100) and `Step` set the scale.

## RangeSliderField

<img src="images/range-slider.png" alt="RangeSliderField" width="480">

Two native range inputs on one track. Each thumb is a slider for the keyboard, named by `LowLabel` and `HighLabel`. The values are sent as `Name-low` and `Name-high`. Alpine.js keeps them from crossing; check them on the server with `ui.ParseRange`. The thumbs take the pointer, not the track.

```templ
@ui.RangeSliderField(ui.RangeSliderFieldProps{ID: "price", Name: "price", Label: "Price", Low: 20, High: 70})
```

## AngleSliderField

<img src="images/angle-slider.png" alt="AngleSliderField" width="480">

An angle from 0 to 359 degrees: a native range input, and a dial that can be dragged (Alpine.js).

```templ
@ui.AngleSliderField(ui.AngleSliderFieldProps{ID: "turn", Name: "turn", Label: "Rotation", Value: 135, Step: 15})
```

## MultiCombobox

<img src="images/multi-combobox.png" alt="MultiCombobox" width="480">

A `Combobox` that keeps several choices, shown as tags and each sent under `Name`. Enter chooses, Backspace on an empty input removes the last, and `Max` limits them, announcing `MaxLabel` when a choice is refused. `Source` searches on the server and `ValidateURL` posts the choices on each change. It needs Alpine.js; check on the server that every value is allowed.

```templ
@ui.MultiCombobox(ui.MultiComboboxProps{ID: "teams", Name: "teams", Label: "Teams", Values: []string{"web"}, Options: []ui.Option{{Value: "web", Label: "Web"}, {Value: "data", Label: "Data"}}})
```

## Password strength

<img src="images/password-strength.png" alt="Password strength" width="480">

`Strength` adds a meter below a password, worked out in the browser (Alpine.js) from its length and kinds of character. The password is sent nowhere. It is a hint, not a rule: the server decides what it accepts. `StrengthLabel` and `StrengthLevels` translate it.

```templ
@ui.InputField(ui.InputFieldProps{ID: "password", Name: "password", Label: "New password", Type: ui.InputPassword, Strength: true, Reveal: true})
```

## TagsField

<img src="images/tags-field.png" alt="TagsField" width="480">

Short values added with Enter or a comma and removed with their buttons or Backspace (Alpine.js).

```templ
@ui.TagsField(ui.TagsFieldProps{ID: "skills", Name: "skill", Label: "Skills", Values: []string{"Go", "HTMX"}})
```

- Each tag is sent as a `Name` parameter. `Max` limits how many.

## Combobox

<img src="images/combobox.png" alt="Combobox" width="480">

A text input that searches a list and submits the value of the chosen option (Alpine.js). Without Alpine.js, use `SelectField`.

```templ
@ui.Combobox(ui.ComboboxProps{
	ID: "country", Name: "country", Label: "Country",
	Options: []ui.Option{{Value: "br", Label: "Brazil"}},
})
```

- `Source` searches on the server (HTMX); answer with `ui.ComboboxOptions`.

## FileField

<img src="images/file-field.png" alt="FileField" width="480">

A native file input.

```templ
@ui.FileField(ui.FileFieldProps{ID: "photo", Name: "photo", Label: "Photo", Accept: "image/*", MaxSize: 1 << 20})
```

- `MaxSize` rejects large files in the browser (Alpine.js). Enforce it on the server with `upload.Files`.
- The form needs `hx-encoding` or `enctype` set to `multipart/form-data`.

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

## Listbox

<img src="images/listbox.png" alt="Listbox" width="480">

A native select that shows several options at once. `Multiple` lets more than one be chosen, and `CountLabel` counts them with Alpine. `ValidateURL` posts a changed choice.

```templ
@ui.Listbox(ui.ListboxProps{
	ID: "squads", Name: "squad", Label: "Squads", Multiple: true, CountLabel: "chosen",
	Options: []ui.Option{{Value: "core", Label: "Core"}, {Value: "web", Label: "Web"}},
})
```

## InputField addons

<img src="images/input-addons.png" alt="InputField addons" width="480">

`Prefix` and `Suffix` join short texts to the input, which are read as part of its description. `Action` joins a component, such as a button, to its end.

```templ
@ui.InputField(ui.InputFieldProps{ID: "price", Name: "price", Label: "Price", Prefix: "R$", Suffix: ".00"})
@ui.InputField(ui.InputFieldProps{ID: "find", Name: "find", Label: "Search", Action: searchButton()}) // a templ with a Button
```

## Toggle

<img src="images/toggle.png" alt="Toggle" width="480">

A button that stays pressed. It is a native checkbox, so a form sends it without scripts. With `Icon`, the children are shown and `Label` names it. `ValidateURL` posts changes (HTMX).

```templ
@ui.Toggle(ui.ToggleProps{ID: "bold", Name: "bold", Label: "Bold", Checked: true})
```

## ToggleGroup

<img src="images/toggle-group.png" alt="ToggleGroup" width="480">

Toggles in a row, where any number can be on. It takes the props of a `CheckboxGroup`, including `Max`, without `SelectAll`. For a single choice use `SegmentedControl`.

```templ
@ui.ToggleGroup(ui.CheckboxGroupProps{ID: "style", Name: "style", Label: "Style", Values: []string{"b"}, Options: []ui.Option{
	{Value: "b", Label: "Bold"}, {Value: "i", Label: "Italic"}, {Value: "u", Label: "Underline"},
}})
```

## ColorPicker

<img src="images/color-picker.png" alt="ColorPicker" width="480">

A native color input. With Alpine it also shows the hexadecimal value and the `Swatches`. Colors have six digits, such as `#005fcc`.

```templ
@ui.ColorPicker(ui.ColorPickerProps{ID: "brand", Name: "brand", Label: "Brand color", Value: "#005fcc", Swatches: []string{"#b91c1c", "#166534", "#005fcc"}})
```

## FileField Dropzone

<img src="images/dropzone.png" alt="FileField Dropzone" width="480">

`Dropzone` makes a large area to drop files on; the native input accepts the drop and Alpine marks the area. `Accept` does not limit dropped files, so check them on the server with `upload.Files`.

```templ
@ui.FileField(ui.FileFieldProps{ID: "files", Name: "files", Label: "Attachments", Multiple: true, Dropzone: true})
```

## SignaturePad

<img src="images/signature-pad.png" alt="SignaturePad" width="480">

A signature drawn with a pointer (Alpine.js). The form sends the strokes of an SVG path. Check them on the server with `ui.ValidateSignature` before keeping or showing them. Drawing needs a pointer: `Typed` adds an input to type a name instead, sent under `Name + "-typed"`. Accept either one on the server.

```templ
@ui.SignaturePad(ui.SignaturePadProps{ID: "sign", Name: "sign", Label: "Signature", Value: "M40 140L80 60L110 150L150 90L200 130L260 80L300 120L380 100", Typed: true})
```

## CascadeSelect

<img src="images/cascade-select.png" alt="CascadeSelect" width="480">

One native select per level of a tree, such as a country, its state and its city. `Levels` names each select. The form sends `Name` once per level, in order.

Without a `Source` the whole tree is in the page and Alpine shows the levels, so keep it small. With a `Source`, HTMX asks for the field again when a level changes, and `Branch` marks the options whose children the server still has to load.

```templ
@ui.CascadeSelect(ui.CascadeSelectProps{ID: "place", Name: "place", Label: "Place", Levels: []string{"Country", "City"}, Options: places})
```

```go
// The Source drops the choices that stopped following from those above.
path := ui.CascadePath(places, r.Form["place"])

// On submit, accept only a complete path of enabled options.
err := ui.ValidateCascade(places, r.PostForm["place"])
```

## Checkmark and Radiomark

<img src="images/checkmark.png" alt="Checkmark and Radiomark" width="480">

The look of a checkbox or radio button, for an element of yours that is selectable, such as a row. They are hidden from screen readers: the element around them must say the state.

```templ
@ui.Checkmark(ui.SelectionMarkProps{Checked: true})
@ui.Radiomark(ui.SelectionMarkProps{})
```
