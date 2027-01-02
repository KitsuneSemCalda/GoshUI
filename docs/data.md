# Data display

[All components](README.md)

## Table

<img src="images/table.png" alt="Table" width="480">

A native table that scrolls sideways on narrow screens. The caption is read by screen readers and not shown.

```templ
@ui.Table(ui.TableProps{Caption: "Members"}) {
	<thead>
		<tr><th scope="col">Name</th><th scope="col">Role</th></tr>
	</thead>
	<tbody>
		<tr><td>Ana Souza</td><td>Administrator</td></tr>
	</tbody>
}
```

## Avatar

<img src="images/avatar.png" alt="Avatar" width="480">

A person or account. Initials are shown without `Src` or when the picture fails.

```templ
@ui.Avatar(ui.AvatarProps{Name: "Ana Souza", Size: ui.AvatarLg})
```

- `Size`: `AvatarMd` (default), `AvatarSm`, `AvatarLg`.

## Stat

<img src="images/stat.png" alt="Stat" width="480">

One figure with its name.

```templ
@ui.Stat(ui.StatProps{Label: "Members", Value: "42", Help: "since Monday"})
```

- `Source` refreshes it every five seconds (HTMX).

## List

<img src="images/list.png" alt="List" width="480">

A `ul`, or an `ol` with `MarkerNumber`. The children are `li` elements.

```templ
@ui.List(ui.ListProps{Marker: ui.MarkerNumber}) {
	<li>Create the account</li>
	<li>Confirm the e-mail</li>
}
```

- `Marker`: `MarkerBullet` (default), `MarkerNumber`, `MarkerNone`.

## DataList

<img src="images/data-list.png" alt="DataList" width="480">

Names and their values as a description list, as in the details of a record.

```templ
@ui.DataList(ui.DataListProps{Horizontal: true, Items: []ui.DataItem{
	{Label: "Name", Value: "Ana Souza"},
	{Label: "Role", Value: "Administrator"},
}})
```

- `Horizontal` puts each value beside its name where there is room.
- `Content`, a component, replaces `Value`.

## Timeline

<img src="images/timeline.png" alt="Timeline" width="480">

Events in sequence, shown in the order given.

```templ
@ui.Timeline(ui.TimelineProps{Items: []ui.TimelineItem{
	{Title: "Account created", When: "2 March"},
	{Title: "Plan changed", When: "9 March", Description: "Now on the team plan."},
}})
```

- `When` is the date as shown. `Time` adds its machine-readable form.
- `Content` adds a component below the description.

## Tag

<img src="images/tag.png" alt="Tag" width="480">

A short neutral label that may be removed. For a status, use [Badge](feedback.md#badge).

```templ
@ui.Tag(ui.TagProps{Label: "Design"})
@ui.Tag(ui.TagProps{Label: "Go", Dismissible: true})
@ui.Tag(ui.TagProps{Label: "HTMX", Remove: templ.Attributes{"hx-delete": "/tags/htmx"}})
```

- `Dismissible` removes it from the page only (Alpine.js).
- `Remove` asks the server (HTMX). Answer with status 200 and an empty body: HTMX does not swap a 204.
- With `theme.Script` and Alpine.js, the focus moves to the next control after a removal.

## Code and Kbd

<img src="images/code.png" alt="Code and Kbd" width="480">

Code, or a key to press, within a line of text.

```templ
<p>
	{ "Run " }
	@ui.Code(ui.CodeProps{}) {
		make test
	}
	{ " and press " }
	@ui.Kbd(ui.SlotProps{}) {
		Esc
	}
	{ " to close." }
</p>
```

## CodeBlock

<img src="images/code-block.png" alt="CodeBlock" width="480">

Several lines of code, kept as written. Long lines scroll, also with the keyboard.

```templ
@ui.CodeBlock(ui.CodeBlockProps{Label: "Install", Copy: true, Text: "go get github.com/KitsuneSemCalda/GoshUI\ngo mod vendor"})
```

- `Label` is required and names the block.
- `Copy` adds a button (Alpine.js).

## TreeView

<img src="images/tree-view.png" alt="TreeView" width="480">

Nested lists whose branches are native `details` elements. Alpine adds the arrow keys. A node with `Source` is loaded when first opened: answer with `ui.TreeNodes`.

```templ
@ui.TreeView(ui.TreeViewProps{Label: "Files", Nodes: []ui.TreeNode{
	{Label: "ui", Children: []ui.TreeNode{{Label: "button.go", Href: "/files/button"}}},
	{Label: "vendor", Source: "/files/vendor"},
}})
```

## ActionBar

<img src="images/action-bar.png" alt="ActionBar" width="480">

The actions on the checked rows. It counts the checkboxes named `Name` and, with Alpine, hides while none is checked. Put it in their form, and check on the server which rows the person may act on.

```templ
@ui.ActionBar(ui.ActionBarProps{Name: "user", Label: "Selected users"}) {
	@ui.Button(ui.ButtonProps{Type: ui.TypeSubmit}) {
		Archive
	}
}
```

## ColorSwatch

<img src="images/color-swatch.png" alt="ColorSwatch" width="480">

A sample of a color that is data, such as that of a product. `Color` must be hexadecimal.

```templ
@ui.ColorSwatch(ui.ColorSwatchProps{Color: "#005fcc", Label: "Ocean", ShowLabel: true})
```

## AvatarGroup

<img src="images/avatar-group.png" alt="AvatarGroup" width="480">

Avatars overlapped in a list. Past `Max`, the rest are counted; `MoreLabel` names the count.

```templ
@ui.AvatarGroup(ui.AvatarGroupProps{Label: "Reviewers", Max: 3, Avatars: []ui.AvatarProps{
	{Name: "Ana Souza"}, {Name: "Bo Lima"}, {Name: "Cy Reis"}, {Name: "Dee Alves"}, {Name: "Eli Nunes"},
}})
```

## Formatting and Time

<img src="images/format.png" alt="Formatting and Time" width="480">

`ui.FormatNumber` and `ui.FormatBytes` write text for any component, on the server. `Time` renders a `time` element that machines can read.

```templ
<p>{ ui.FormatNumber(1234567.5, ui.NumberFormat{Decimals: 2, Prefix: "$ "}) }</p>
<p>{ ui.FormatBytes(1500000) }</p>
<p>
	@ui.Time(ui.TimeProps{At: time.Date(2027, time.March, 4, 0, 0, 0, 0, time.UTC)})
</p>
```

## QRCode

<img src="images/qr-code.png" alt="QRCode" width="480">

A QR code drawn in SVG on the server. It is always black on white, so that readers can read it. Anyone who sees it can read it. Show the same address nearby for those who cannot scan.

```templ
@ui.QRCode(ui.QRCodeProps{Value: "https://example.com/invite/4815", Label: "Invitation link"})
```

## Sparkline

<img src="images/sparkline.png" alt="Sparkline" width="480">

A small line of a series, in SVG drawn on the server. Screen readers hear the label and every value.

```templ
@ui.Sparkline(ui.SparklineProps{Label: "Visits", Values: []float64{3, 7, 5, 9, 8, 12}})
```

## BarChart

<img src="images/bar-chart.png" alt="BarChart" width="480">

A table of names and values with horizontal bars. `Max` sets the value of a full bar.

```templ
@ui.BarChart(ui.BarChartProps{Label: "Sales by region", Points: []ui.ChartPoint{{Label: "North", Value: 40}, {Label: "South", Value: 25}, {Label: "East", Value: 10}}})
```

## DonutChart

<img src="images/donut-chart.png" alt="DonutChart" width="480">

Parts of a whole, up to six, with a legend of values and shares.

```templ
@ui.DonutChart(ui.DonutChartProps{Label: "Sales by region", Points: []ui.ChartPoint{{Label: "North", Value: 40}, {Label: "South", Value: 25}, {Label: "East", Value: 10}}})
```

## PieChart

<img src="images/pie-chart.png" alt="PieChart" width="480">

A `DonutChart` without the hole, with the same props.

```templ
@ui.PieChart(ui.DonutChartProps{Label: "Sales by region", Points: []ui.ChartPoint{{Label: "North", Value: 40}, {Label: "South", Value: 25}, {Label: "East", Value: 10}}})
```

## LineChart and AreaChart

<img src="images/line-chart.png" alt="LineChart" width="480">

<img src="images/area-chart.png" alt="AreaChart" width="480">

Up to six series over categories, in SVG drawn on the server. The lines differ by dashes as well as color, the vertical axis always includes zero, and every value is in a table that opens under the chart. With `Toggle`, the legend hides and shows lines (Alpine.js). With `Source`, HTMX replaces the chart every five seconds, and what was hidden or opened stays so (Alpine.js); answer without `Source` to stop. `DataLabel` and `CategoryLabel` translate the table.

```templ
@ui.LineChart(ui.LineChartProps{ID: "traffic", Label: "Traffic", Toggle: true, Categories: []string{"Jan", "Feb"}, Series: []ui.ChartSeries{{Name: "Visits", Values: []float64{20, 45}}}})
@ui.AreaChart(ui.LineChartProps{ID: "signups", Label: "Signups", Categories: []string{"Jan", "Feb"}, Series: []ui.ChartSeries{{Name: "Free", Values: []float64{12, 19}}}})
```

## ScatterChart

<img src="images/scatter-chart.png" alt="ScatterChart" width="480">

Points by two measures, up to six groups, each with its own shape as well as color. `XLabel` and `YLabel` name the axes, which go from the lowest value to the highest. `Toggle` and `Source` work as in `LineChart`.

```templ
@ui.ScatterChart(ui.ScatterChartProps{ID: "sizes", Label: "Sizes", XLabel: "Height", YLabel: "Weight", Series: []ui.ScatterSeries{{Name: "Cats", Points: []ui.XY{{X: 25, Y: 5}}}}})
```

## RadarChart

<img src="images/radar-chart.png" alt="RadarChart" width="480">

Series compared over three to twelve categories. Names longer than twelve characters are shortened in the drawing, not in the table. `Max` sets the value at the edge; `Toggle` and `Source` work as in `LineChart`.

```templ
@ui.RadarChart(ui.RadarChartProps{ID: "skills", Label: "Skills", Max: 10, Categories: []string{"Go", "HTML", "CSS"}, Series: []ui.ChartSeries{{Name: "Ana", Values: []float64{9, 7, 5}}}})
```

## Heatmap

<img src="images/heatmap.png" alt="Heatmap" width="480">

A native table whose cells are shaded from the lowest value to the highest, and show it. Wide tables scroll. With `Source`, which needs an `ID`, HTMX replaces its body every five seconds and the scroll position stays.

```templ
@ui.Heatmap(ui.HeatmapProps{Label: "Visits", Columns: []string{"Mon", "Tue"}, Rows: []string{"09h"}, Values: [][]float64{{12, 18}}})
```

## BarList

<img src="images/bar-list.png" alt="BarList" width="480">

A ranking, such as of pages or countries. `Sorted` puts the largest first, and an item with `Href` is a link, which needs `External` to leave the site. With `Source`, which needs an `ID`, HTMX refreshes it every five seconds.

```templ
@ui.BarList(ui.BarListProps{Label: "Top pages", Items: []ui.BarListItem{{Label: "/pricing", Value: 830, Href: "/pricing"}}})
```

## BarSegment

<img src="images/bar-segment.png" alt="BarSegment" width="480">

Parts of a whole, up to six, as one bar with a legend of values and shares. `Source`, with an `ID`, works as in `BarList`.

```templ
@ui.BarSegment(ui.BarSegmentProps{Label: "Plans", Points: []ui.ChartPoint{{Label: "Free", Value: 60}, {Label: "Team", Value: 40}}})
```

## Sorting and selection

<img src="images/table-sorting.png" alt="Sorting and selection" width="480">

`SortHeader` is a link to the table sorted by the server; with `Target`, HTMX replaces that element. `SelectCell` boxes send their values with a form, and `SelectAllHeader` needs a `Table` with `Selectable` (Alpine.js). Use an `ActionBar` with the same name for bulk actions. The server checks that the user may act on every value it receives.

```templ
@ui.Table(ui.TableProps{Caption: "Team", Selectable: true}) {
	<thead>
		<tr>
			@ui.SelectAllHeader("Select all")
			@ui.SortHeader(ui.SortHeaderProps{ID: "sort-name", Label: "Name", Sort: ui.SortAscending, URL: "/team?sort=desc"})
		</tr>
	</thead>
	<tbody>
		for _, name := range []string{"Ada", "Bo"} {
			<tr>
				@ui.SelectCell(ui.SelectCellProps{Name: "user", Value: name, Label: "Select " + name, Checked: name == "Ada"})
				<td>{ name }</td>
			</tr>
		}
	</tbody>
}
```
