

## Center

<img src="images/center.png" alt="Center" width="480">

Children in the middle, one below the other. Give it a height to center them vertically.

```templ
@ui.Center(ui.CenterProps{Class: "min-h-32"}) {
	@ui.Spinner(ui.SpinnerProps{})
	<p>Loading the report</p>
}
```

- `Inline` takes only the width of the children.

## Wrap

<img src="images/wrap.png" alt="Wrap" width="480">

A row that continues on the next line when full. For a row that does not wrap, use `Stack`.

```templ
@ui.Wrap(ui.WrapProps{Gap: ui.GapSm}) {
	for _, city := range []string{"Recife", "Rio de Janeiro", "Salvador", "Fortaleza", "Belo Horizonte", "Porto Alegre"} {
		@ui.Tag(ui.TagProps{Label: city})
	}
}
```

- `Gap`, `Align` and `Justify` are those of `Stack`.

## AspectRatio

<img src="images/aspect-ratio.png" alt="AspectRatio" width="480">

Keeps a shape while the width changes. The child, such as an `Image` or a `video`, fills it.

```templ
@ui.AspectRatio(ui.AspectRatioProps{Ratio: ui.RatioSquare, Class: "w-40"}) {
	@ui.Image(ui.ImageProps{Src: "/picture.svg", Alt: "Hills at sunrise"})
}
```

- `Ratio`: `RatioVideo` (default), `RatioSquare`, `RatioPhoto`, `RatioPortrait`, `RatioWide`.

## Image

<img src="images/image.png" alt="Image" width="480">

A native `img` that never grows wider than its container, and loads when it comes near.

```templ
@ui.Image(ui.ImageProps{Src: "/picture.svg", Alt: "Hills at sunrise", Width: 640, Height: 360})
```

- `Alt` is required, unless `Decorative`.
- Give `Width` and `Height` to keep the page from moving.
- `Eager` loads at once, for a picture seen without scrolling.
- `Fallback` is shown if `Src` fails (Alpine.js).

## VisuallyHidden

Text for screen readers only, so there is no picture.

```templ
@ui.VisuallyHidden(ui.SlotProps{}) {
	Opens in a new tab
}
```
