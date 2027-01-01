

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

## VisuallyHidden

Text for screen readers only, so there is no picture.

```templ
@ui.VisuallyHidden(ui.SlotProps{}) {
	Opens in a new tab
}
```
