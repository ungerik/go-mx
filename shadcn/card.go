//go:generate go -C ../tools tool go-enum ../shadcn/$GOFILE

package shadcn

import (
	"context"
	"fmt"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// CardSize selects a [Card]'s spacing scale. It implements [mx.Attrib],
// rendering as data-size="…" — pass it directly in [Card]'s arguments.
type CardSize string //#enum

const (
	// CardSizeDefault uses 24px (--spacing(6)) padding and gap.
	CardSizeDefault CardSize = "default"
	// CardSizeSM uses compact 16px (--spacing(4)) padding and gap.
	CardSizeSM CardSize = "sm"
)

// Valid indicates if s is any of the valid values for CardSize
func (s CardSize) Valid() bool {
	switch s {
	case
		CardSizeDefault,
		CardSizeSM:
		return true
	}
	return false
}

// Validate returns an error if s is none of the valid values for CardSize
func (s CardSize) Validate() error {
	if !s.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.CardSize", s)
	}
	return nil
}

// ValidOr returns s if it is any of the valid values for CardSize, else defaultVal
func (s CardSize) ValidOr(defaultVal CardSize) CardSize {
	if s.Valid() {
		return s
	}
	return defaultVal
}

// Enums returns all valid values for CardSize
func (CardSize) Enums() []CardSize {
	return []CardSize{
		CardSizeDefault,
		CardSizeSM,
	}
}

// EnumStrings returns all valid values for CardSize as strings
func (CardSize) EnumStrings() []string {
	return []string{
		"default",
		"sm",
	}
}

// String implements the fmt.Stringer interface for CardSize
func (s CardSize) String() string {
	return string(s)
}

// AttribName implements [mx.Attrib].
func (CardSize) AttribName() string { return "data-size" }

// AttribValue implements [mx.Attrib].
func (s CardSize) AttribValue(context.Context) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	return string(s), nil
}

// Card renders a shadcn/ui card container. Compose it with the card part
// functions: [CardHeader], [CardTitle], [CardDescription], [CardAction],
// [CardContent] and [CardFooter]. Pass [CardSizeSM] for the compact card
// spacing; data-size defaults to "default". Class strings are reconstructed
// from shadcn/ui's bases/base/ui/card.tsx + style-vega.css.
func Card(attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("data-size") < 0 {
		e.Attribs = append(e.Attribs, CardSizeDefault)
	}
	return StyleSlot(e, "card",
		"ring-foreground/10 bg-card text-card-foreground gap-(--card-spacing) overflow-hidden rounded-xl py-(--card-spacing) text-sm shadow-xs ring-1 [--card-spacing:--spacing(6)] has-[>img:first-child]:pt-0 data-[size=sm]:[--card-spacing:--spacing(4)] *:[img:first-child]:rounded-t-xl *:[img:last-child]:rounded-b-xl group/card flex flex-col")
}

// CardHeader renders a card's header row. When it contains a [CardAction] the
// header switches to a two-column grid.
func CardHeader(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "card-header",
		"gap-1 rounded-t-xl px-(--card-spacing) [.border-b]:pb-(--card-spacing) group/card-header @container/card-header grid auto-rows-min items-start has-data-[slot=card-action]:grid-cols-[1fr_auto] has-data-[slot=card-description]:grid-rows-[auto_auto]")
}

// CardTitle renders a card's title. shadcn/ui uses a div here, not a heading
// element, which this port keeps for parity.
func CardTitle(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "card-title",
		"text-base leading-normal font-medium group-data-[size=sm]/card:text-sm")
}

// CardDescription renders a card's description text.
func CardDescription(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "card-description", "text-muted-foreground text-sm")
}

// CardAction renders an action slot in the card header, placed in the header
// grid's second column.
func CardAction(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "card-action",
		"col-start-2 row-span-2 row-start-1 self-start justify-self-end")
}

// CardContent renders a card's main content area.
func CardContent(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "card-content",
		"px-(--card-spacing) has-[>[data-slot=questionnaire-choices]]:flex has-[>[data-slot=questionnaire-choices]]:flex-col has-[>[data-slot=questionnaire-choices]]:gap-3")
}

// CardFooter renders a card's footer row.
func CardFooter(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "card-footer",
		"rounded-b-xl px-(--card-spacing) [.border-t]:pt-(--card-spacing) flex items-center")
}
