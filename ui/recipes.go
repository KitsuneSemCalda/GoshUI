package ui

// The recipes of the design system: one size scale, one set of color palettes
// and one set of appearances, shared by the components. Class names are written
// in full so that Tailwind can detect them.

// Size is the size of a component. The zero value is SizeMd. Small, medium and
// large controls are as tall as the --gosh-control-* tokens.
type Size int

// Sizes.
const (
	SizeMd Size = iota
	SizeSm
	SizeLg
)

// Palette is the semantic color of a component. The zero value is PaletteAuto.
// Brands change what each one looks like by overriding the --gosh-color-*
// properties.
type Palette int

// Palettes.
const (
	// PaletteAuto keeps the color the component has by itself, such as that of
	// its Status or Variant.
	PaletteAuto Palette = iota
	PalettePrimary
	// PaletteNeutral uses the colors of the text and the surface.
	PaletteNeutral
	PaletteDanger
	PaletteSuccess
	PaletteWarning
	PaletteInfo
)

var palettes = map[Palette]bool{
	PaletteAuto: true, PalettePrimary: true, PaletteNeutral: true, PaletteDanger: true,
	PaletteSuccess: true, PaletteWarning: true, PaletteInfo: true,
}

var statusPalettes = map[Status]Palette{
	StatusInfo: PaletteInfo, StatusSuccess: PaletteSuccess,
	StatusWarning: PaletteWarning, StatusDanger: PaletteDanger,
}

// Appearance is how strongly a Badge, Alert, Tag or Avatar shows its color. The
// zero value is AppearanceOutline.
type Appearance int

// Appearances.
const (
	AppearanceOutline Appearance = iota
	// AppearanceSolid fills with the color.
	AppearanceSolid
	// AppearanceSubtle fills with a light tint of it.
	AppearanceSubtle
	// AppearancePlain only colors the text.
	AppearancePlain
)

var appearances = map[Appearance]map[Palette]string{
	AppearanceOutline: {
		PalettePrimary: "border-primary text-foreground",
		PaletteNeutral: "border-border text-foreground",
		PaletteDanger:  "border-danger text-danger",
		PaletteSuccess: "border-success text-success",
		PaletteWarning: "border-warning text-warning",
		PaletteInfo:    "border-info text-info",
	},
	AppearanceSolid: {
		PalettePrimary: "border-transparent bg-primary text-on-primary",
		PaletteNeutral: "border-transparent bg-foreground text-background",
		PaletteDanger:  "border-transparent bg-danger text-on-danger",
		PaletteSuccess: "border-transparent bg-success text-on-success",
		PaletteWarning: "border-transparent bg-warning text-on-warning",
		PaletteInfo:    "border-transparent bg-info text-on-info",
	},
	AppearanceSubtle: {
		PalettePrimary: "border-transparent bg-primary-subtle text-foreground",
		PaletteNeutral: "border-transparent bg-surface text-foreground",
		PaletteDanger:  "border-transparent bg-danger-subtle text-danger",
		PaletteSuccess: "border-transparent bg-success-subtle text-success",
		PaletteWarning: "border-transparent bg-warning-subtle text-warning",
		PaletteInfo:    "border-transparent bg-info-subtle text-info",
	},
	AppearancePlain: {
		PalettePrimary: "border-transparent text-foreground",
		PaletteNeutral: "border-transparent text-foreground",
		PaletteDanger:  "border-transparent text-danger",
		PaletteSuccess: "border-transparent text-success",
		PaletteWarning: "border-transparent text-warning",
		PaletteInfo:    "border-transparent text-info",
	},
}

// colorClasses resolves a palette and appearance. With PaletteAuto it uses
// fallback, and an outlined component with no color of its own keeps the one of
// its styles.
func colorClasses(appearance Appearance, palette, fallback Palette) string {
	if palette == PaletteAuto {
		palette = fallback
		if palette == PaletteAuto {
			if appearance == AppearanceOutline {
				return ""
			}
			palette = PaletteNeutral
		}
	}
	return appearances[appearance][palette]
}

// accentClasses set the color of what is drawn by the styles, such as the fill
// of a progress bar or a checked switch.
var accentClasses = map[Palette]string{
	PaletteAuto:    "",
	PalettePrimary: "gosh-accent-primary",
	PaletteNeutral: "gosh-accent-neutral",
	PaletteDanger:  "gosh-accent-danger",
	PaletteSuccess: "gosh-accent-success",
	PaletteWarning: "gosh-accent-warning",
	PaletteInfo:    "gosh-accent-info",
}

var linkPalettes = map[Palette]string{
	PalettePrimary: "text-foreground",
	PaletteNeutral: "text-foreground",
	PaletteDanger:  "text-danger",
	PaletteSuccess: "text-success",
	PaletteWarning: "text-warning",
	PaletteInfo:    "text-info",
}

// buttonRecipes are the colors of each button variant and palette.
var buttonRecipes = map[ButtonVariant]map[Palette]string{
	Solid: {
		PalettePrimary: "border-transparent bg-primary text-on-primary hover:bg-primary-hover",
		PaletteNeutral: "border-transparent bg-foreground text-background hover:underline",
		PaletteDanger:  "border-transparent bg-danger text-on-danger hover:underline",
		PaletteSuccess: "border-transparent bg-success text-on-success hover:underline",
		PaletteWarning: "border-transparent bg-warning text-on-warning hover:underline",
		PaletteInfo:    "border-transparent bg-info text-on-info hover:underline",
	},
	Outline: {
		PalettePrimary: "border-primary text-foreground hover:bg-primary-subtle",
		PaletteNeutral: "border-border text-foreground hover:bg-surface",
		PaletteDanger:  "border-danger text-danger hover:bg-danger-subtle",
		PaletteSuccess: "border-success text-success hover:bg-success-subtle",
		PaletteWarning: "border-warning text-warning hover:bg-warning-subtle",
		PaletteInfo:    "border-info text-info hover:bg-info-subtle",
	},
	Ghost: {
		PalettePrimary: "border-transparent text-foreground hover:bg-primary-subtle",
		PaletteNeutral: "border-transparent text-foreground hover:bg-surface",
		PaletteDanger:  "border-transparent text-danger hover:bg-danger-subtle",
		PaletteSuccess: "border-transparent text-success hover:bg-success-subtle",
		PaletteWarning: "border-transparent text-warning hover:bg-warning-subtle",
		PaletteInfo:    "border-transparent text-info hover:bg-info-subtle",
	},
	Danger: {
		PaletteDanger: "border-transparent bg-danger text-on-danger hover:underline",
	},
	Subtle: {
		PalettePrimary: "border-transparent bg-primary-subtle text-foreground hover:underline",
		PaletteNeutral: "border-transparent bg-surface text-foreground hover:underline",
		PaletteDanger:  "border-transparent bg-danger-subtle text-danger hover:underline",
		PaletteSuccess: "border-transparent bg-success-subtle text-success hover:underline",
		PaletteWarning: "border-transparent bg-warning-subtle text-warning hover:underline",
		PaletteInfo:    "border-transparent bg-info-subtle text-info hover:underline",
	},
	Plain: {
		PalettePrimary: "border-transparent text-foreground hover:underline",
		PaletteNeutral: "border-transparent text-foreground hover:underline",
		PaletteDanger:  "border-transparent text-danger hover:underline",
		PaletteSuccess: "border-transparent text-success hover:underline",
		PaletteWarning: "border-transparent text-warning hover:underline",
		PaletteInfo:    "border-transparent text-info hover:underline",
	},
}

// defaultPalettes are those of each variant with PaletteAuto.
var defaultPalettes = map[ButtonVariant]Palette{
	Solid: PalettePrimary, Outline: PaletteNeutral, Ghost: PaletteNeutral,
	Danger: PaletteDanger, Subtle: PaletteNeutral, Plain: PaletteNeutral,
}

func buttonColors(variant ButtonVariant, palette Palette) string {
	if palette == PaletteAuto {
		palette = defaultPalettes[variant]
	}
	return buttonRecipes[variant][palette]
}

// checkColors reports unknown variants and palettes, and a palette that the
// Danger variant cannot take.
func checkColors(variant ButtonVariant, palette Palette) error {
	if err := checkKnown("variant", variant, buttonRecipes); err != nil {
		return err
	}
	if err := checkKnown("palette", palette, palettes); err != nil {
		return err
	}
	if buttonColors(variant, palette) == "" {
		return errDangerPalette
	}
	return nil
}

var (
	controlSizes = map[Size]string{
		SizeMd: "",
		SizeSm: "min-h-control-sm px-2 py-1 text-sm",
		SizeLg: "min-h-control-lg px-4 text-lg",
	}
	labelSizes = map[Size]string{
		SizeMd: "",
		SizeSm: "px-1 text-xs",
		SizeLg: "px-3 py-1 text-base",
	}
	// A code is written larger than other text.
	pinSizes = map[Size]string{
		SizeMd: "",
		SizeSm: "min-h-control-sm px-2 py-1 text-base",
		SizeLg: "min-h-control-lg px-4 text-xl",
	}
	spinnerSizes = map[Size]string{SizeMd: "gosh-spinner", SizeSm: "gosh-spinner size-4", SizeLg: "gosh-spinner size-8"}
)
