# Navigation

[All components](README.md)

## Breadcrumb

<img src="images/breadcrumb.png" alt="Breadcrumb" width="480">

The path to the current page.

```templ
@ui.Breadcrumb(ui.NavProps{Items: []ui.NavItem{
	{Label: "Home", Href: "/"},
	{Label: "Users", Href: "/users", Current: true},
}})
```

## TabNav

<img src="images/tab-nav.png" alt="TabNav" width="480">

Links styled as tabs, one page per tab.

```templ
@ui.TabNav(ui.NavProps{Items: []ui.NavItem{
	{Label: "Home", Href: "/"},
	{Label: "Users", Href: "/users", Current: true},
}})
```

## Tabs

<img src="images/tabs.png" alt="Tabs" width="480">

Switches panels without leaving the page (Alpine.js). Without it, the panels are all shown, except those with a `Source`.

```templ
@ui.Tabs(ui.TabsProps{ID: "account", Label: "Account", Items: []ui.Tab{
	{Label: "Summary", Source: "/summary"},
	{Label: "History", Source: "/history"},
}})
```

- `Selected` is the index of the first panel shown.

## Pagination

<img src="images/pagination.png" alt="Pagination" width="480">

Links between the pages of a list.

```templ
@ui.Pagination(ui.PaginationProps{Page: 5, Pages: 9, URL: func(page int) string {
	return "/users?page=" + strconv.Itoa(page)
}})
```

- `Target` replaces an element with HTMX instead of loading the page.

## Steps

<img src="images/steps.png" alt="Steps" width="480">

Where the user is in a sequence.

```templ
@ui.Steps(ui.StepsProps{Items: []string{"Account", "Payment", "Review"}, Current: 1})
```
