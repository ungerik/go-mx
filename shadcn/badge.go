//go:generate go -C ../tools tool go-enum ../shadcn/$GOFILE

package shadcn

import (
	"fmt"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn/cva"
)

// BadgeVariant selects a badge's visual style. Class strings are
// reconstructed from shadcn/ui's bases/base/ui/badge.tsx + style-vega.css.
type BadgeVariant string //#enum

const (
	// BadgeDefault is the default badge style, using the primary color.
	BadgeDefault BadgeVariant = "default"
	// BadgeSecondary styles the badge with the secondary color.
	BadgeSecondary BadgeVariant = "secondary"
	// BadgeDestructive styles the badge to signal an error or destructive condition.
	BadgeDestructive BadgeVariant = "destructive"
	// BadgeOutline styles the badge with a transparent background and visible border.
	BadgeOutline BadgeVariant = "outline"
	// BadgeGhost styles the badge with no background until hovered.
	BadgeGhost BadgeVariant = "ghost"
	// BadgeLink styles the badge to look like a text hyperlink.
	BadgeLink BadgeVariant = "link"
)

// Valid indicates if b is any of the valid values for BadgeVariant
func (b BadgeVariant) Valid() bool {
	switch b {
	case
		BadgeDefault,
		BadgeSecondary,
		BadgeDestructive,
		BadgeOutline,
		BadgeGhost,
		BadgeLink:
		return true
	}
	return false
}

// Validate returns an error if b is none of the valid values for BadgeVariant
func (b BadgeVariant) Validate() error {
	if !b.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.BadgeVariant", b)
	}
	return nil
}

// ValidOr returns b if it is any of the valid values for BadgeVariant, else defaultVal
func (b BadgeVariant) ValidOr(defaultVal BadgeVariant) BadgeVariant {
	if b.Valid() {
		return b
	}
	return defaultVal
}

// Enums returns all valid values for BadgeVariant
func (BadgeVariant) Enums() []BadgeVariant {
	return []BadgeVariant{
		BadgeDefault,
		BadgeSecondary,
		BadgeDestructive,
		BadgeOutline,
		BadgeGhost,
		BadgeLink,
	}
}

// EnumStrings returns all valid values for BadgeVariant as strings
func (BadgeVariant) EnumStrings() []string {
	return []string{
		"default",
		"secondary",
		"destructive",
		"outline",
		"ghost",
		"link",
	}
}

// String implements the fmt.Stringer interface for BadgeVariant
func (b BadgeVariant) String() string {
	return string(b)
}

// badgeVariants resolves a badge's base + variant classes, declared the same
// way shadcn/ui's badge.tsx declares them with cva.
var badgeVariants = cva.New(cva.Config{
	Base: "h-5 gap-1 rounded-4xl border border-transparent px-2 py-0.5 text-xs font-medium transition-all has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&>svg]:size-3! group/badge inline-flex w-fit shrink-0 items-center justify-center overflow-hidden whitespace-nowrap focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 [&>svg]:pointer-events-none",
	Variants: map[string]map[string]string{
		"variant": {
			"default":     "bg-primary text-primary-foreground [a]:hover:bg-primary/80",
			"secondary":   "bg-secondary text-secondary-foreground [a]:hover:bg-secondary/80",
			"destructive": "bg-destructive/10 [a]:hover:bg-destructive/20 focus-visible:ring-destructive/20 dark:focus-visible:ring-destructive/40 text-destructive dark:bg-destructive/20",
			"outline":     "border-border text-foreground [a]:hover:bg-muted [a]:hover:text-muted-foreground",
			"ghost":       "hover:bg-muted hover:text-muted-foreground dark:hover:bg-muted/50",
			"link":        "text-primary underline-offset-4 hover:underline",
		},
	},
	DefaultVariants: map[string]string{"variant": "default"},
})

// BadgeClasses returns the merged base + variant badge class string. It is the
// equivalent of shadcn/ui's exported badgeVariants and mirrors [ButtonClasses]:
// use it to give the badge look to another element. An empty or unknown
// variant resolves to the default.
func BadgeClasses(variant BadgeVariant) string {
	return Cn(badgeVariants(map[string]string{"variant": string(variant.ValidOr(BadgeDefault))}))
}

// Badge renders a shadcn/ui badge as a <span>. variant may be "" for the
// default. To render a badge as a link, nest it in an <a> — the [a&]: variant
// classes target exactly that case.
func Badge(variant BadgeVariant, attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Span(attribsChildren...), "badge", BadgeClasses(variant))
}
