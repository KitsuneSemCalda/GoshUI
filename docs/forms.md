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
