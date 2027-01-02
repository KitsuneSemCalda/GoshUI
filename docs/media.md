# Media

[All components](README.md)

Pictures and the shape they keep. Only the `Fallback` of an `Image` needs Alpine.js. For the picture of a person, see [Avatar](data.md#avatar).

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

## AspectRatio

<img src="images/aspect-ratio.png" alt="AspectRatio" width="480">

Keeps a shape while the width changes. The child, such as an `Image` or a `video`, fills it.

```templ
@ui.AspectRatio(ui.AspectRatioProps{Ratio: ui.RatioSquare, Class: "w-40"}) {
	@ui.Image(ui.ImageProps{Src: "/picture.svg", Alt: "Hills at sunrise"})
}
```

- `Ratio`: `RatioVideo` (default), `RatioSquare`, `RatioPhoto`, `RatioPortrait`, `RatioWide`.

## Carousel

<img src="images/carousel.png" alt="Carousel" width="480">

Slides side by side, scrolled with CSS snapping; it never moves by itself. Alpine adds the buttons. A slide with `Source` is loaded when it comes into view.

```templ
@ui.Carousel(ui.CarouselProps{ID: "tour", Label: "Tour", Slides: []ui.Slide{
	{Label: "Welcome", Content: welcome()},
	{Label: "Figures", Source: "/tour/figures"},
}})
```

## Marquee

<img src="images/marquee.png" alt="Marquee" width="480">

Content scrolling in a loop, with CSS only. It stops on hover, focus or its Pause box, and stays still with reduced motion. The children are rendered twice, so they must not have ids.

```templ
@ui.Marquee(ui.MarqueeProps{Label: "Partners"}) {
	<span>Northwind</span>
	<span>Contoso</span>
	<span>Fabrikam</span>
}
```
