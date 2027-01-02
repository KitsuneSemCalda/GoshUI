# Typography and links

[All components](README.md)

Plain HTML and Tailwind.

## Icon

<img src="images/icon.png" alt="Icon" width="480">

An SVG in the color of the text, around the shapes you give it; GoshUI ships no icon set. It is hidden from screen readers unless it has a `Label`. `Size` is `SizeSm`, `SizeMd` or `SizeLg`.

```templ
@ui.Icon(ui.IconProps{Label: "Favorite"}) {
	<path d="M12 2l3 7h7l-5.5 4.5L18.5 21 12 16.5 5.5 21l2-7.5L2 9h7z"></path>
}
```

## Heading

<img src="images/heading.png" alt="Heading" width="480">

`h1` to `h4`. Choose the level by the page outline and change the size with `Class`.

```templ
@ui.Heading(ui.HeadingProps{Level: ui.H1}) {
	Users
}
```

- `Level`: `H2` (default), `H1`, `H3`, `H4`.

## Text

<img src="images/text.png" alt="Text" width="480">

A paragraph or inline text.

```templ
@ui.Text(ui.TextProps{Size: ui.TextSm, Tone: ui.ToneMuted}) {
	No results.
}
```

- `As`: `TextP` (default), `TextSpan`, `TextDiv`.
- `Size`: `TextBase` (default), `TextSm`, `TextLg`.
- `Tone`: `ToneDefault`, `ToneMuted`, `ToneDanger`, `ToneSuccess`.

## Link

<img src="images/link.png" alt="Link" width="480">

An underlined anchor.

```templ
@ui.Link(ui.LinkProps{Href: "/users"}) {
	Users
}
```

- Unsafe schemes such as `javascript:` are replaced.
- An address on another site needs `External`, which adds `rel="noopener noreferrer"`.
- `Current` marks the link to the page being shown.

## ButtonLink

<img src="images/button-link.png" alt="ButtonLink" width="480">

An anchor that looks like a button, for navigation. It takes a variant and a size.

```templ
@ui.ButtonLink(ui.LinkProps{Href: "/users/new"}, ui.Solid, ui.ButtonMd) {
	New user
}
```

## Blockquote

<img src="images/blockquote.png" alt="Blockquote" width="480">

A quotation with its source. `Href` links the name in `Cite`; another site needs `External`.

```templ
@ui.Blockquote(ui.BlockquoteProps{Cite: "Ana Souza"}) {
	Less is more.
}
```

## Highlight

<img src="images/highlight.png" alt="Highlight" width="480">

Marks the parts of a text that match any of `Query`, ignoring case but not accents.

```templ
@ui.Highlight(ui.HighlightProps{Text: city.Name, Query: []string{search}})
```

## LinkBox and LinkOverlay

<img src="images/link-overlay.png" alt="LinkBox and LinkOverlay" width="480">

The link covers the whole `LinkBox`. Other links and buttons inside stay above it.

```templ
@ui.LinkBox(ui.BoxProps{Class: "rounded-md border border-border p-4"}) {
	@ui.LinkOverlay(ui.LinkProps{Href: "/post"}) {
		Release notes
	}
	<p>The whole card is clickable.</p>
}
```

## Prose

<img src="images/prose.png" alt="Prose" width="480">

Styles long text written in plain HTML. It does not sanitize: never put HTML from users in it with `templ.Raw`.

```templ
@ui.Prose(ui.SlotProps{}) {
	<h2>Release notes</h2>
	<p>Long text in plain HTML, with <a href="/more">links</a>.</p>
	<ul>
		<li>Lists</li>
		<li>Headings</li>
	</ul>
}
```

## Text styles

<img src="images/text-styles.png" alt="Text styles" width="480">

`Style` gives a `Text` or `Heading` the size, weight and line height of a role: `TextStyleDisplay`, `TextStyleTitle`, `TextStyleSubtitle`, `TextStyleBody`, `TextStyleCaption` or `TextStyleOverline`. A `Text` takes either `Size` or `Style`.

```templ
@ui.Text(ui.TextProps{Style: ui.TextStyleOverline}) {
	Billing
}
@ui.Heading(ui.HeadingProps{Level: ui.H1, Style: ui.TextStyleDisplay}) {
	Invoices
}
```

## Mark and Em

<img src="images/mark.png" alt="Mark and Em" width="480">

`Mark` highlights text that is relevant here and `Em` gives it stress emphasis. To mark the matches of a search, use `Highlight`. In running text, templ drops the spaces around a component: write them as `{ " " }`.

```templ
@ui.Mark(ui.SlotProps{}) {
	Due today
}
@ui.Em(ui.SlotProps{}) {
	not
}
```
