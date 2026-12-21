//go:generate go -C ../tools tool go-enum ../shadcn/$GOFILE

package shadcn

import (
	"fmt"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn/cva"
)

// AlertVariant selects an alert's visual style. Class strings are
// reconstructed from shadcn/ui's bases/base/ui/alert.tsx + style-vega.css.
type AlertVariant string //#enum

const (
	// AlertDefault is the default alert style, rendered on the card background.
	AlertDefault AlertVariant = "default"
	// AlertDestructive styles the alert to signal an error or destructive condition.
	AlertDestructive AlertVariant = "destructive"
)

// Valid indicates if a is any of the valid values for AlertVariant
func (a AlertVariant) Valid() bool {
	switch a {
	case
		AlertDefault,
		AlertDestructive:
		return true
	}
	return false
}

// Validate returns an error if a is none of the valid values for AlertVariant
func (a AlertVariant) Validate() error {
	if !a.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.AlertVariant", a)
	}
	return nil
}

// ValidOr returns a if it is any of the valid values for AlertVariant, else defaultVal
func (a AlertVariant) ValidOr(defaultVal AlertVariant) AlertVariant {
	if a.Valid() {
		return a
	}
	return defaultVal
}

// Enums returns all valid values for AlertVariant
func (AlertVariant) Enums() []AlertVariant {
	return []AlertVariant{
		AlertDefault,
		AlertDestructive,
	}
}

// EnumStrings returns all valid values for AlertVariant as strings
func (AlertVariant) EnumStrings() []string {
	return []string{
		"default",
		"destructive",
	}
}

// String implements the fmt.Stringer interface for AlertVariant
func (a AlertVariant) String() string {
	return string(a)
}

// alertVariants resolves an alert's base + variant classes, declared the same
// way shadcn/ui's alert.tsx declares them with cva.
var alertVariants = cva.New(cva.Config{
	Base: "grid gap-0.5 rounded-lg border px-4 py-3 text-left text-sm has-data-[slot=alert-action]:relative has-data-[slot=alert-action]:pr-18 has-[>svg]:grid-cols-[auto_1fr] has-[>svg]:gap-x-2.5 *:[svg]:row-span-2 *:[svg]:translate-y-0.5 *:[svg]:text-current *:[svg:not([class*='size-'])]:size-4 group/alert relative w-full",
	Variants: map[string]map[string]string{
		"variant": {
			"default":     "bg-card text-card-foreground",
			"destructive": "text-destructive bg-card *:data-[slot=alert-description]:text-destructive/90 *:[svg]:text-current",
		},
	},
	DefaultVariants: map[string]string{"variant": "default"},
})

// Alert renders a shadcn/ui alert container. variant may be "" for the
// default. A role="alert" attribute is added unless the caller supplies a role.
func Alert(variant AlertVariant, attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("alert"))
	}
	return StyleSlot(e, "alert", alertVariants(map[string]string{"variant": string(variant.ValidOr(AlertDefault))}))
}

// AlertTitle renders the title row of an [Alert]. shadcn/ui uses a div here
// (not a heading element), which this port keeps for parity.
func AlertTitle(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "alert-title",
		"font-medium group-has-[>svg]/alert:col-start-2 [&_a]:underline [&_a]:underline-offset-3 [&_a]:hover:text-foreground")
}

// AlertDescription renders the description row of an [Alert].
func AlertDescription(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "alert-description",
		"text-muted-foreground text-sm text-balance md:text-pretty [&_p:not(:last-child)]:mb-4 [&_a]:underline [&_a]:underline-offset-3 [&_a]:hover:text-foreground")
}

// AlertAction renders an action slot pinned to the top-right corner of an
// [Alert]. When present, [Alert]'s has-data-[slot=alert-action]:pr-18 class
// reserves space so the title and description do not overlap it.
func AlertAction(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "alert-action",
		"absolute top-2.5 right-3")
}
