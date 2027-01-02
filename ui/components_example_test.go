package ui_test

import (
	"strconv"

	"github.com/KitsuneSemCalda/GoshUI/ui"
	"github.com/a-h/templ"
)

func ExampleHeading() {
	render(ui.Heading(ui.HeadingProps{Level: ui.H1}), templ.Raw("Users"))
	// Output:
	// <h1 class="gosh-heading text-2xl">Users</h1>
}

func ExampleText() {
	render(ui.Text(ui.TextProps{Tone: ui.ToneMuted}), templ.Raw("No results."))
	// Output:
	// <p class="text-base text-muted">No results.</p>
}

func ExampleLink() {
	render(ui.Link(ui.LinkProps{Href: "/users"}), templ.Raw("Users"))
	// Output:
	// <a href="/users" class="gosh-link underline">Users</a>
}

func ExampleButtonLink() {
	render(ui.ButtonLink(ui.LinkProps{Href: "/users/new"}, ui.Solid, ui.ButtonMd), templ.Raw("New user"))
	// Output:
	// <a href="/users/new" class="gosh-button border-transparent bg-primary text-on-primary hover:bg-primary-hover min-h-control-md px-4 text-sm">New user</a>
}

func ExampleContainer() {
	render(ui.Container(ui.ContainerProps{As: ui.AsMain}), templ.Raw("..."))
	// Output:
	// <main class="mx-auto w-full px-4 max-w-5xl">...</main>
}

func ExampleGrid() {
	render(ui.Grid(ui.GridProps{Columns: ui.ThreeColumns}), templ.Raw("..."))
	// Output:
	// <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-stack-md">...</div>
}

func ExampleSeparator() {
	render(ui.Separator(ui.SlotProps{}))
	// Output:
	// <hr class="gosh-separator">
}

func ExampleCard() {
	render(ui.Card(ui.CardProps{As: ui.AsArticle}), templ.Raw("..."))
	// Output:
	// <article class="gosh-card">...</article>
}

func ExampleCardHeader() {
	render(ui.CardHeader(ui.SlotProps{}), templ.Raw("Title"))
	// Output:
	// <header>Title</header>
}

func ExampleCardBody() {
	render(ui.CardBody(ui.SlotProps{}), templ.Raw("Content"))
	// Output:
	// <div>Content</div>
}

func ExampleCardFooter() {
	render(ui.CardFooter(ui.SlotProps{}), templ.Raw("Actions"))
	// Output:
	// <footer class="gosh-card-footer">Actions</footer>
}

func ExampleTextareaField() {
	render(ui.TextareaField(ui.TextareaFieldProps{ID: "bio", Name: "bio", Label: "Bio"}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="bio-field"><label class="gosh-label" for="bio">Bio</label> <textarea class="gosh-input gosh-textarea" id="bio" name="bio"></textarea></div>
}

func ExampleSelectField() {
	render(ui.SelectField(ui.SelectFieldProps{
		ID: "role", Name: "role", Label: "Role",
		Options: []ui.Option{{Value: "admin", Label: "Admin"}},
	}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="role-field"><label class="gosh-label" for="role">Role</label> <select class="gosh-input" id="role" name="role"><option value="admin">Admin</option></select></div>
}

func ExampleCheckbox() {
	render(ui.Checkbox(ui.CheckboxProps{ID: "terms", Name: "terms", Label: "I accept"}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="terms-field"><div class="gosh-choice"><input class="gosh-check" id="terms" name="terms" type="checkbox"> <label class="gosh-label" for="terms">I accept</label></div></div>
}

func ExampleSwitch() {
	render(ui.Switch(ui.CheckboxProps{ID: "alerts", Name: "alerts", Label: "Alerts", Checked: true}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="alerts-field"><div class="gosh-choice"><input checked class="gosh-switch" id="alerts" name="alerts" role="switch" type="checkbox"> <label class="gosh-label" for="alerts">Alerts</label></div></div>
}

func ExampleRadioGroup() {
	render(ui.RadioGroup(ui.RadioGroupProps{
		ID: "plan", Name: "plan", Label: "Plan",
		Options: []ui.Option{{Value: "free", Label: "Free"}},
	}))
	// Output:
	// <fieldset class="flex flex-col gap-stack-xs" id="plan-field"><legend class="gosh-label">Plan</legend><div class="gosh-choice"><input class="gosh-check" id="plan-0" name="plan" type="radio" value="free"> <label for="plan-0">Free</label></div></fieldset>
}

func ExampleAlert() {
	render(ui.Alert(ui.AlertProps{Status: ui.StatusDanger}), templ.Raw("Could not save."))
	// Output:
	// <div class="gosh-alert border-danger text-danger" role="alert">Could not save.</div>
}

func ExampleBadge() {
	render(ui.Badge(ui.BadgeProps{Status: ui.StatusSuccess}), templ.Raw("Active"))
	// Output:
	// <span class="gosh-badge border-success text-success">Active</span>
}

func ExampleSpinner() {
	render(ui.Spinner(ui.SpinnerProps{Class: "htmx-indicator"}))
	// Output:
	// <span role="status" class="htmx-indicator"><span class="gosh-spinner" aria-hidden="true"></span> <span class="sr-only">Loading</span></span>
}

func ExampleProgress() {
	render(ui.Progress(ui.ProgressProps{Label: "Upload", Value: 40}))
	// Output:
	// <progress aria-label="Upload" class="gosh-progress" max="100" value="40"></progress>
}

func ExampleToastRegion() {
	render(ui.ToastRegion(ui.ToastRegionProps{ID: "toasts"}))
	// Output:
	// <div id="toasts" class="gosh-toast-region" aria-live="polite"></div>
}

func ExampleToast() {
	render(ui.Toast(ui.ToastProps{Region: "toasts", Status: ui.StatusSuccess}), templ.Raw("Saved."))
	// Output:
	// <div hx-swap-oob="beforeend:#toasts"><div class="gosh-toast border-success text-success" x-data="goshDismiss"><div>Saved.</div><button type="button" class="gosh-link gosh-close" aria-label="Dismiss" x-bind="close" hidden>&times;</button></div></div>
}

func ExampleDialog() {
	render(ui.Dialog(ui.DialogProps{ID: "edit", Title: "Edit user"}), templ.Raw("..."))
	// Output:
	// <dialog aria-labelledby="edit-title" class="gosh-dialog" id="edit"><div class="flex items-start justify-between gap-4 pb-4"><h2 class="gosh-heading text-lg" id="edit-title">Edit user</h2><button type="button" class="gosh-link gosh-close" command="close" commandfor="edit" aria-label="Close">&times;</button></div>...</dialog>
}

func ExampleDialogTrigger() {
	render(ui.DialogTrigger("edit", ui.ButtonProps{}), templ.Raw("Edit"))
	// Output:
	// <button class="gosh-button border-transparent bg-primary text-on-primary hover:bg-primary-hover min-h-control-md px-4 text-sm" command="show-modal" commandfor="edit" type="button">Edit</button>
}

func ExampleDialogClose() {
	render(ui.DialogClose("edit", ui.ButtonProps{Variant: ui.Outline}), templ.Raw("Cancel"))
	// Output:
	// <button class="gosh-button border-border text-foreground hover:bg-surface min-h-control-md px-4 text-sm" command="close" commandfor="edit" type="button">Cancel</button>
}

func ExamplePopover() {
	render(ui.Popover(ui.PopoverProps{ID: "actions"}), templ.Raw("..."))
	// Output:
	// <div class="gosh-popover" id="actions" popover="auto">...</div>
}

func ExamplePopoverTrigger() {
	render(ui.PopoverTrigger("actions", ui.ButtonProps{}), templ.Raw("Actions"))
	// Output:
	// <button class="gosh-button border-transparent bg-primary text-on-primary hover:bg-primary-hover min-h-control-md px-4 text-sm" popovertarget="actions" type="button">Actions</button>
}

func ExampleBreadcrumb() {
	render(ui.Breadcrumb(ui.NavProps{Items: []ui.NavItem{{Label: "Home", Href: "/"}}}))
	// Output:
	// <nav aria-label="Breadcrumb"><ol class="gosh-list-nav gosh-breadcrumb"><li><a href="/" class="gosh-link underline">Home</a></li></ol></nav>
}

func ExampleTabNav() {
	render(ui.TabNav(ui.NavProps{Items: []ui.NavItem{{Label: "Profile", Href: "/profile", Current: true}}}))
	// Output:
	// <nav aria-label="Sections"><ul class="gosh-list-nav"><li><a href="/profile" aria-current="page" class="gosh-tab">Profile</a></li></ul></nav>
}

func ExamplePagination() {
	render(ui.Pagination(ui.PaginationProps{
		Page: 1, Pages: 2,
		URL: func(n int) string { return "?page=" + strconv.Itoa(n) },
	}))
	// Output:
	// <nav aria-label="Pagination"><ul class="gosh-list-nav"><li><a href="?page=1" aria-current="page" class="gosh-page">1</a></li><li><a href="?page=2" class="gosh-page">2</a></li><li><a rel="next" href="?page=2" class="gosh-page">Next</a></li></ul></nav>
}

func ExampleTable() {
	render(ui.Table(ui.TableProps{Caption: "Users"}), templ.Raw("<tbody><tr><td>Ana</td></tr></tbody>"))
	// Output:
	// <div class="gosh-table-scroll" role="region" aria-label="Users" tabindex="0"><table class="gosh-table"><caption class="sr-only">Users</caption><tbody><tr><td>Ana</td></tr></tbody></table></div>
}

func ExampleAvatar() {
	render(ui.Avatar(ui.AvatarProps{Name: "Ana Souza"}))
	// Output:
	// <span role="img" aria-label="Ana Souza" class="gosh-avatar size-control-md text-sm">AS</span>
}

func ExampleAccordion() {
	render(ui.Accordion(ui.AccordionProps{
		ID:    "faq",
		Items: []ui.AccordionItem{{Title: "Shipping", Content: templ.Raw("<p>Two days.</p>")}},
	}))
	// Output:
	// <div class="gosh-accordion" id="faq"><details class="gosh-accordion-item" name="faq"><summary class="gosh-summary">Shipping</summary> <div class="pt-2"><p>Two days.</p></div></details></div>
}

func ExampleNumberField() {
	render(ui.NumberField(ui.NumberFieldProps{ID: "seats", Name: "seats", Label: "Seats", Value: 1, Min: 1, Max: 10}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="seats-field"><label class="gosh-label" for="seats">Seats</label><div class="flex items-center gap-2" x-data="goshStepper"><button type="button" class="gosh-button border-border text-foreground hover:bg-surface min-h-control-md px-4 text-base" aria-label="Decrease" aria-controls="seats" x-bind="decrease" hidden>−</button><input class="gosh-input" id="seats" max="10" min="1" name="seats" step="1" type="number" value="1" x-ref="input"><button type="button" class="gosh-button border-border text-foreground hover:bg-surface min-h-control-md px-4 text-base" aria-label="Increase" aria-controls="seats" x-bind="increase" hidden>+</button></div></div>
}

func ExampleSliderField() {
	render(ui.SliderField(ui.SliderFieldProps{ID: "volume", Name: "volume", Label: "Volume", Value: 50}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="volume-field"><label class="gosh-label" for="volume">Volume</label><div class="flex items-center gap-3" x-data="goshSlider"><input class="gosh-slider" id="volume" max="100" min="0" name="volume" step="1" type="range" value="50" x-bind="input"> <output class="min-w-10 text-sm" for="volume" x-text="value">50</output></div></div>
}

func ExampleTagsField() {
	render(ui.TagsField(ui.TagsFieldProps{ID: "skills", Name: "skill", Label: "Skills", Values: []string{"Go"}}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" data-name="skill" data-remove-label="Remove" id="skills-field" x-data="goshTags"><label class="gosh-label" for="skills">Skills</label><ul class="flex flex-wrap gap-2 empty:hidden" x-ref="list" aria-live="polite"><li class="gosh-tag"><span>Go</span> <input type="hidden" name="skill" value="Go"> <button type="button" class="gosh-link gosh-close" aria-label="Remove Go" x-bind="remove" hidden>&times;</button></li></ul><template x-ref="template"><li class="gosh-tag"><span></span> <input type="hidden" name="skill" value=""> <button type="button" class="gosh-link gosh-close" aria-label="Remove " x-bind="remove" hidden>&times;</button></li></template><input class="gosh-input" id="skills" type="text" x-bind="input"></div>
}

func ExampleCopyButton() {
	render(ui.CopyButton(ui.CopyButtonProps{Text: "go get example.com/x"}))
	// Output:
	// <span class="contents" x-data="goshCopy" data-text="go get example.com/x" data-label="Copy" data-copied="Copied" data-failed="Copy failed"><button class="gosh-button border-transparent bg-primary text-on-primary hover:bg-primary-hover min-h-control-md px-4 text-sm" hidden type="button" x-bind="button"><span x-text="text" aria-live="polite">Copy</span></button></span>
}

func ExampleConfirmDialog() {
	render(ui.ConfirmDialog(ui.ConfirmDialogProps{
		ID: "remove", Title: "Delete the user?", Message: "This cannot be undone.",
		Action: templ.Attributes{"hx-delete": "/users/1"},
	}))
	// Output:
	// <dialog id="remove" class="gosh-dialog" role="alertdialog" aria-labelledby="remove-title" aria-describedby="remove-message"><h2 class="gosh-heading text-lg" id="remove-title">Delete the user?</h2><p class="pt-2" id="remove-message">This cannot be undone.</p><div class="flex flex-wrap justify-end gap-2 pt-4"><button type="button" class="gosh-button border-border text-foreground hover:bg-surface min-h-control-md px-4 text-sm" command="close" commandfor="remove" autofocus>Cancel</button><button class="gosh-button border-transparent bg-danger text-on-danger hover:underline min-h-control-md px-4 text-sm" command="close" commandfor="remove" hx-delete="/users/1" type="button">Confirm</button></div></dialog>
}

func ExampleSkeleton() {
	render(ui.Skeleton(ui.SkeletonProps{Source: "/report", Lines: 2}))
	// Output:
	// <div class="flex flex-col gap-stack-sm" hx-get="/report" hx-push-url="false" hx-swap="outerHTML" hx-target="this" hx-trigger="intersect once" role="status"><span class="sr-only">Loading</span> <span class="gosh-skeleton w-full animate-pulse motion-reduce:animate-none" aria-hidden="true"></span><span class="gosh-skeleton w-2/3 animate-pulse motion-reduce:animate-none" aria-hidden="true"></span></div>
}

func ExampleSteps() {
	render(ui.Steps(ui.StepsProps{Items: []string{"Account", "Payment"}, Current: 1}))
	// Output:
	// <ol aria-label="Progress" class="gosh-steps"><li class="gosh-step" data-done><span class="gosh-step-number" aria-hidden="true">✓</span> <span>Account</span> <span class="sr-only">completed</span></li><li class="gosh-step" aria-current="step"><span class="gosh-step-number" aria-hidden="true">2</span> <span>Payment</span> </li></ol>
}

func ExampleStat() {
	render(ui.Stat(ui.StatProps{Label: "Users", Value: "42"}))
	// Output:
	// <dl class="gosh-stat"><dt class="text-sm text-muted">Users</dt><dd class="text-2xl font-bold">42</dd></dl>
}

func ExampleEmptyState() {
	render(ui.EmptyState(ui.EmptyStateProps{Title: "No users yet"}))
	// Output:
	// <div class="gosh-empty"><p class="text-lg font-bold">No users yet</p></div>
}

func ExampleTabs() {
	render(ui.Tabs(ui.TabsProps{
		ID: "account", Label: "Account",
		Items: []ui.Tab{{Label: "Profile", Content: templ.Raw("<p>Ana</p>")}},
	}))
	// Output:
	// <div class="flex flex-col gap-stack-md" id="account" x-data="goshTabs"><div role="tablist" aria-label="Account" class="gosh-list-nav" x-bind="list" hidden><button type="button" role="tab" class="gosh-tab" x-bind="tab" id="account-tab-0" aria-controls="account-panel-0" aria-selected="true" tabindex="0">Profile</button></div><div role="tabpanel" class="gosh-tabpanel" x-bind="panel" id="account-panel-0" aria-labelledby="account-tab-0" tabindex="0"><p>Ana</p></div></div>
}

func ExampleTooltip() {
	render(ui.Tooltip(ui.TooltipProps{ID: "send-hint", Text: "By e-mail"}, ui.ButtonProps{}), templ.Raw("Send"))
	// Output:
	// <span class="gosh-tooltip" x-data="goshTooltip" x-bind="root"><button aria-describedby="send-hint" class="gosh-button border-transparent bg-primary text-on-primary hover:bg-primary-hover min-h-control-md px-4 text-sm" type="button">Send</button><span role="tooltip" id="send-hint">By e-mail</span></span>
}

func ExampleMenu() {
	render(ui.Menu(ui.MenuProps{
		ID: "file", Label: "File",
		Items: []ui.MenuItem{{Label: "Open", Href: "/open"}},
	}))
	// Output:
	// <div class="contents" x-data="goshMenu"><button aria-haspopup="menu" class="gosh-button border-transparent bg-primary text-on-primary hover:bg-primary-hover min-h-control-md px-4 text-sm" hidden id="file-trigger" popovertarget="file" type="button" x-bind="trigger">File</button><div id="file" class="gosh-popover gosh-menu" popover="auto" role="menu" aria-labelledby="file-trigger" x-bind="list"><a href="/open" class="gosh-menuitem" role="menuitem">Open</a></div></div>
}

func ExampleCombobox() {
	render(ui.Combobox(ui.ComboboxProps{
		ID: "country", Name: "country", Label: "Country",
		Options: []ui.Option{{Value: "br", Label: "Brasil"}},
	}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="country-field" x-bind="root" x-data="goshCombobox"><label class="gosh-label" for="country">Country</label><div class="gosh-combobox"><input aria-autocomplete="list" aria-controls="country-list" aria-expanded="false" autocomplete="off" class="gosh-input" data-choice-error="Choose an option from the list." id="country" name="country-query" role="combobox" type="text" value="" x-bind="input" x-ref="input"><ul x-ref="list" x-bind="list" role="listbox" class="gosh-listbox" id="country-list" aria-label="Country" hidden><li role="option" class="gosh-option" id="country-list-0" data-value="br" aria-selected="false">Brasil</li></ul><p class="gosh-help text-muted" role="status" x-ref="status" data-text="No results"></p></div><input data-default="" id="country-value" name="country" type="hidden" value="" x-ref="value"></div>
}

func ExampleComboboxOptions() {
	render(ui.ComboboxOptions("city", []ui.Option{{Value: "rec", Label: "Recife"}}))
	// Output:
	// <li role="option" class="gosh-option" id="city-list-0" data-value="rec" aria-selected="false">Recife</li>
}

func ExampleFileField() {
	render(ui.FileField(ui.FileFieldProps{ID: "photo", Name: "photo", Label: "Photo", Accept: "image/*"}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="photo-field"><label class="gosh-label" for="photo">Photo</label> <input accept="image/*" class="gosh-input gosh-file" id="photo" name="photo" type="file"></div>
}

func ExampleIconButton() {
	render(ui.IconButton("Open menu", ui.ButtonProps{Variant: ui.Ghost}), templ.Raw("☰"))
	// Output:
	// <button aria-label="Open menu" class="gosh-button gosh-icon-button border-transparent text-foreground hover:bg-surface min-h-control-md text-sm min-w-control-md px-0" type="button"><span class="gosh-icon" aria-hidden="true">☰</span> </button>
}

func ExampleCloseButton() {
	render(ui.CloseButton(ui.CloseButtonProps{Attrs: templ.Attributes{"command": "close", "commandfor": "menu"}}))
	// Output:
	// <button aria-label="Close" class="gosh-button gosh-icon-button border-transparent text-foreground hover:bg-surface min-h-control-md min-w-control-md px-0 text-xl" command="close" commandfor="menu" type="button"><span class="gosh-icon" aria-hidden="true">&times;</span> </button>
}

func ExampleButtonGroup() {
	render(ui.ButtonGroup(ui.ButtonGroupProps{Label: "Text alignment", Attached: true}), templ.Raw("..."))
	// Output:
	// <div aria-label="Text alignment" class="gosh-button-group gosh-button-group-attached" role="group">...</div>
}

func ExampleSkipNav() {
	render(ui.SkipNav(ui.SkipNavProps{}))
	// Output:
	// <a href="#main" class="gosh-skip-nav underline">Skip to content</a>
}

func ExampleList() {
	render(ui.List(ui.ListProps{}), templ.Raw("<li>One</li>"))
	// Output:
	// <ul class="gosh-list gosh-list-bullet"><li>One</li></ul>
}

func ExampleDataList() {
	render(ui.DataList(ui.DataListProps{Items: []ui.DataItem{{Label: "Role", Value: "Admin"}}}))
	// Output:
	// <dl class="gosh-data-list"><div class="gosh-data-item"><dt class="text-sm text-muted">Role</dt><dd>Admin</dd></div></dl>
}

func ExampleTimeline() {
	render(ui.Timeline(ui.TimelineProps{Items: []ui.TimelineItem{{Title: "Account created", When: "2 March"}}}))
	// Output:
	// <ol class="gosh-timeline"><li class="gosh-timeline-item"><p class="font-medium">Account created</p><p class="text-sm text-muted">2 March</p></li></ol>
}

func ExampleTag() {
	render(ui.Tag(ui.TagProps{Label: "Go", Remove: templ.Attributes{"hx-delete": "/tags/go"}}))
	// Output:
	// <span class="gosh-tag" x-bind="server" x-data="goshDismiss"><span>Go</span> <button aria-label="Remove Go" class="gosh-link gosh-close" hx-delete="/tags/go" hx-swap="outerHTML" hx-target="closest .gosh-tag" type="button">&times;</button></span>
}

func ExampleCode() {
	render(ui.Code(ui.CodeProps{}), templ.Raw("go test"))
	// Output:
	// <code class="gosh-code">go test</code>
}

func ExampleKbd() {
	render(ui.Kbd(ui.SlotProps{}), templ.Raw("Esc"))
	// Output:
	// <kbd class="gosh-kbd">Esc</kbd>
}

func ExampleCodeBlock() {
	render(ui.CodeBlock(ui.CodeBlockProps{Label: "Install", Text: "go get example.com/pkg"}))
	// Output:
	// <div class="flex flex-col gap-stack-xs"><pre aria-label="Install" class="gosh-code-block" role="region" tabindex="0"><code>go get example.com/pkg</code></pre></div>
}

func ExampleSegmentedControl() {
	render(ui.SegmentedControl(ui.RadioGroupProps{
		ID: "view", Name: "view", Label: "View", Value: "list",
		Options: []ui.Option{{Value: "list", Label: "List"}, {Value: "board", Label: "Board"}},
	}))
	// Output:
	// <fieldset class="flex flex-col gap-stack-xs" id="view-field"><legend class="gosh-label">View</legend><div class="gosh-segments"><label class="gosh-segment"><input checked class="gosh-overlaid" id="view-0" name="view" type="radio" value="list"> <span>List</span></label><label class="gosh-segment"><input class="gosh-overlaid" id="view-1" name="view" type="radio" value="board"> <span>Board</span></label></div></fieldset>
}

func ExampleRating() {
	render(ui.Rating(ui.RatingProps{ID: "score", Name: "score", Label: "Score", Max: 2}))
	// Output:
	// <fieldset class="flex flex-col gap-stack-xs" id="score-field"><legend class="gosh-label">Score</legend><div class="gosh-rating"><label class="gosh-star"><input class="gosh-overlaid" id="score-0" name="score" type="radio" value="1"> <span class="gosh-star-glyph" aria-hidden="true"></span> <span class="sr-only">1 of 2</span></label><label class="gosh-star"><input class="gosh-overlaid" id="score-1" name="score" type="radio" value="2"> <span class="gosh-star-glyph" aria-hidden="true"></span> <span class="sr-only">2 of 2</span></label></div></fieldset>
}

func ExampleRatingDisplay() {
	render(ui.RatingDisplay(ui.RatingDisplayProps{Label: "Score", Value: 1, Max: 2}))
	// Output:
	// <span aria-label="Score: 1 of 2" class="gosh-rating" role="img"><span class="gosh-star-glyph" data-filled aria-hidden="true"></span><span class="gosh-star-glyph" aria-hidden="true"></span></span>
}

func ExamplePinInput() {
	render(ui.PinInput(ui.PinInputProps{ID: "code", Name: "code", Label: "Code"}))
	// Output:
	// <div class="flex flex-col gap-stack-xs" id="code-field"><label class="gosh-label" for="code">Code</label> <input autocapitalize="off" autocomplete="one-time-code" class="gosh-input gosh-pin" id="code" inputmode="numeric" maxlength="6" minlength="6" name="code" pattern="[0-9]{6}" spellcheck="false" type="text"></div>
}

func ExampleEditable() {
	render(ui.Editable(ui.EditableProps{ID: "name", Label: "Name", Value: "Ana", EditURL: "/name/edit"}))
	// Output:
	// <div class="gosh-editable" id="name"><span class="text-sm text-muted">Name</span><div class="flex flex-wrap items-center gap-2"><span>Ana</span> <button aria-label="Edit Name" class="gosh-button border-transparent text-foreground hover:bg-surface min-h-control-sm px-3 text-sm" hx-get="/name/edit" hx-push-url="false" hx-swap="outerHTML" hx-target="#name" id="name-edit" type="button">Edit</button></div></div>
}

func ExampleEditableForm() {
	render(ui.EditableForm(ui.EditableFormProps{
		ID: "name", Name: "name", Label: "Name", Value: "Ana", SaveURL: "/name", CancelURL: "/name",
	}))
	// Output:
	// <form class="gosh-editable" hx-post="/name" hx-push-url="false" hx-swap="outerHTML" hx-target="this" id="name" method="post" x-bind="form" x-data="goshEditable"><div class="flex flex-col gap-stack-xs" id="name-input-field"><label class="gosh-label" for="name-input">Name</label> <input autofocus class="gosh-input" id="name-input" name="name" type="text" value="Ana"></div><div class="flex flex-wrap gap-2"><button type="submit" class="gosh-button border-transparent bg-primary text-on-primary hover:bg-primary-hover min-h-control-sm px-3 text-sm">Save</button> <button type="button" class="gosh-button border-border text-foreground hover:bg-surface min-h-control-sm px-3 text-sm" hx-get="/name" hx-target="#name" hx-swap="outerHTML" x-ref="cancel">Cancel</button></div></form>
}

func ExampleCenter() {
	render(ui.Center(ui.CenterProps{}), templ.Raw("..."))
	// Output:
	// <div class="flex flex-col items-center justify-center">...</div>
}

func ExampleWrap() {
	render(ui.Wrap(ui.WrapProps{Gap: ui.GapSm}), templ.Raw("..."))
	// Output:
	// <div class="flex flex-wrap gap-stack-sm">...</div>
}

func ExampleAspectRatio() {
	render(ui.AspectRatio(ui.AspectRatioProps{Ratio: ui.RatioSquare}), templ.Raw("..."))
	// Output:
	// <div class="gosh-aspect aspect-square">...</div>
}

func ExampleImage() {
	render(ui.Image(ui.ImageProps{Src: "/team.jpg", Alt: "The team", Width: 640, Height: 360}))
	// Output:
	// <img src="/team.jpg" alt="The team" class="gosh-image object-cover" decoding="async" height="360" loading="lazy" width="640">
}

func ExampleVisuallyHidden() {
	render(ui.VisuallyHidden(ui.SlotProps{}), templ.Raw("Opens in a new tab"))
	// Output:
	// <span class="sr-only">Opens in a new tab</span>
}
