package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
)

// attack tries to close an attribute, an element and a textarea.
const attack = `"'></textarea></template><script>x()</script><img src=x onerror=x()>`

// Every text that may come from a user is escaped.
func TestUserTextIsEscaped(t *testing.T) {
	options := []Option{{Value: attack, Label: attack}}
	described := []Option{{Value: attack, Label: attack, Description: attack}}
	items := []NavItem{{Label: attack, Href: "/"}}
	components := map[string]templ.Component{
		"addons":     InputField(InputFieldProps{ID: "a", Name: "a", Label: "a", Prefix: attack, Suffix: attack}),
		"toggle":     Toggle(ToggleProps{ID: "a", Name: attack, Label: attack, Value: attack, Icon: true}),
		"toggles":    ToggleGroup(CheckboxGroupProps{ID: "a", Name: attack, Label: attack, Options: options, Help: attack, Error: attack}),
		"overlay":    LinkOverlay(LinkProps{Href: attack}),
		"navbar":     Navbar(NavbarProps{ID: "a", Label: attack, MenuLabel: attack, Items: items}),
		"sidebar":    Sidebar(SidebarProps{ID: "a", Label: attack, MenuLabel: attack, Sections: []NavSection{{Title: attack, Items: items}}}),
		"colormode":  ColorModeButton(ColorModeButtonProps{LightLabel: attack, DarkLabel: attack, SystemLabel: attack}),
		"color":      ColorPicker(ColorPickerProps{ID: "a", Name: attack, Label: attack, Help: attack, Error: attack, SwatchesLabel: attack, Swatches: []string{"#ffffff"}}),
		"dropzone":   FileField(FileFieldProps{ID: "a", Name: attack, Label: attack, Dropzone: true, DropLabel: attack}),
		"signature":  SignaturePad(SignaturePadProps{ID: "a", Name: attack, Label: attack, Help: attack, Error: attack, ClearLabel: attack, Typed: true, TypedValue: attack, TypedLabel: attack}),
		"avatars":    AvatarGroup(AvatarGroupProps{Label: attack, Max: 1, MoreLabel: func(int) string { return attack }, Avatars: []AvatarProps{{Name: attack}, {Name: attack}}}),
		"time":       Time(TimeProps{At: on(1, 1), Layout: attack}),
		"qr":         QRCode(QRCodeProps{Value: attack, Label: attack}),
		"marquee":    Marquee(MarqueeProps{Label: attack, PauseLabel: attack}),
		"timer":      Timer(TimerProps{ID: "a", Label: attack, Duration: time.Second, Source: attack, DoneLabel: attack, StartLabel: attack, PauseLabel: attack, ResetLabel: attack}),
		"sparkline":  Sparkline(SparklineProps{Label: attack, Values: []float64{1, 2}, Format: NumberFormat{Suffix: attack}}),
		"bars":       BarChart(BarChartProps{Label: attack, Points: []ChartPoint{{Label: attack, Value: 1}}, Format: NumberFormat{Prefix: attack}}),
		"pie":        PieChart(DonutChartProps{Label: attack, Points: []ChartPoint{{Label: attack, Value: 1}}, Format: NumberFormat{Prefix: attack}}),
		"cascade":    CascadeSelect(CascadeSelectProps{ID: "a", Name: attack, Label: attack, Levels: []string{attack, attack}, Options: []CascadeOption{{Value: attack, Label: attack, Children: []CascadeOption{{Value: attack, Label: attack}}}}, Values: []string{attack, attack}, Placeholder: attack, Help: attack, Error: attack, Source: attack}),
		"glyph":      Icon(IconProps{Label: attack, ViewBox: attack}),
		"field":      Field(FieldProps{ID: "a", Name: attack, Label: attack, Help: attack, Error: attack}),
		"styled":     SelectField(SelectFieldProps{ID: "a", Name: attack, Label: attack, Options: options, Placeholder: attack, Styled: true}),
		"donut":      DonutChart(DonutChartProps{Label: attack, Points: []ChartPoint{{Label: attack, Value: 1}}, Format: NumberFormat{Prefix: attack}}),
		"sort":       SortHeader(SortHeaderProps{ID: "a", Label: attack, URL: attack}),
		"selectcell": SelectCell(SelectCellProps{Name: attack, Value: attack, Label: attack}),
		"selectall":  SelectAllHeader(attack),
		"tour":       Tour(TourProps{ID: "a", Label: attack, BackLabel: attack, NextLabel: attack, DoneLabel: attack, CloseLabel: attack, Steps: []TourStep{{Title: attack, Text: attack}}}),
		"floating":   FloatingPanel(FloatingPanelProps{ID: "a", Title: attack, MoveLabel: attack, CloseLabel: attack}),
		"download":   DownloadButton(DownloadButtonProps{Href: attack, Filename: `"'><script>`}),
		"scatter":    ScatterChart(ScatterChartProps{ID: "a", Label: attack, XLabel: attack, YLabel: attack, Series: []ScatterSeries{{Name: attack, Points: []XY{{1, 2}}}}, Toggle: true, Source: attack, DataLabel: attack, SeriesLabel: attack, XFormat: NumberFormat{Prefix: attack}}),
		"radar":      RadarChart(RadarChartProps{ID: "a", Label: attack, Categories: []string{attack, attack, attack}, Series: []ChartSeries{{Name: attack, Values: []float64{1, 2, 3}}}, Toggle: true, Source: attack, DataLabel: attack, CategoryLabel: attack, Format: NumberFormat{Suffix: attack}}),
		"heatmap":    Heatmap(HeatmapProps{ID: "a", Label: attack, Columns: []string{attack}, Rows: []string{attack}, Values: [][]float64{{1}}, Source: attack, Format: NumberFormat{Prefix: attack}}),
		"range":      RangeSliderField(RangeSliderFieldProps{ID: "a", Name: attack, Label: attack, LowLabel: attack, HighLabel: attack, Help: attack, Error: attack, ValidateURL: attack}),
		"angle":      AngleSliderField(AngleSliderFieldProps{ID: "a", Name: attack, Label: attack, Help: attack, Error: attack, ValidateURL: attack}),
		"multi":      MultiCombobox(MultiComboboxProps{ID: "a", Name: attack, Label: attack, Options: []Option{{Value: attack, Label: attack}}, Values: []string{attack}, Required: true, Source: attack, ValidateURL: attack, EmptyLabel: attack, ChoiceError: attack, RequiredError: attack, RemoveLabel: attack, MaxLabel: attack, Help: attack, Error: attack}),
		"strength":   InputField(InputFieldProps{ID: "a", Name: attack, Label: attack, Type: InputPassword, Strength: true, StrengthLabel: attack, StrengthLevels: []string{attack, attack, attack, attack}}),
		"barlist":    BarList(BarListProps{ID: "a", Label: attack, Source: attack, Items: []BarListItem{{Label: attack, Value: 1, Href: attack}}, Format: NumberFormat{Prefix: attack}}),
		"segment":    BarSegment(BarSegmentProps{Label: attack, Points: []ChartPoint{{Label: attack, Value: 1}}, Format: NumberFormat{Suffix: attack}}),
		"linechart":  LineChart(LineChartProps{ID: "a", Label: attack, Categories: []string{attack, attack}, Series: []ChartSeries{{Name: attack, Values: []float64{1, 2}}}, Toggle: true, Source: attack, DataLabel: attack, CategoryLabel: attack, Format: NumberFormat{Prefix: attack}}),
		"areachart":  AreaChart(LineChartProps{ID: "a", Label: attack, Categories: []string{"a", "b"}, Series: []ChartSeries{{Name: attack, Values: []float64{1, 2}}}}),
		"input":      InputField(InputFieldProps{ID: "a", Name: attack, Label: attack, Value: attack, Help: attack, Error: attack}),
		"textarea":   TextareaField(TextareaFieldProps{ID: "a", Name: attack, Label: attack, Value: attack, MaxLength: 500}),
		"select":     SelectField(SelectFieldProps{ID: "a", Name: "a", Label: "a", Options: options, Value: attack, Placeholder: attack}),
		"checkbox":   Checkbox(CheckboxProps{ID: "a", Name: "a", Label: attack, Value: attack}),
		"radio":      RadioGroup(RadioGroupProps{ID: "a", Name: attack, Label: attack, Options: options, Value: attack}),
		"fieldset":   Fieldset(FieldsetProps{ID: "a", Label: attack, Help: attack, Error: attack}),
		"checks":     CheckboxGroup(CheckboxGroupProps{ID: "a", Name: attack, Label: attack, Options: described, Values: []string{attack}, SelectAll: attack, Help: attack, Error: attack}),
		"cards":      CheckboxCards(CheckboxGroupProps{ID: "a", Name: attack, Label: attack, Options: described}),
		"radiocards": RadioCards(RadioGroupProps{ID: "a", Name: attack, Label: attack, Options: described, Value: attack}),
		"dot":        StatusDot(StatusDotProps{Label: attack, Source: attack}),
		"ring":       ProgressCircle(ProgressCircleProps{Label: attack, Source: attack}),
		"quote":      Blockquote(BlockquoteProps{Cite: attack, Href: attack}),
		"highlight":  Highlight(HighlightProps{Text: attack + attack, Query: []string{"<script", `"'>`}}),
		"calendar":   Calendar(CalendarProps{ID: "a", Name: attack, Label: attack, Month: on(1, 1), Selected: on(2, 1), Help: attack, Error: attack, Weekdays: []string{attack, attack, attack, attack, attack, attack, attack}, MonthLabel: func(time.Time) string { return attack }, DayLabel: func(time.Time) string { return attack }, URL: func(time.Time) string { return attack }, PreviousLabel: attack, NextLabel: attack}),
		"datepicker": DatePicker(DatePickerProps{ID: "a", Name: attack, Label: attack, Help: attack, CalendarURL: attack, OpenLabel: attack, LoadError: attack}),
		"listbox":    Listbox(ListboxProps{ID: "a", Name: attack, Label: attack, Options: options, Multiple: true, CountLabel: attack}),
		"tree":       TreeView(TreeViewProps{Label: attack, LoadError: attack, Nodes: []TreeNode{{Label: attack, Source: attack}, {Label: attack, Href: "/"}, {Label: attack}}}),
		"hovercard":  HoverCard(HoverCardProps{ID: "a", Href: attack, Source: attack}),
		"toggletip":  ToggleTip(ToggleTipProps{ID: "a", Label: attack, Text: attack}),
		"actionbar":  ActionBar(ActionBarProps{Name: attack, Label: attack, CountLabel: attack, ClearLabel: attack}),
		"carousel":   Carousel(CarouselProps{ID: "a", Label: attack, PreviousLabel: attack, NextLabel: attack, Slides: []Slide{{Label: attack, Source: attack}}}),
		"swatch":     ColorSwatch(ColorSwatchProps{Color: "#fff", Label: attack, ShowLabel: true}),
		"scrollarea": ScrollArea(ScrollAreaProps{Label: attack, NextURL: attack}),
		"splitter":   Splitter(SplitterProps{ID: "a", Label: attack, Name: attack, SaveURL: attack, Start: templ.Raw(""), End: templ.Raw("")}),
		"combobox":   Combobox(ComboboxProps{ID: "a", Name: attack, Label: attack, Options: options, Value: attack, EmptyLabel: attack, ChoiceError: attack}),
		"options":    ComboboxOptions("a", options),
		"tags":       TagsField(TagsFieldProps{ID: "a", Name: attack, Label: attack, Values: []string{attack}, RemoveLabel: attack}),
		"number":     NumberField(NumberFieldProps{ID: "a", Name: attack, Label: attack, Error: attack}),
		"slider":     SliderField(SliderFieldProps{ID: "a", Name: attack, Label: attack}),
		"file":       FileField(FileFieldProps{ID: "a", Name: attack, Label: attack, Accept: attack, MaxSize: 1, SizeError: attack}),
		"tooltip":    Tooltip(TooltipProps{ID: "a", Text: attack}, ButtonProps{}),
		"menu":       Menu(MenuProps{ID: "a", Label: attack, Items: []MenuItem{{Label: attack}}}),
		"copy":       CopyButton(CopyButtonProps{Text: attack, Label: attack}),
		"confirm":    ConfirmDialog(ConfirmDialogProps{ID: "a", Title: attack, Message: attack, Action: templ.Attributes{"hx-post": "/"}}),
		"dialog":     Dialog(DialogProps{ID: "a", Title: attack, CloseLabel: attack, Source: attack, LoadError: attack}),
		"icon":       IconButton(attack, ButtonProps{}),
		"close":      CloseButton(CloseButtonProps{Label: attack}),
		"group":      ButtonGroup(ButtonGroupProps{Label: attack}),
		"skip":       SkipNav(SkipNavProps{Label: attack}),
		"datalist":   DataList(DataListProps{Items: []DataItem{{Label: attack, Value: attack}}}),
		"timeline":   Timeline(TimelineProps{Items: []TimelineItem{{Title: attack, Description: attack, When: attack}}}),
		"tag":        Tag(TagProps{Label: attack, RemoveLabel: attack, Remove: templ.Attributes{"hx-delete": attack}}),
		"codeblock":  CodeBlock(CodeBlockProps{Label: attack, Text: attack, Copy: true, CopyLabel: attack}),
		"segments":   SegmentedControl(RadioGroupProps{ID: "a", Name: attack, Label: attack, Options: options, Value: attack}),
		"rating":     Rating(RatingProps{ID: "a", Name: attack, Label: attack, Help: attack, ValueLabel: func(int, int) string { return attack }}),
		"stars":      RatingDisplay(RatingDisplayProps{Label: attack}),
		"pin":        PinInput(PinInputProps{ID: "a", Name: attack, Label: attack, Help: attack, Error: attack}),
		"editable":   Editable(EditableProps{ID: "a", Label: attack, Value: attack, EditURL: attack, EditLabel: attack}),
		"editform":   EditableForm(EditableFormProps{ID: "a", Name: attack, Label: attack, Value: attack, Error: attack, SaveURL: attack, CancelURL: attack}),
		"image":      Image(ImageProps{Src: attack, Alt: attack, Fallback: attack}),
		"popover":    Popover(PopoverProps{ID: "a", Source: attack, LoadError: attack}),
		"disclosure": Disclosure(DisclosureProps{Source: attack, LoadError: attack}),
		"breadcrumb": Breadcrumb(NavProps{Label: attack, Items: items}),
		"tabnav":     TabNav(NavProps{Items: items}),
		"table":      Table(TableProps{Caption: attack}),
		"avatar":     Avatar(AvatarProps{Name: attack, Src: "/a.png"}),
		"progress":   Progress(ProgressProps{Label: attack, Source: attack}),
		"spinner":    Spinner(SpinnerProps{Label: attack}),
		"skeleton":   Skeleton(SkeletonProps{Label: attack, Source: attack}),
		"steps":      Steps(StepsProps{Items: []string{attack}, Label: attack}),
		"stat":       Stat(StatProps{Label: attack, Value: attack, Help: attack}),
		"empty":      EmptyState(EmptyStateProps{Title: attack, Description: attack}),
		"accordion":  Accordion(AccordionProps{ID: "a", LoadError: attack, Items: []AccordionItem{{Title: attack, Source: attack}}}),
		"tabs":       Tabs(TabsProps{ID: "a", Label: attack, LoadError: attack, Items: []Tab{{Label: attack, Source: attack}}}),
	}
	for name, component := range components {
		got := render(t, component)
		for _, raw := range []string{"<script", "<img src=x", "</textarea></template>", `"'>`} {
			if strings.Contains(got, raw) {
				t.Errorf("%s: unescaped %q in %s", name, raw, got)
			}
		}
	}
}

// HTML attribute names ignore case, so the reserved ones must too.
func TestReservedAttributesIgnoreCase(t *testing.T) {
	password := func(attrs templ.Attributes) templ.Component {
		return InputField(InputFieldProps{ID: "p", Name: "p", Label: "P", Type: InputPassword, Attrs: attrs})
	}
	for name, component := range map[string]templ.Component{
		"value":   password(templ.Attributes{"VALUE": "secret"}),
		"type":    password(templ.Attributes{"Type": "text"}),
		"button":  Button(ButtonProps{Attrs: templ.Attributes{"TYPE": "submit"}}),
		"class":   Box(BoxProps{Attrs: templ.Attributes{"CLASS": "x"}}),
		"htmx":    Progress(ProgressProps{Label: "a", Source: "/a", Attrs: templ.Attributes{"data-hx-get": "/b"}}),
		"confirm": ConfirmDialog(ConfirmDialogProps{ID: "c", Title: "t", Message: "m", Action: templ.Attributes{"hx-post": "/", "Command": "x"}}),
	} {
		var out strings.Builder
		if err := component.Render(context.Background(), &out); err == nil || out.Len() != 0 {
			t.Errorf("%s: rendered %q", name, out.String())
		}
	}
}

// An ID ends up in CSS selectors, such as hx-target="#id".
func TestIDsCannotChangeSelectors(t *testing.T) {
	for _, id := range []string{"x,body", "a b", "a>b", "a.b", "a:hover", "1a", "#a", `a"`, "*", ""} {
		for name, component := range map[string]templ.Component{
			"toast":      Toast(ToastProps{Region: id}),
			"field":      InputField(InputFieldProps{ID: id, Name: "a", Label: "a", ValidateURL: "/v"}),
			"tooltip":    Tooltip(TooltipProps{ID: id, Text: "a"}, ButtonProps{}),
			"pagination": Pagination(PaginationProps{Page: 1, Pages: 1, URL: pageURL, Target: id}),
		} {
			// An empty Target means no Target.
			if id == "" && name == "pagination" {
				continue
			}
			if err := component.Render(context.Background(), &strings.Builder{}); err == nil {
				t.Errorf("%s accepted the ID %q", name, id)
			}
		}
	}
}

// Error messages end up in logs, so they do not repeat what users typed.
func TestErrorsDoNotRepeatValues(t *testing.T) {
	component := SelectField(SelectFieldProps{ID: "a", Name: "a", Label: "a", Value: "ana@example.com", Options: []Option{{Value: "x"}}})
	err := component.Render(context.Background(), &strings.Builder{})
	if err == nil || strings.Contains(err.Error(), "ana@") {
		t.Errorf("error = %v", err)
	}
}

// A link leaves the site only when it says so.
func TestExternalLinksAreDeclared(t *testing.T) {
	external := []string{
		"https://evil.example", "HTTP://evil.example", "http:evil.example", "//evil.example",
		`\\evil.example`, `/\evil.example`, "  //evil.example", "/\t/evil.example", "ht\ntps://evil.example",
		"ftp://evil.example", "ftps://evil.example", "FTPS:evil.example",
	}
	for _, href := range external {
		items := []NavItem{{Label: "a", Href: href}}
		for name, component := range map[string]templ.Component{
			"link":       Link(LinkProps{Href: href}),
			"button":     ButtonLink(LinkProps{Href: href}, Solid, ButtonMd),
			"breadcrumb": Breadcrumb(NavProps{Items: items}),
			"overlay":    LinkOverlay(LinkProps{Href: href}),
			"sort":       SortHeader(SortHeaderProps{ID: "s", Label: "a", URL: href}),
			"download":   DownloadButton(DownloadButtonProps{Href: href}),
			"navbar":     Navbar(NavbarProps{ID: "n", Items: items}),
			"sidebar":    Sidebar(SidebarProps{ID: "s", Sections: []NavSection{{Items: items}}}),
			"tabs":       TabNav(NavProps{Items: items}),
			"menu":       Menu(MenuProps{ID: "m", Label: "a", Items: []MenuItem{{Label: "a", Href: href}}}),
			"pagination": Pagination(PaginationProps{Page: 1, Pages: 2, URL: func(int) string { return href }}),
		} {
			var out strings.Builder
			if err := component.Render(context.Background(), &out); err == nil || out.Len() != 0 {
				t.Errorf("%s accepted %q: %s", name, href, out.String())
			}
		}
	}
	for _, href := range []string{"/a", "a", "?page=2", "#top", "mailto:a@b.co", "tel:123", "/a//b"} {
		if isExternal(href) {
			t.Errorf("%q is not on another site", href)
		}
	}

	const rel = `rel="noopener noreferrer"`
	items := []NavItem{{Label: "a", Href: "https://go.dev", External: true}}
	assertContains(t, Link(LinkProps{Href: "https://go.dev", External: true}), rel)
	assertContains(t, TabNav(NavProps{Items: items}), rel)
	assertContains(t, Menu(MenuProps{ID: "m", Label: "a", Items: []MenuItem{{Label: "a", Href: "https://go.dev", External: true}}}), rel)
}
