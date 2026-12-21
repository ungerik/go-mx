//go:generate go -C ../tools tool go-enum ../shadcn/$GOFILE

package shadcn

import (
	"fmt"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn/cva"
)

// ButtonVariant selects a button's visual style. Class strings are
// reconstructed from shadcn/ui's bases/base/ui/button.tsx + style-vega.css.
type ButtonVariant string //#enum

const (
	// ButtonDefault is the default button style, using the primary color.
	ButtonDefault ButtonVariant = "default"
	// ButtonDestructive styles the button to signal a destructive action.
	ButtonDestructive ButtonVariant = "destructive"
	// ButtonOutline styles the button with a transparent background and visible border.
	ButtonOutline ButtonVariant = "outline"
	// ButtonSecondary styles the button with the secondary color.
	ButtonSecondary ButtonVariant = "secondary"
	// ButtonGhost styles the button with no background until hovered.
	ButtonGhost ButtonVariant = "ghost"
	// ButtonLink styles the button to look like a text hyperlink.
	ButtonLink ButtonVariant = "link"
)

// Valid indicates if b is any of the valid values for ButtonVariant
func (b ButtonVariant) Valid() bool {
	switch b {
	case
		ButtonDefault,
		ButtonDestructive,
		ButtonOutline,
		ButtonSecondary,
		ButtonGhost,
		ButtonLink:
		return true
	}
	return false
}

// Validate returns an error if b is none of the valid values for ButtonVariant
func (b ButtonVariant) Validate() error {
	if !b.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.ButtonVariant", b)
	}
	return nil
}

// ValidOr returns b if it is any of the valid values for ButtonVariant, else defaultVal
func (b ButtonVariant) ValidOr(defaultVal ButtonVariant) ButtonVariant {
	if b.Valid() {
		return b
	}
	return defaultVal
}

// Enums returns all valid values for ButtonVariant
func (ButtonVariant) Enums() []ButtonVariant {
	return []ButtonVariant{
		ButtonDefault,
		ButtonDestructive,
		ButtonOutline,
		ButtonSecondary,
		ButtonGhost,
		ButtonLink,
	}
}

// EnumStrings returns all valid values for ButtonVariant as strings
func (ButtonVariant) EnumStrings() []string {
	return []string{
		"default",
		"destructive",
		"outline",
		"secondary",
		"ghost",
		"link",
	}
}

// String implements the fmt.Stringer interface for ButtonVariant
func (b ButtonVariant) String() string {
	return string(b)
}

// ButtonSize selects a button's size.
type ButtonSize string //#enum

const (
	// SizeDefault is the default button size.
	SizeDefault ButtonSize = "default"
	// SizeXS is the extra-small button size.
	SizeXS ButtonSize = "xs"
	// SizeSM is the small button size.
	SizeSM ButtonSize = "sm"
	// SizeLG is the large button size.
	SizeLG ButtonSize = "lg"
	// SizeIcon is the square size for an icon-only button.
	SizeIcon ButtonSize = "icon"
	// SizeIconXS is the extra-small square size for an icon-only button.
	SizeIconXS ButtonSize = "icon-xs"
	// SizeIconSM is the small square size for an icon-only button.
	SizeIconSM ButtonSize = "icon-sm"
	// SizeIconLG is the large square size for an icon-only button.
	SizeIconLG ButtonSize = "icon-lg"
)

// Valid indicates if b is any of the valid values for ButtonSize
func (b ButtonSize) Valid() bool {
	switch b {
	case
		SizeDefault,
		SizeXS,
		SizeSM,
		SizeLG,
		SizeIcon,
		SizeIconXS,
		SizeIconSM,
		SizeIconLG:
		return true
	}
	return false
}

// Validate returns an error if b is none of the valid values for ButtonSize
func (b ButtonSize) Validate() error {
	if !b.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.ButtonSize", b)
	}
	return nil
}

// ValidOr returns b if it is any of the valid values for ButtonSize, else defaultVal
func (b ButtonSize) ValidOr(defaultVal ButtonSize) ButtonSize {
	if b.Valid() {
		return b
	}
	return defaultVal
}

// Enums returns all valid values for ButtonSize
func (ButtonSize) Enums() []ButtonSize {
	return []ButtonSize{
		SizeDefault,
		SizeXS,
		SizeSM,
		SizeLG,
		SizeIcon,
		SizeIconXS,
		SizeIconSM,
		SizeIconLG,
	}
}

// EnumStrings returns all valid values for ButtonSize as strings
func (ButtonSize) EnumStrings() []string {
	return []string{
		"default",
		"xs",
		"sm",
		"lg",
		"icon",
		"icon-xs",
		"icon-sm",
		"icon-lg",
	}
}

// String implements the fmt.Stringer interface for ButtonSize
func (b ButtonSize) String() string {
	return string(b)
}

// buttonVariants resolves a button's base + variant + size classes, declared
// the same way shadcn/ui's button.tsx declares them with cva.
var buttonVariants = cva.New(cva.Config{
	Base: "focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 rounded-md border border-transparent bg-clip-padding text-sm font-medium focus-visible:ring-3 aria-invalid:ring-3 active:not-aria-[haspopup]:translate-y-px [&_svg:not([class*='size-'])]:size-4 group/button inline-flex shrink-0 items-center justify-center whitespace-nowrap transition-all outline-none select-none disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0",
	Variants: map[string]map[string]string{
		"variant": {
			"default":     "bg-primary text-primary-foreground hover:bg-primary/80",
			"destructive": "bg-destructive/10 hover:bg-destructive/20 focus-visible:ring-destructive/20 dark:focus-visible:ring-destructive/40 dark:bg-destructive/20 text-destructive focus-visible:border-destructive/40 dark:hover:bg-destructive/30",
			"outline":     "border-border bg-background hover:bg-muted hover:text-foreground dark:bg-input/30 dark:border-input dark:hover:bg-input/50 aria-expanded:bg-muted aria-expanded:text-foreground shadow-xs",
			"secondary":   "bg-secondary text-secondary-foreground hover:bg-[color-mix(in_oklch,var(--secondary),var(--foreground)_5%)] aria-expanded:bg-secondary aria-expanded:text-secondary-foreground",
			"ghost":       "hover:bg-muted hover:text-foreground dark:hover:bg-muted/50 aria-expanded:bg-muted aria-expanded:text-foreground",
			"link":        "text-primary underline-offset-4 hover:underline",
		},
		"size": {
			"default": "h-9 gap-1.5 px-2.5 in-data-[slot=button-group]:rounded-md has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
			"xs":      "h-6 gap-1 rounded-[min(var(--radius-md),8px)] px-2 text-xs in-data-[slot=button-group]:rounded-md has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3",
			"sm":      "h-8 gap-1 rounded-[min(var(--radius-md),10px)] px-2.5 in-data-[slot=button-group]:rounded-md has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5",
			"lg":      "h-10 gap-1.5 px-2.5 has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
			"icon":    "size-9",
			"icon-xs": "size-6 rounded-[min(var(--radius-md),8px)] in-data-[slot=button-group]:rounded-md [&_svg:not([class*='size-'])]:size-3",
			"icon-sm": "size-8 rounded-[min(var(--radius-md),10px)] in-data-[slot=button-group]:rounded-md",
			"icon-lg": "size-10",
		},
	},
	DefaultVariants: map[string]string{"variant": "default", "size": "default"},
})

// ButtonClasses returns the merged base + variant + size button class string.
// It is the equivalent of shadcn/ui's exported buttonVariants: use it to give
// the button look to a non-button element or to an [AlertDialogTrigger], e.g.
// html.Class(shadcn.ButtonClasses(shadcn.ButtonOutline, shadcn.SizeSM)).
//
// An empty or unknown variant or size resolves to the default.
func ButtonClasses(variant ButtonVariant, size ButtonSize) string {
	return Cn(buttonVariants(map[string]string{
		"variant": string(variant.ValidOr(ButtonDefault)),
		"size":    string(size.ValidOr(SizeDefault)),
	}))
}

// Button renders a shadcn/ui button. variant and size may be "" to select the
// defaults; an unknown value also resolves to the default. attribsChildren
// are go-mx attributes and children; a caller-supplied class attribute is
// merged with the variant classes.
//
// The button defaults to type="button" (a server-rendered <button> without an
// explicit type would otherwise submit an enclosing form); pass html.Type to
// override.
func Button(variant ButtonVariant, size ButtonSize, attribsChildren ...any) *mx.Element {
	variant = variant.ValidOr(ButtonDefault)
	size = size.ValidOr(SizeDefault)
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	e.Attribs = append(e.Attribs,
		html.DataAttr("variant", string(variant)),
		html.DataAttr("size", string(size)),
	)
	return StyleSlot(e, "button", ButtonClasses(variant, size))
}
