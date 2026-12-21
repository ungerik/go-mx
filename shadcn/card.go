package shadcn

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// Card renders a shadcn/ui card container. Compose it with the card part
// functions: [CardHeader], [CardTitle], [CardDescription], [CardAction],
// [CardContent] and [CardFooter]. Pass html.DataAttr("size", "sm") for the
// compact card spacing; data-size defaults to "default". Class strings are
// reconstructed from shadcn/ui's bases/base/ui/card.tsx + style-vega.css.
func Card(attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("data-size") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("size", "default"))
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
	return StyleSlot(html.Div(attribsChildren...), "card-content", "px-(--card-spacing)")
}

// CardFooter renders a card's footer row.
func CardFooter(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "card-footer",
		"rounded-b-xl px-(--card-spacing) [.border-t]:pt-(--card-spacing) flex items-center")
}
