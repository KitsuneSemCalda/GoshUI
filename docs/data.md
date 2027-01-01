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
