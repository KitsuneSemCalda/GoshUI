package ui

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
)

type probed struct {
	name  string
	props func() any // A pointer to fresh valid props.
	build func(any) templ.Component
}

func probe[P any](name string, build func(P) templ.Component, props func() P) probed {
	return probed{name,
		func() any { p := props(); return &p },
		func(p any) templ.Component { return build(*p.(*P)) },
	}
}

func probes() []probed {
	options := []Option{{Value: "a", Label: "A"}}
	items := []NavItem{{Label: "Home", Href: "/", Current: true}}
	points := []ChartPoint{{Label: "x", Value: 1}}
	series := []ChartSeries{{Name: "s", Values: []float64{1, 2}}}
	slot := func() SlotProps { return SlotProps{} }
	box := func() BoxProps { return BoxProps{} }
	link := func() LinkProps { return LinkProps{Href: "/a", Current: true} }
	checks := func() CheckboxGroupProps {
		return CheckboxGroupProps{ID: "a", Name: "a", Label: "a", Options: options, Help: "h", Error: "e", ValidateURL: "/v"}
	}
	toggles := func() CheckboxGroupProps { p := checks(); return p }
	radios := func() RadioGroupProps {
		return RadioGroupProps{ID: "a", Name: "a", Label: "a", Options: options, Value: "a", Help: "h", Error: "e", Required: true, Disabled: true, ValidateURL: "/v"}
	}
	check := func() CheckboxProps {
		return CheckboxProps{ID: "a", Name: "a", Label: "a", Value: "1", Checked: true, Help: "h", Error: "e", Required: true, Disabled: true, ValidateURL: "/v"}
	}
	donut := func() DonutChartProps { return DonutChartProps{Label: "l", Points: points} }
	lines := func() LineChartProps {
		return LineChartProps{ID: "a", Label: "l", Categories: []string{"a", "b"}, Series: series, Toggle: true, Source: "/s"}
	}
	mark := func() SelectionMarkProps { return SelectionMarkProps{Checked: true, Disabled: true} }
	return []probed{
		probe("SegmentedControl", SegmentedControl, radios),
		probe("Rating", Rating, func() RatingProps {
			return RatingProps{ID: "a", Name: "a", Label: "a", Value: 2, Help: "h", Error: "e", ValidateURL: "/v"}
		}),
		probe("RatingDisplay", RatingDisplay, func() RatingDisplayProps { return RatingDisplayProps{Label: "l"} }),
		probe("PinInput", PinInput, func() PinInputProps {
			return PinInputProps{ID: "a", Name: "a", Label: "a", Help: "h", Error: "e", Required: true, AutoSubmit: true, Mask: true}
		}),
		probe("Editable", Editable, func() EditableProps {
			return EditableProps{ID: "a", Label: "l", Value: "v", EditURL: "/e", Focus: true}
		}),
		probe("EditableForm", EditableForm, func() EditableFormProps {
			return EditableFormProps{ID: "a", Name: "a", Label: "a", SaveURL: "/s", CancelURL: "/c", Help: "h", Error: "e", Required: true}
		}),
		probe("Navbar", Navbar, func() NavbarProps { return NavbarProps{ID: "a", Label: "l", Items: items} }),
		probe("Sidebar", Sidebar, func() SidebarProps {
			return SidebarProps{ID: "a", Label: "l", Sections: []NavSection{{Title: "t", Items: items}}}
		}),
		probe("ColorModeButton", ColorModeButton, func() ColorModeButtonProps { return ColorModeButtonProps{} }),
		probe("Box", Box, box),
		probe("LinkBox", LinkBox, box),
		probe("Button", Button, func() ButtonProps { return ButtonProps{Indicator: true, Disabled: true} }),
		probe("Calendar", Calendar, func() CalendarProps {
			return CalendarProps{ID: "a", Name: "a", Label: "a", Month: on(1, 1), Help: "h", Error: "e", URL: func(time.Time) string { return "/m" }}
		}),
		probe("DatePicker", DatePicker, func() DatePickerProps {
			return DatePickerProps{ID: "a", Name: "a", Label: "a", Help: "h", Error: "e", CalendarURL: "/c", ValidateURL: "/v"}
		}),
		probe("CascadeSelect", CascadeSelect, func() CascadeSelectProps {
			return cascadeProps(func(p *CascadeSelectProps) { p.Help, p.Error, p.Required = "h", "e", true })
		}),
		probe("CascadeSelect source", CascadeSelect, func() CascadeSelectProps {
			return cascadeProps(func(p *CascadeSelectProps) { p.Source = "/s" })
		}),
		probe("Sparkline", Sparkline, func() SparklineProps { return SparklineProps{Label: "l", Values: []float64{1, 2}} }),
		probe("BarChart", BarChart, func() BarChartProps { return BarChartProps{Label: "l", Points: points} }),
		probe("DonutChart", DonutChart, donut),
		probe("PieChart", PieChart, donut),
		probe("Fieldset", Fieldset, func() FieldsetProps { return FieldsetProps{ID: "a", Label: "l", Help: "h", Error: "e"} }),
		probe("CheckboxGroup", CheckboxGroup, checks),
		probe("CheckboxCards", CheckboxCards, checks),
		probe("ToggleGroup", ToggleGroup, toggles),
		probe("RadioCards", RadioCards, radios),
		probe("RadioGroup", RadioGroup, radios),
		probe("Listbox", Listbox, func() ListboxProps {
			return ListboxProps{ID: "a", Name: "a", Label: "a", Options: options, Multiple: true, CountLabel: "c", Help: "h", Error: "e", ValidateURL: "/v"}
		}),
		probe("TreeView", TreeView, func() TreeViewProps {
			return TreeViewProps{Label: "l", Nodes: []TreeNode{{Label: "n", Source: "/s"}}}
		}),
		probe("Toggle", Toggle, func() ToggleProps {
			return ToggleProps{ID: "a", Name: "a", Label: "a", Value: "1", Checked: true, Disabled: true, ValidateURL: "/v"}
		}),
		probe("LinkOverlay", LinkOverlay, link),
		probe("Link", Link, link),
		probe("ButtonLink", func(p LinkProps) templ.Component { return ButtonLink(p, Solid, SizeMd) }, link),
		probe("RangeSliderField", RangeSliderField, func() RangeSliderFieldProps {
			return RangeSliderFieldProps{ID: "a", Name: "a", Label: "a", Low: 1, High: 2, Help: "h", Error: "e", ValidateURL: "/v"}
		}),
		probe("AngleSliderField", AngleSliderField, func() AngleSliderFieldProps {
			return AngleSliderFieldProps{ID: "a", Name: "a", Label: "a", Help: "h", Error: "e", ValidateURL: "/v"}
		}),
		probe("MultiCombobox", MultiCombobox, func() MultiComboboxProps {
			return MultiComboboxProps{ID: "a", Name: "a", Label: "a", Options: options, Values: []string{"a"}, Help: "h", Error: "e", Required: true, Source: "/s", ValidateURL: "/v"}
		}),
		probe("Field", Field, func() FieldProps { return FieldProps{ID: "a", Name: "a", Label: "a", Help: "h", Error: "e"} }),
		probe("Table", Table, func() TableProps { return TableProps{Caption: "c", Selectable: true} }),
		probe("Avatar", Avatar, func() AvatarProps { return AvatarProps{Name: "n", Src: "/a.png"} }),
		probe("Disclosure", Disclosure, func() DisclosureProps { return DisclosureProps{Open: true, Source: "/s"} }),
		probe("DisclosureSummary", DisclosureSummary, func() DisclosureSummaryProps { return DisclosureSummaryProps{} }),
		probe("List", List, func() ListProps { return ListProps{} }),
		probe("DataList", DataList, func() DataListProps { return DataListProps{Items: []DataItem{{Label: "l", Value: "v"}}} }),
		probe("Timeline", Timeline, func() TimelineProps { return TimelineProps{Items: []TimelineItem{{Title: "t"}}} }),
		probe("Tag", Tag, func() TagProps { return TagProps{Label: "l", Dismissible: true} }),
		probe("Code", Code, func() CodeProps { return CodeProps{} }),
		probe("CodeBlock", CodeBlock, func() CodeBlockProps { return CodeBlockProps{Label: "l", Text: "t", Copy: true} }),
		probe("Kbd", Kbd, slot),
		probe("ColorPicker", ColorPicker, func() ColorPickerProps {
			return ColorPickerProps{ID: "a", Name: "a", Label: "a", Help: "h", Error: "e", Swatches: []string{"#ffffff"}, ValidateURL: "/v"}
		}),
		probe("SignaturePad", SignaturePad, func() SignaturePadProps {
			return SignaturePadProps{ID: "a", Name: "a", Label: "a", Help: "h", Error: "e", Typed: true}
		}),
		probe("AvatarGroup", AvatarGroup, func() AvatarGroupProps {
			return AvatarGroupProps{Label: "l", Avatars: []AvatarProps{{Name: "n"}}}
		}),
		probe("Alert", Alert, func() AlertProps { return AlertProps{Dismissible: true} }),
		probe("Badge", Badge, func() BadgeProps { return BadgeProps{} }),
		probe("Spinner", Spinner, func() SpinnerProps { return SpinnerProps{Label: "l"} }),
		probe("Progress", Progress, func() ProgressProps { return ProgressProps{Label: "l", Value: 1, Source: "/s"} }),
		probe("ProgressCircle", ProgressCircle, func() ProgressCircleProps { return ProgressCircleProps{Label: "l", Source: "/s"} }),
		probe("ToastRegion", ToastRegion, func() ToastRegionProps { return ToastRegionProps{ID: "a"} }),
		probe("Toast", Toast, func() ToastProps { return ToastProps{Region: "a"} }),
		probe("HoverCard", HoverCard, func() HoverCardProps { return HoverCardProps{ID: "a", Href: "/a", Source: "/s"} }),
		probe("ToggleTip", ToggleTip, func() ToggleTipProps { return ToggleTipProps{ID: "a", Label: "l", Text: "t"} }),
		probe("ActionBar", ActionBar, func() ActionBarProps { return ActionBarProps{Name: "a", Label: "l"} }),
		probe("TextareaField", TextareaField, func() TextareaFieldProps {
			return TextareaFieldProps{ID: "a", Name: "a", Label: "a", Help: "h", Error: "e", Required: true, Disabled: true, MaxLength: 5, ValidateURL: "/v"}
		}),
		probe("SelectField", SelectField, func() SelectFieldProps {
			return SelectFieldProps{ID: "a", Name: "a", Label: "a", Options: options, Help: "h", Error: "e", Required: true, Disabled: true, ValidateURL: "/v"}
		}),
		probe("InputField", InputField, func() InputFieldProps {
			return InputFieldProps{ID: "a", Name: "a", Label: "a", Value: "v", Help: "h", Error: "e", Required: true, Disabled: true, ValidateURL: "/v"}
		}),
		probe("InputField password", InputField, func() InputFieldProps {
			return InputFieldProps{ID: "a", Name: "a", Label: "a", Type: InputPassword, Reveal: true, Strength: true}
		}),
		probe("Checkbox", Checkbox, check),
		probe("Switch", Switch, check),
		probe("ScatterChart", ScatterChart, func() ScatterChartProps {
			return ScatterChartProps{ID: "a", Label: "l", XLabel: "x", YLabel: "y", Series: []ScatterSeries{{Name: "s", Points: []XY{{1, 2}}}}, Toggle: true, Source: "/s"}
		}),
		probe("RadarChart", RadarChart, func() RadarChartProps {
			return RadarChartProps{ID: "a", Label: "l", Categories: []string{"a", "b", "c"}, Series: []ChartSeries{{Name: "s", Values: []float64{1, 2, 3}}}, Toggle: true, Source: "/s"}
		}),
		probe("Heatmap", Heatmap, func() HeatmapProps {
			return HeatmapProps{ID: "a", Label: "l", Columns: []string{"c"}, Rows: []string{"r"}, Values: [][]float64{{1}}, Source: "/s"}
		}),
		probe("Tour", Tour, func() TourProps {
			return TourProps{ID: "a", Label: "l", Steps: []TourStep{{Title: "t", Text: "x"}}}
		}),
		probe("FloatingPanel", FloatingPanel, func() FloatingPanelProps { return FloatingPanelProps{ID: "a", Title: "t"} }),
		probe("DownloadButton", DownloadButton, func() DownloadButtonProps { return DownloadButtonProps{Href: "/a", Filename: "a"} }),
		probe("Icon", Icon, func() IconProps { return IconProps{Label: "l"} }),
		probe("StatusDot", StatusDot, func() StatusDotProps { return StatusDotProps{Label: "l", Source: "/s"} }),
		probe("Blockquote", Blockquote, func() BlockquoteProps { return BlockquoteProps{Cite: "c", Href: "/a"} }),
		probe("Highlight", Highlight, func() HighlightProps { return HighlightProps{Text: "t"} }),
		probe("Flex", Flex, func() FlexProps { return FlexProps{} }),
		probe("Mark", Mark, slot),
		probe("Em", Em, slot),
		probe("Checkmark", Checkmark, mark),
		probe("Radiomark", Radiomark, mark),
		probe("Container", Container, func() ContainerProps { return ContainerProps{} }),
		probe("Grid", Grid, func() GridProps { return GridProps{} }),
		probe("Separator", Separator, slot),
		probe("Card", Card, func() CardProps { return CardProps{} }),
		probe("CardHeader", CardHeader, slot),
		probe("CardBody", CardBody, slot),
		probe("CardFooter", CardFooter, slot),
		probe("Center", Center, func() CenterProps { return CenterProps{} }),
		probe("Wrap", Wrap, func() WrapProps { return WrapProps{} }),
		probe("AspectRatio", AspectRatio, func() AspectRatioProps { return AspectRatioProps{} }),
		probe("Image", Image, func() ImageProps {
			return ImageProps{Src: "/a.png", Alt: "a", Width: 1, Height: 1, Fallback: "/b.png"}
		}),
		probe("VisuallyHidden", VisuallyHidden, slot),
		probe("Accordion", Accordion, func() AccordionProps {
			return AccordionProps{ID: "a", Items: []AccordionItem{{Title: "t", Source: "/s"}}}
		}),
		probe("NumberField", NumberField, func() NumberFieldProps {
			return NumberFieldProps{ID: "a", Name: "a", Label: "a", Help: "h", Error: "e", Required: true, Disabled: true, Max: 5, ValidateURL: "/v"}
		}),
		probe("SliderField", SliderField, func() SliderFieldProps {
			return SliderFieldProps{ID: "a", Name: "a", Label: "a", Help: "h", Error: "e", Disabled: true, ValidateURL: "/v"}
		}),
		probe("TagsField", TagsField, func() TagsFieldProps {
			return TagsFieldProps{ID: "a", Name: "a", Label: "a", Values: []string{"v"}, Help: "h", Error: "e", ValidateURL: "/v"}
		}),
		probe("CopyButton", CopyButton, func() CopyButtonProps { return CopyButtonProps{Text: "t", Label: "l"} }),
		probe("Skeleton", Skeleton, func() SkeletonProps { return SkeletonProps{Source: "/s", Label: "l"} }),
		probe("Steps", Steps, func() StepsProps { return StepsProps{Items: []string{"a"}, Label: "l"} }),
		probe("Stat", Stat, func() StatProps { return StatProps{Label: "l", Value: "v", Source: "/s"} }),
		probe("EmptyState", EmptyState, func() EmptyStateProps { return EmptyStateProps{Title: "t"} }),
		probe("Breadcrumb", Breadcrumb, func() NavProps { return NavProps{Label: "l", Items: items} }),
		probe("TabNav", TabNav, func() NavProps { return NavProps{Items: items} }),
		probe("Pagination", Pagination, func() PaginationProps {
			return PaginationProps{Page: 2, Pages: 3, URL: pageURL, Target: "t"}
		}),
		probe("Dialog", Dialog, func() DialogProps { return DialogProps{ID: "a", Title: "t", Source: "/s"} }),
		probe("DialogTrigger", func(p ButtonProps) templ.Component { return DialogTrigger("a", p) }, func() ButtonProps { return ButtonProps{} }),
		probe("DialogClose", func(p ButtonProps) templ.Component { return DialogClose("a", p) }, func() ButtonProps { return ButtonProps{} }),
		probe("PopoverTrigger", func(p ButtonProps) templ.Component { return PopoverTrigger("a", p) }, func() ButtonProps { return ButtonProps{} }),
		probe("IconButton", func(p ButtonProps) templ.Component { return IconButton("l", p) }, func() ButtonProps { return ButtonProps{} }),
		probe("Tooltip", func(p ButtonProps) templ.Component { return Tooltip(TooltipProps{ID: "a", Text: "t"}, p) }, func() ButtonProps { return ButtonProps{} }),
		probe("Popover", Popover, func() PopoverProps { return PopoverProps{ID: "a", Source: "/s"} }),
		probe("Carousel", Carousel, func() CarouselProps {
			return CarouselProps{ID: "a", Label: "l", Slides: []Slide{{Label: "s", Source: "/s"}}}
		}),
		probe("ColorSwatch", ColorSwatch, func() ColorSwatchProps { return ColorSwatchProps{Color: "#fff", Label: "l"} }),
		probe("ScrollArea", ScrollArea, func() ScrollAreaProps { return ScrollAreaProps{Label: "l", NextURL: "/n"} }),
		probe("Splitter", Splitter, func() SplitterProps {
			return SplitterProps{ID: "a", Label: "l", Name: "a", SaveURL: "/s", Start: templ.Raw(""), End: templ.Raw("")}
		}),
		probe("BarList", BarList, func() BarListProps {
			return BarListProps{ID: "a", Label: "l", Source: "/s", Items: []BarListItem{{Label: "i", Value: 1}}}
		}),
		probe("BarSegment", BarSegment, func() BarSegmentProps {
			return BarSegmentProps{ID: "a", Label: "l", Points: points, Source: "/s"}
		}),
		probe("LineChart", LineChart, lines),
		probe("AreaChart", AreaChart, lines),
		probe("CloseButton", CloseButton, func() CloseButtonProps { return CloseButtonProps{Label: "l"} }),
		probe("ButtonGroup", ButtonGroup, func() ButtonGroupProps { return ButtonGroupProps{Label: "l"} }),
		probe("SkipNav", SkipNav, func() SkipNavProps { return SkipNavProps{} }),
		probe("Stack", Stack, func() StackProps { return StackProps{} }),
		probe("SimpleGrid", SimpleGrid, func() SimpleGridProps { return SimpleGridProps{} }),
		probe("Float", Float, func() FloatProps { return FloatProps{} }),
		probe("Sticky", Sticky, func() StickyProps { return StickyProps{} }),
		probe("Bleed", Bleed, func() BleedProps { return BleedProps{} }),
		probe("Prose", Prose, slot),
		probe("Theme", Theme, func() ThemeProps { return ThemeProps{} }),
		probe("SortHeader", SortHeader, func() SortHeaderProps { return SortHeaderProps{ID: "a", Label: "l", URL: "/u", Target: "t"} }),
		probe("Heading", Heading, func() HeadingProps { return HeadingProps{} }),
		probe("Text", Text, func() TextProps { return TextProps{} }),
		probe("Time", Time, func() TimeProps { return TimeProps{At: on(1, 1)} }),
		probe("QRCode", QRCode, func() QRCodeProps { return QRCodeProps{Value: "v", Label: "l"} }),
		probe("Marquee", Marquee, func() MarqueeProps { return MarqueeProps{Label: "l"} }),
		probe("Timer", Timer, func() TimerProps {
			return TimerProps{ID: "a", Label: "l", Duration: time.Second, Source: "/s"}
		}),
		probe("Tabs", Tabs, func() TabsProps {
			return TabsProps{ID: "a", Label: "l", Items: []Tab{{Label: "t", Source: "/s"}}}
		}),
		probe("Menu", Menu, func() MenuProps { return MenuProps{ID: "a", Label: "l", Items: []MenuItem{{Label: "i"}}} }),
		probe("Combobox", Combobox, func() ComboboxProps {
			return ComboboxProps{ID: "a", Name: "a", Label: "a", Options: options, Help: "h", Error: "e", Required: true, Source: "/s", ValidateURL: "/v"}
		}),
		probe("FileField", FileField, func() FileFieldProps {
			return FileFieldProps{ID: "a", Name: "a", Label: "a", Help: "h", Error: "e", Required: true, Multiple: true, MaxSize: 1}
		}),
	}
}

var (
	openTag   = regexp.MustCompile(`<[a-zA-Z][^>]*>`)
	attribute = regexp.MustCompile(`\s([^\s=/>"']+)(?:="[^"]*")?`)
)

// attributeNames lists the names used in html, and reports an element that has
// one of them twice.
func attributeNames(html string) (names []string, duplicate string) {
	for _, tag := range openTag.FindAllString(html, -1) {
		seen := map[string]bool{}
		for _, m := range attribute.FindAllStringSubmatch(tag, -1) {
			name := strings.ToLower(m[1])
			if seen[name] {
				duplicate = name + " in " + tag
			}
			seen[name] = true
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names, duplicate
}

func try(t *testing.T, component templ.Component) (string, error) {
	t.Helper()
	var out strings.Builder
	err := component.Render(t.Context(), &out)
	return out.String(), err
}

// Whatever a caller puts in Attrs is either refused or used: it never replaces
// an attribute of the component in silence, nor repeats one, which the browser
// would then ignore.
func TestAttrsAreRefusedOrUsed(t *testing.T) {
	for _, c := range probes() {
		html, err := try(t, c.build(c.props()))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !reflect.ValueOf(c.props()).Elem().FieldByName("Attrs").IsValid() {
			continue
		}
		with := func(name string) (string, error) {
			props := c.props()
			reflect.ValueOf(props).Elem().FieldByName("Attrs").Set(reflect.ValueOf(templ.Attributes{name: "probe-value"}))
			return try(t, c.build(props))
		}
		if _, err := with("CLASS"); err == nil {
			t.Errorf("%s: accepted CLASS", c.name)
		}
		names, _ := attributeNames(html)
		for _, name := range append(names, "data-probe") {
			if name == "class" {
				continue
			}
			for _, spelled := range []string{name, strings.ToUpper(name)} {
				got, err := with(spelled)
				if err != nil {
					continue
				}
				if !strings.Contains(got, "probe-value") {
					t.Errorf("%s: dropped %s", c.name, spelled)
				}
				if _, duplicate := attributeNames(got); duplicate != "" {
					t.Errorf("%s: with %s, repeats %s", c.name, spelled, duplicate)
				}
			}
		}
	}
}

// Every enumerated prop refuses a value it does not know.
func TestUnknownEnumsAreRefused(t *testing.T) {
	for _, c := range probes() {
		kind := reflect.TypeOf(c.props()).Elem()
		for i := range kind.NumField() {
			field := kind.Field(i)
			if field.Type.Kind() != reflect.Int || field.Type.PkgPath() == "" || field.Type == reflect.TypeFor[time.Duration]() {
				continue
			}
			props := c.props()
			reflect.ValueOf(props).Elem().Field(i).SetInt(99)
			if _, err := try(t, c.build(props)); err == nil {
				t.Errorf("%s: accepted an unknown %s", c.name, field.Name)
			}
		}
	}
}

var (
	identifier = regexp.MustCompile(`\sid="([^"]*)"`)
	reference  = regexp.MustCompile(`\s(?:aria-describedby|aria-labelledby|aria-controls|for)="([^"]*)"`)
	control    = regexp.MustCompile(`<(?:input|select|textarea)\b[^>]*>`)
	picture    = regexp.MustCompile(`<img\b[^>]*>`)
)

// Ids are unique, what refers to one finds it, and controls and pictures have
// the means to be named.
func TestMarkupIsConnected(t *testing.T) {
	for _, c := range probes() {
		html, err := try(t, c.build(c.props()))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		ids := map[string]bool{}
		for _, m := range identifier.FindAllStringSubmatch(html, -1) {
			if ids[m[1]] {
				t.Errorf("%s: id %q is repeated", c.name, m[1])
			}
			ids[m[1]] = true
		}
		// A trigger points at an element that the application renders, and the
		// control of a Field is given by the application.
		if !strings.HasSuffix(c.name, "Trigger") && c.name != "DialogClose" && c.name != "Field" {
			for _, m := range reference.FindAllStringSubmatch(html, -1) {
				for _, id := range strings.Fields(m[1]) {
					if !ids[id] {
						t.Errorf("%s: refers to %q, which it does not render", c.name, id)
					}
				}
			}
		}
		for _, at := range control.FindAllStringIndex(html, -1) {
			tag := html[at[0]:at[1]]
			if strings.Contains(tag, `type="hidden"`) || strings.Contains(tag, "aria-label") {
				continue
			}
			if id := identifier.FindStringSubmatch(tag); id != nil && strings.Contains(html, `for="`+id[1]+`"`) {
				continue
			}
			// A label around the control names it too.
			before := html[:at[0]]
			if strings.LastIndex(before, "<label") > strings.LastIndex(before, "</label>") {
				continue
			}
			t.Errorf("%s: a control has no name: %s", c.name, tag)
		}
		for _, tag := range picture.FindAllString(html, -1) {
			if !strings.Contains(tag, " alt=") {
				t.Errorf("%s: a picture has no alt: %s", c.name, tag)
			}
		}
	}
}
