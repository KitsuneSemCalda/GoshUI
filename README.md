# GoshUI

**Composable interfaces. Native web. Less complexity.**

GoshUI is a UI component library and design system foundation for the **Gosh architecture**, combining Go, Templ, HTMX, Alpine.js, and Tailwind CSS.

Inspired by the architectural principles of Chakra UI, GoshUI aims to provide a cohesive foundation for building accessible, composable, type-safe, and customizable user interfaces without relying on React, virtual DOM, or client-side hydration.

## Core principles

- **Web-native first:** embrace the capabilities of the native web platform.
- **Composition over complexity:** build sophisticated interfaces from simple, reusable components.
- **Accessibility by design:** treat accessibility as an engineering requirement, not an afterthought.
- **Type safety:** leverage Go's type system to establish predictable component contracts.
- **Design system first:** centralize design tokens, semantic tokens, themes, and component variants.
- **Progressive enhancement:** introduce client-side behavior only where necessary.
- **Demand-driven development:** derive abstractions from real application requirements.
- **Minimal complexity:** avoid unnecessary dependencies, abstractions, and runtime overhead.

## Architectural identity

Gosh defines how web applications are structured, rendered, and orchestrated.

GoshUI defines how their interfaces are composed, styled, and made interactive.

GoshUI is neither a port nor a reimplementation of Chakra UI. It is an independent component library grounded in the architectural principles of Gosh.

**The web is already a platform. Build on it.**

## Installation

```sh
go get github.com/KitsuneSemCalda/GoshUI
go mod vendor
```

Import the theme in your stylesheet, after Tailwind:

```css
@import "tailwindcss";
@import "./vendor/github.com/KitsuneSemCalda/GoshUI/theme/goshui.css";
```

## Example application

[`examples/`](examples/) is a Gosh application with a presentation server and a small logic API:

```sh
mise install
make example   # http://127.0.0.1:8080
```

| Screen | Shows |
| --- | --- |
| Users (`/`) | Search, pagination, creation in a dialog, deletion and toasts |
| Sign in (`/signin`) | Credentials checked by the logic API |
| Sign up (`/signup`) | Server validation of a form and a cascading choice of place |
| Dashboard (`/dashboard`) | Figures, lazy content, numbers, tags and copying |
| Settings (`/settings`) | Tabs, theme choice, controls that save on change, city search and upload |

## Components

| Area | Components |
| --- | --- |
| Layout | `Box`, `Stack`, `Grid`, `Container`, `Separator`, `Card`, `CardHeader`, `CardBody`, `CardFooter`, `Center`, `Wrap`, `AspectRatio`, `Image`, `VisuallyHidden`, `SimpleGrid`, `Float`, `Sticky`, `Bleed`, `Flex`, `Theme` |
| Typography | `Heading`, `Text`, `Link`, `ButtonLink`, `Blockquote`, `Highlight`, `Icon`, `LinkBox`, `LinkOverlay`, `Prose`, `Mark`, `Em` |
| Forms | `Button`, `InputField`, `TextareaField`, `SelectField`, `Field`, `Checkbox`, `Switch`, `RadioGroup`, `RadioCards`, `CheckboxGroup`, `CheckboxCards`, `Fieldset`, `Listbox`, `RangeSliderField`, `AngleSliderField`, `MultiCombobox`, `Calendar`, `DatePicker`, `SegmentedControl`, `Rating`, `RatingDisplay`, `PinInput`, `Editable`, `EditableForm`, `Toggle`, `ToggleGroup`, `ColorPicker`, `SignaturePad`, `CascadeSelect`, `Checkmark`, `Radiomark` |
| Panels | `Carousel`, `ScrollArea`, `ScrollMore`, `Splitter`, `ColorSwatch`, `HoverCard`, `ToggleTip`, `ActionBar`, `TreeView`, `TreeNodes` |
| Feedback | `Alert`, `Badge`, `StatusDot`, `Spinner`, `Progress`, `ProgressCircle`, `ToastRegion`, `Toast` |
| App shell | `SkipNav`, `IconButton`, `CloseButton`, `ButtonGroup`, `Navbar`, `Sidebar`, `ColorModeButton`, `DownloadButton` |
| Overlays | `Dialog`, `DialogTrigger`, `DialogClose`, `Popover`, `PopoverTrigger`, `Disclosure`, `DisclosureSummary`, `Tour`, `FloatingPanel` |
| Navigation | `Breadcrumb`, `TabNav`, `Pagination` |
| Data | `Table`, `Avatar`, `List`, `DataList`, `Timeline`, `Tag`, `Code`, `Kbd`, `CodeBlock`, `AvatarGroup`, `Time`, `QRCode`, `Sparkline`, `BarChart`, `DonutChart`, `PieChart`, `LineChart`, `AreaChart`, `ScatterChart`, `RadarChart`, `Heatmap`, `BarList`, `BarSegment`, `SortHeader`, `SelectCell`, `SelectAllHeader` |
| Widgets | `Tabs`, `Menu`, `Combobox`, `ComboboxOptions`, `Tooltip`, `FileField` |
| More | `Accordion`, `NumberField`, `SliderField`, `TagsField`, `CopyButton`, `ConfirmDialog`, `Skeleton`, `Steps`, `Stat`, `EmptyState`, `Marquee`, `Timer` |

[`docs/`](docs/README.md) shows each one with a picture and how to use it. There is also an example of each in [`ui/`](ui/), in the `*example_test.go` files.

```go
@ui.Card(ui.CardProps{}) {
	@ui.InputField(ui.InputFieldProps{ID: "name", Name: "name", Label: "Name"})
	@ui.CardFooter(ui.SlotProps{}) {
		@ui.Button(ui.ButtonProps{Type: ui.TypeSubmit}) {
			Save
		}
	}
}
```

## Drawers and icon buttons

A drawer is a `Dialog` with a `Placement`: `PlacementStart`, `PlacementEnd` or `PlacementBottom`. `IconLabel` turns any button, including a `DialogTrigger`, into a square one with only an icon.

```templ
@ui.DialogTrigger("menu", ui.ButtonProps{Variant: ui.Ghost, IconLabel: "Open menu"}) {
	&#9776;
}
@ui.Dialog(ui.DialogProps{ID: "menu", Title: "Menu", Placement: ui.PlacementStart}) {
	...
}
```

## Helpers

`ui.FormatNumber` and `ui.FormatBytes` write numbers and sizes on the server, `ui.ColorModeFrom` reads the theme chosen with a `ColorModeButton`, and `ui.ValidateSignature` checks what a `SignaturePad` sends.

## Themes

Override the `--gosh-color-*` properties in your own `:root` rule to apply a brand. The light theme is the default. Set `data-theme="dark"` on `<html>` for the dark one, or `data-theme="system"` to follow the operating system. Override dark colors in `:root[data-theme="dark"]`.

`TextStyle` and `Surface` name roles of text and looks of blocks, and `Theme` themes a part of a page. `Palette`, `Appearance` and `Size` give components one scale of colors and sizes: see [theming](docs/theming.md).

## Toasts

Render one `ToastRegion` per page. Any HTMX response can then include a `Toast`, which is appended to the region out of band. The close button of a toast needs Alpine.

## Scripts

Interactive behavior is made of [Alpine.js](https://alpinejs.dev) components defined in [`theme/goshui.js`](theme/goshui.js). Serve it from `theme.Script`:

```go
mux.HandleFunc("GET /goshui.js", func(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Write(theme.Script)
})
```

Load it before Alpine.js, both deferred. HTMX is needed for the server options below and for `Toast`:

```html
<script src="/htmx.min.js" defer></script>
<script src="/goshui.js" defer></script>
<script src="/alpine.min.js" defer></script>
```

Until Alpine starts, the controls that only work with it stay hidden: the button of a `Menu` and the tabs of `Tabs`, whose panels without a `Source` are then all shown.

Alpine sets up content swapped in by HTMX on its own. Your own `x-*` attributes go in `Attrs`.

## Optional behavior

The zero value of each option keeps the component plain.

| Component | Option | Does | With |
| --- | --- | --- | --- |
| `InputField` | `Prefix`, `Suffix`, `Action` | Joins texts or a button to the input | HTML |
| `SelectField` | `Styled` | Themes the list of options | CSS |
| `CascadeSelect` | `Source` | Loads the next level on the server | HTMX |
| `Text`, `Heading` | `Style` | Sizes text by its role | CSS |
| `Box`, `LinkBox` | `Surface` | Background, outline or shadow | CSS |
| `FileField` | `Dropzone` | A large area to drop files on | Alpine |
| `Toggle`, `ToggleGroup`, `ColorPicker` | `ValidateURL` | Posts a changed value | HTMX |
| `SignaturePad` | `Typed` | Types a name instead of drawing | HTML |
| `SortHeader` | `Target` | Replaces the table instead of the page | HTMX |
| `Table` | `Selectable` | Checks all the rows | Alpine |
| `Timer` | `Source` | Loads content when a countdown ends | HTMX, Alpine |
| Form fields and `Combobox` | `ValidateURL` | Posts a changed value and replaces the field | HTMX |
| `Button` | `Indicator` | Spinner during a request | HTMX |
| `Tabs` | `Tab.Source` | Loads a panel when first shown | HTMX, Alpine |
| `Dialog`, `Popover`, `Disclosure` | `Source` | Loads content when first opened | HTMX, Alpine |
| `Progress` | `Source` | Refreshes every two seconds | HTMX |
| `Pagination` | `Target` | Replaces an element instead of the page | HTMX |
| `Combobox` | `Source` | Searches on the server | HTMX, Alpine |
| `InputField` | `Reveal` | Shows a password | Alpine |
| `InputField` | `Strength` | Measures a new password | Alpine |
| `RangeSliderField`, `AngleSliderField`, `MultiCombobox` | `ValidateURL` | Posts a changed value | HTMX |
| `MultiCombobox` | `Source` | Searches on the server | HTMX, Alpine |
| `TextareaField` | `MaxLength` | Counts characters | Alpine |
| `FileField` | `MaxSize` | Rejects large files before sending | Alpine |
| `Alert` | `Dismissible` | Can be closed | Alpine |
| `Toast` | `Duration` | Closes by itself | Alpine |
| `Image` | `Fallback` | Shows another picture when one fails | Alpine |
| `SegmentedControl`, `Rating`, `RadioCards`, `CheckboxGroup`, `CheckboxCards` | `ValidateURL` | Posts a changed choice | HTMX |
| `CheckboxGroup`, `CheckboxCards` | `Max`, `SelectAll` | Limits the choices, or checks them all | Alpine |
| `ProgressCircle` | `Source` | Refreshes every two seconds | HTMX |
| `StatusDot` | `Source` | Refreshes every five seconds | HTMX |
| `Calendar` | `URL` | Moves between months | HTMX |
| `DatePicker` | `CalendarURL` | Chooses the day in a calendar of the server | HTMX, Alpine |
| `Listbox` | `CountLabel` | Counts the chosen options | Alpine |
| `Listbox`, `DatePicker` | `ValidateURL` | Posts a changed choice | HTMX |
| `TreeView` | `TreeNode.Source` | Loads a branch when first opened | HTMX, Alpine |
| `HoverCard` | `Source` | Loads the card on first hover or focus | HTMX |
| `Carousel` | `Slide.Source` | Loads a slide when it comes into view | HTMX |
| `ScrollArea` | `NextURL` | Loads more at the end | HTMX |
| `Splitter` | `SaveURL` | Posts the new size | HTMX, Alpine |
| `PinInput` | `AutoSubmit` | Sends the form once complete | Alpine |
| `Editable` | `EditURL` | Edits a value in place | HTMX, Alpine |
| `Tag` | `Dismissible` | Can be removed from the page | Alpine |
| `Tag` | `Remove` | Removes it on the server | HTMX, Alpine |
| `CodeBlock` | `Copy` | Copies the code | Alpine |
| `Accordion` | `AccordionItem.Source` | Loads a section when first opened | HTMX, Alpine |
| `Skeleton` | `Source` | Loads content when it comes into view | HTMX |
| `Stat` | `Source` | Refreshes every five seconds | HTMX |
| `LineChart`, `AreaChart`, `ScatterChart`, `RadarChart` | `Toggle` | Hides and shows series | Alpine |
| `LineChart`, `AreaChart`, `ScatterChart`, `RadarChart` | `Source` | Refreshes every five seconds | HTMX, Alpine |
| `BarList`, `BarSegment`, `Heatmap` | `Source` | Refreshes every five seconds | HTMX |
| `NumberField`, `SliderField`, `TagsField` | `ValidateURL` | Posts a changed value | HTMX |

When a `Source` fails, `Dialog`, `Popover`, `Disclosure`, `Accordion` and `Tabs` announce it with the text of `LoadError`. A `Combobox` announces `EmptyLabel` when nothing matches, and keeps a form from sending text that chose no option, with `ChoiceError`.

`Tour`, `FloatingPanel`, `SignaturePad`, `ColorModeButton`, `Timer`, `Tabs`, `Menu`, `Combobox`, `MultiCombobox`, `RangeSliderField`, `AngleSliderField`, `Tooltip`, `Toast`, `NumberField`, `SliderField`, `TagsField`, `CopyButton`, `EditableForm`, a `CascadeSelect` without a `Source` and an `Avatar` with a picture always use Alpine. `Calendar`, `TreeView`, `ActionBar`, `Carousel`, `Splitter` and `HoverCard` use Alpine too, and stay usable without it, except for resizing a `Splitter`. `Editable` needs HTMX. Layout and typography are only HTML and Tailwind.

## Uploads

The `MaxSize` of a `FileField` only helps the user: enforce the limit on the server with [`upload.Files`](upload/).

```go
files, err := upload.Files(w, r, "photo", upload.Limits{MaxSize: 1 << 20})
if errors.Is(err, upload.ErrTooLarge) {
	// Answer with a message.
}
```

It bounds the request body and checks the size and number of files. It does not check their content.

## Security

Read [SECURITY.md](SECURITY.md). In short: wrap the server with `secure.Handler`, add `secure.HTMXConfig` to your pages and serve the CSP build of Alpine.js.

```go
handler := secure.Handler(mux, secure.Options{})
```

```templ
<meta name="htmx-config" content={ secure.HTMXConfig }/>
```

## Browser support

`Dialog` opens with the HTML `command` attribute. Browsers older than Chrome or Edge 135, Firefox 144 or Safari 26.2 need `goshui.js`. `Popover` and `Menu` sit next to their trigger where CSS anchor positioning is supported, and are centered elsewhere.
