# Theming

[All components](README.md)

The theme is a set of `--gosh-*` properties in [`theme/goshui.css`](../theme/goshui.css). Override them in your own `:root` rule: a brand changes no component.

## Brand colors

```css
:root {
  --gosh-color-primary: #5b21b6;
  --gosh-color-on-primary: #ffffff;
  --gosh-color-success: #047857;
}

/* Dark colors go here. Repeat them under data-theme="system" inside a
   prefers-color-scheme: dark query if you offer it. */
:root[data-theme="dark"] {
  --gosh-color-primary: #c4b5fd;
  --gosh-color-on-primary: #1e1b4b;
}
```

| Color | Used for | Goes with |
| --- | --- | --- |
| `primary` | The main action | `on-primary` |
| `danger`, `success`, `warning`, `info` | States | `on-danger`, `on-success`, `on-warning`, `on-info` |
| `foreground`, `muted` | Text | `background`, `surface` |
| `border`, `focus` | Outlines | |

`primary-hover`, `highlight` and the `*-subtle` tints are mixed from these, so they follow.

Check the contrast of your own colors: GoshUI only tests its defaults. Text needs 4.5:1 against what is behind it, including each status color on its own subtle tint, and borders and the focus outline need 3:1.

## Palettes

`Palette` picks the semantic color of a `Button`, `ButtonLink`, `Link`, `Badge`, `Alert`, `Tag`, `Avatar`, `Toast`, `Checkbox`, `Switch`, `Progress` or `ProgressCircle`: `PalettePrimary`, `PaletteNeutral`, `PaletteDanger`, `PaletteSuccess`, `PaletteWarning` or `PaletteInfo`. The zero value, `PaletteAuto`, keeps the color of the `Status` or `Variant`.

```templ
@ui.Button(ui.ButtonProps{Palette: ui.PaletteSuccess}) {
	Approve
}
```

<img src="images/palettes.png" alt="Palettes" width="480">

## Variants and appearances

Buttons have a `Variant`: `Solid`, `Outline`, `Ghost`, `Subtle`, `Plain` and `Danger`, which has its own color. `Badge`, `Alert`, `Tag` and `Avatar` have an `Appearance`: `AppearanceOutline`, `AppearanceSolid`, `AppearanceSubtle` and `AppearancePlain`.

<img src="images/appearances.png" alt="Variants and appearances" width="480">

<img src="images/accents.png" alt="Palettes of switches, checkboxes and progress bars" width="480">

Color is never the only sign: keep the text saying what the state is.

## Sizes

`SizeSm`, `SizeMd` (the zero value) and `SizeLg` mean the same everywhere. `ButtonSize` and `AvatarSize` are the same type. Buttons, avatars and the fields `InputField`, `TextareaField`, `SelectField`, `NumberField`, `Combobox`, `DatePicker`, `PinInput` and `TagsField` take their height from three tokens, and `Listbox` sizes its text with `ControlSize`; `Badge`, `Tag` and `Spinner` scale too.

<img src="images/sizes.png" alt="Sizes" width="480">

```css
/* A roomier application. */
:root {
  --gosh-control-sm: 2.25rem;
  --gosh-control-md: 2.75rem;
  --gosh-control-lg: 3.25rem;
}
```

Keep controls at least 1.5rem tall, so that they are easy to hit.

## Other tokens

Spacing (`--gosh-space-*`), type (`--gosh-font-*`, `--gosh-text-*`, `--gosh-leading-*`), radius (`--gosh-radius-*`), shadows (`--gosh-shadow-*`), motion (`--gosh-motion-*`, `--gosh-ease-standard`), focus (`--gosh-focus-*`) and layers (`--gosh-layer-*`). Breakpoints are in `@theme`, since media queries cannot read properties.

## Theme of a part of the page

<img src="images/theme.png" alt="A dark part of a light page" width="480">

`Theme` shows its children in `ThemeLight` or `ThemeDark`, whatever the theme of the page.

```templ
@ui.Theme(ui.ThemeProps{Mode: ui.ThemeDark}) {
	...
}
```

A scope declares its colors again, so a brand set only in `:root` does not reach it. Repeat it for the scope:

```css
:root,
.gosh-theme[data-theme="light"] {
  --gosh-color-primary: #5b21b6;
}

:root[data-theme="dark"],
.gosh-theme[data-theme="dark"] {
  --gosh-color-primary: #c4b5fd;
  --gosh-color-on-primary: #1e1b4b;
}
```
