# Layout

[All components](README.md)

Plain HTML and Tailwind: no HTMX, Alpine.js or JavaScript.

## Box

<img src="images/box.png" alt="Box" width="480">

A single element with no styling of its own. `As` picks the element.

```templ
@ui.Box(ui.BoxProps{As: ui.AsSection, Class: "rounded-md bg-surface p-4"}) {
	A plain section with its own classes.
}
```

- `As`: `AsDiv` (default), `AsSection`, `AsArticle`, `AsNav`, `AsMain`, `AsHeader`, `AsFooter`, `AsAside`, `AsForm`, `AsUL`, `AsOL`, `AsLI`.

## Stack

<img src="images/stack.png" alt="Stack" width="480">

Children in a flex column or row with even spacing. In a column, children stretch to its width unless `Align` says otherwise.

```templ
@ui.Stack(ui.StackProps{Direction: ui.Row, Gap: ui.GapSm}) {
	@ui.Box(ui.BoxProps{Class: "rounded-md border border-border bg-surface p-3"}) {
		One
	}
	@ui.Box(ui.BoxProps{Class: "rounded-md border border-border bg-surface p-3"}) {
		Two
	}
	@ui.Box(ui.BoxProps{Class: "rounded-md border border-border bg-surface p-3"}) {
		Three
	}
}
```

- `Direction`: `Column` (default), `Row`.
- `Gap`: `GapMd` (default), `GapNone`, `GapXs`, `GapSm`, `GapLg`, `GapXl`.
- `Align` and `Justify` keep the CSS default when unset.

## Grid

<img src="images/grid.png" alt="Grid" width="480">

Equal columns that collapse on narrow screens.

```templ
@ui.Grid(ui.GridProps{Columns: ui.ThreeColumns}) {
	<div>One</div>
	<div>Two</div>
	<div>Three</div>
}
```

- `Columns`: `OneColumn` (default) to `FourColumns`. The number is the maximum, reached on wide screens.

## Container

<img src="images/container.png" alt="Container" width="480">

Centers its children and limits their width.

```templ
@ui.Container(ui.ContainerProps{As: ui.AsMain, Size: ui.ContainerSm}) {
	Centered content
}
```

- `Size`: `ContainerSm`, `ContainerMd`, `ContainerLg` (default), `ContainerXl`.

## Separator

<img src="images/separator.png" alt="Separator" width="480">

A thematic break, an `hr`.

```templ
@ui.Separator(ui.SlotProps{})
```

## Card

<img src="images/card.png" alt="Card" width="480">

Related content on a bordered surface, with optional `CardHeader`, `CardBody` and `CardFooter`.

```templ
@ui.Card(ui.CardProps{As: ui.AsArticle}) {
	@ui.CardHeader(ui.SlotProps{}) {
		@ui.Heading(ui.HeadingProps{Level: ui.H3}) {
			Profile
		}
	}
	@ui.CardBody(ui.SlotProps{}) {
		Ana Souza, administrator.
	}
	@ui.CardFooter(ui.SlotProps{}) {
		@ui.Button(ui.ButtonProps{Variant: ui.Outline}) {
			Cancel
		}
		@ui.Button(ui.ButtonProps{}) {
			Save
		}
	}
}
```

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
