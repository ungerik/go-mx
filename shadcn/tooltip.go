package shadcn

import (
	_ "embed"
	"slices"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

//go:embed js/hover.js
var hoverScript string

// tooltipContentClasses is shadcn/ui's TooltipContent class set
// (bases/base/ui/tooltip.tsx + style-vega.css) with the positioning-library
// animation / slide / z-index / transform-origin classes removed.
// The native [popover] handles the open / close lifecycle and renders in the
// top layer; CSS anchor positioning handles placement. Display is gated on
// :popover-open ([&:popover-open]:inline-flex) so closed tooltips stay hidden
// under the browser's UA [popover]:not(:popover-open) { display: none } rule.
const tooltipContentClasses = "bg-foreground text-background [&:popover-open]:inline-flex items-center gap-1.5 w-fit max-w-xs rounded-md px-3 py-1.5 text-xs has-data-[slot=kbd]:pr-1.5 **:data-[slot=kbd]:relative **:data-[slot=kbd]:isolate **:data-[slot=kbd]:z-50 **:data-[slot=kbd]:rounded-sm"

// Tooltip wraps a trigger and its tooltip popover. It is purely structural;
// the trigger and content are linked by the tooltip id passed to
// [TooltipTrigger] and [TooltipContent].
//
// shadcn/ui's Tooltip is Radix-driven (Provider + Root + Trigger + Portal +
// Content + Arrow). This port replaces Radix with a native [popover] content
// element plus one shared inline script that opens the popover on
// mouseover/focusin and closes it on mouseout/focusout. Provider, Portal and
// Arrow are not ported.
func Tooltip(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "tooltip", "inline-block")
}

// TooltipTrigger renders the wrapping element that fires the tooltip on
// hover or focus. It is a <span> rather than a <button> so the caller can
// put any element (a button, a piece of text, an icon) inside without
// nesting a button-in-a-button. tooltipID is validated.
//
// Defaults (overridable): aria-describedby={tooltipID}, the four event
// handlers (onmouseover/onmouseout/onfocusin/onfocusout) wired to the shared
// tooltipShow/tooltipHide script, and the anchor-name style that TooltipContent
// anchors to. focusin/focusout (not focus/blur) are used because they bubble —
// so any descendant getting focus opens the tooltip.
func TooltipTrigger(tooltipID string, attribsChildren ...any) *mx.Element {
	if err := validateID(tooltipID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Span(attribsChildren...)
	if e.AttribIndex("aria-describedby") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-describedby", tooltipID))
	}
	addHoverHandlers(e, "tooltipShow(this,'"+tooltipID+"',event)", "tooltipHide(this,'"+tooltipID+"',event)", true)
	// Name the trigger as the CSS anchor for TooltipContent's position-anchor;
	// without it the content has no anchor and falls back to the viewport corner.
	mergeStyle(e, popoverAnchorStyle(tooltipID))
	return StyleSlot(e, "tooltip-trigger", "")
}

// TooltipContent renders the tooltip body as a <div popover="auto"
// id={tooltipID}> with the shared anchor-position style and the shared
// hoverScript appended once. side may be "" for the default (top —
// matching shadcn's default tooltip placement).
func TooltipContent(tooltipID string, side PopoverSide, attribsChildren ...any) *mx.Element {
	if err := validateID(tooltipID); err != nil {
		return mx.NewErrElement(err)
	}
	if side == "" {
		side = PopoverTop
	}
	e := html.Div(append(slices.Clip(attribsChildren), html.ScriptJSOnce(hoverScript))...)
	if e.AttribIndex("id") < 0 {
		e.Attribs = append(e.Attribs, html.ID(tooltipID))
	}
	if e.AttribIndex("popover") < 0 {
		e.Attribs = append(e.Attribs, html.PopoverAuto)
	}
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("tooltip"))
	}
	addHoverHandlers(e, "tooltipShow(this,'"+tooltipID+"',event)", "tooltipHide(this,'"+tooltipID+"',event)", false)
	mergeStyle(e, popoverContentStyle(tooltipID, side))
	return StyleSlot(e, "tooltip-content", tooltipContentClasses)
}

func addHoverHandlers(e *mx.Element, show, hide string, focus bool) {
	add := func(name, handler string) {
		if e.AttribIndex(name) < 0 {
			e.Attribs = append(e.Attribs, html.Attrib(name, handler))
		}
	}
	add("onmouseover", show)
	add("onmouseout", hide)
	if focus {
		add("onfocusin", show)
		add("onfocusout", hide)
	}
}
