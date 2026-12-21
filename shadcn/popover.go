//go:generate go -C ../tools tool go-enum ../shadcn/$GOFILE

package shadcn

import (
	"context"
	"fmt"
	"strings"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// PopoverSide selects on which side of its trigger a popover-positioned
// content element renders. The default for "" is PopoverBottom.
//
// Side placement is realized with CSS Anchor Positioning (anchor-name +
// position-anchor + position-area). Browsers with anchor positioning
// (Chromium 125+, Safari 26+) place the content next to its trigger; browsers
// without it (Firefox as of mid-2026) render the popover at its default
// centered position — still dismissible and functional, just not anchored.
// See shadcn/README.md for the rationale.
type PopoverSide string //#enum

const (
	// PopoverTop renders the content above its trigger.
	PopoverTop PopoverSide = "top"
	// PopoverRight renders the content to the right of its trigger.
	PopoverRight PopoverSide = "right"
	// PopoverBottom renders the content below its trigger (the default).
	PopoverBottom PopoverSide = "bottom"
	// PopoverLeft renders the content to the left of its trigger.
	PopoverLeft PopoverSide = "left"
)

// Valid indicates if p is any of the valid values for PopoverSide
func (p PopoverSide) Valid() bool {
	switch p {
	case
		PopoverTop,
		PopoverRight,
		PopoverBottom,
		PopoverLeft:
		return true
	}
	return false
}

// Validate returns an error if p is none of the valid values for PopoverSide
func (p PopoverSide) Validate() error {
	if !p.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.PopoverSide", p)
	}
	return nil
}

// ValidOr returns p if it is any of the valid values for PopoverSide, else defaultVal
func (p PopoverSide) ValidOr(defaultVal PopoverSide) PopoverSide {
	if p.Valid() {
		return p
	}
	return defaultVal
}

// Enums returns all valid values for PopoverSide
func (PopoverSide) Enums() []PopoverSide {
	return []PopoverSide{
		PopoverTop,
		PopoverRight,
		PopoverBottom,
		PopoverLeft,
	}
}

// EnumStrings returns all valid values for PopoverSide as strings
func (PopoverSide) EnumStrings() []string {
	return []string{
		"top",
		"right",
		"bottom",
		"left",
	}
}

// String implements the fmt.Stringer interface for PopoverSide
func (p PopoverSide) String() string {
	return string(p)
}

// popoverAnchorStyle is the trigger-side style fragment that names this
// element as a CSS anchor for its associated popover content.
func popoverAnchorStyle(name string) string {
	return "anchor-name: --" + name
}

// popoverContentStyle is the content-side style fragment that anchors the
// popover to its trigger and places it on the requested side with a 4px gap.
// Uses CSS position-area; Chrome 129+ and Safari 26+ understand it.
func popoverContentStyle(name string, side PopoverSide) string {
	base := "position-anchor: --" + name + "; position-area: "
	switch side.ValidOr(PopoverBottom) {
	case PopoverTop:
		return base + "top; margin-bottom: 4px"
	case PopoverRight:
		return base + "right; margin-left: 4px"
	case PopoverLeft:
		return base + "left; margin-right: 4px"
	default:
		return base + "bottom; margin-top: 4px"
	}
}

// popoverContentClasses is shadcn/ui's PopoverContent class set
// (bases/base/ui/popover.tsx + style-vega.css) with the positioning-library
// z-index, origin and animation classes dropped — a native [popover] renders
// in the top layer and CSS anchor positioning handles side placement.
//
// Like modal <dialog> elements (see alertDialogContentClasses), display is
// gated on :popover-open ([&:popover-open]:flex) instead of an unconditional
// flex utility: any author-origin display rule overrides the user-agent
// [popover]:not(:popover-open) { display: none } rule and would render closed
// popovers permanently visible on page load.
const popoverContentClasses = "bg-popover text-popover-foreground ring-foreground/10 [&:popover-open]:flex flex-col gap-4 w-72 rounded-md p-4 text-sm shadow-md ring-1 outline-hidden"

// Popover wraps a trigger and its popover content. It is purely structural;
// the trigger and content are linked by the popover id passed to
// [PopoverTrigger] and [PopoverContent], not by DOM nesting.
//
// shadcn/ui's Popover is Radix-driven. This port replaces Radix with the
// native HTML Popover API (popover attribute + popovertarget) and CSS Anchor
// Positioning, so no client-side framework is needed for open / close /
// light-dismiss / Escape-to-close / top-layer rendering.
func Popover(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "popover", "")
}

// PopoverTrigger renders the button that toggles the popover with the given
// id via popovertarget. popoverID is validated; it is interpolated into the
// trigger's popovertarget attribute and the anchor-name CSS, so it must be a
// safe HTML id.
//
// Defaults (overridable via the AttribIndex < 0 idiom): type="button",
// popovertarget={popoverID}, popovertargetaction="toggle",
// aria-haspopup="dialog", aria-expanded="false" (which [PopoverContent]
// updates while the popover is open), and the anchor-name style.
// Pass any html.* attributes (or html.Class for styling) the normal way; the
// anchor-name fragment is merged into a caller-supplied style.
func PopoverTrigger(popoverID string, attribsChildren ...any) *mx.Element {
	if err := validateID(popoverID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("popovertarget") < 0 {
		e.Attribs = append(e.Attribs, html.PopoverTarget(popoverID))
	}
	if e.AttribIndex("popovertargetaction") < 0 {
		e.Attribs = append(e.Attribs, html.PopoverTargetActionToggle)
	}
	if e.AttribIndex("aria-haspopup") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-haspopup", "dialog"))
	}
	if e.AttribIndex("aria-expanded") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-expanded", "false"))
	}
	mergeStyle(e, popoverAnchorStyle(popoverID))
	return StyleSlot(e, "popover-trigger", "")
}

// popoverExpandedToggle is PopoverContent's default ontoggle: it sets
// aria-expanded on the triggers of the popover that carry one, as
// [PopoverTrigger] renders it, to whether the popover is open. A trigger
// without aria-expanded, such as a tooltip's, is left alone.
const popoverExpandedToggle = /*js*/ `var o=event.newState==='open'?'true':'false';document.querySelectorAll('[popovertarget='+CSS.escape(this.id)+'][aria-expanded]').forEach(function(t){t.setAttribute('aria-expanded',o);})`

// PopoverContent renders the popover body with id={popoverID}, popover="auto"
// (so the browser handles open / close / light-dismiss / Escape) and the
// CSS anchor-position style. side may be "" for the default (bottom).
// Its default ontoggle keeps the aria-expanded of its [PopoverTrigger] in
// step with the popover; a caller's ontoggle replaces it.
func PopoverContent(popoverID string, side PopoverSide, attribsChildren ...any) *mx.Element {
	if err := validateID(popoverID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(attribsChildren...)
	if e.AttribIndex("id") < 0 {
		e.Attribs = append(e.Attribs, html.ID(popoverID))
	}
	if e.AttribIndex("popover") < 0 {
		e.Attribs = append(e.Attribs, html.PopoverAuto)
	}
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("dialog"))
	}
	if e.AttribIndex("ontoggle") < 0 {
		e.Attribs = append(e.Attribs, html.OnToggle(popoverExpandedToggle))
	}
	mergeStyle(e, popoverContentStyle(popoverID, side))
	return StyleSlot(e, "popover-content", popoverContentClasses)
}

// PopoverHeader groups a [PopoverTitle] and [PopoverDescription] at the top
// of a [PopoverContent].
func PopoverHeader(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "popover-header",
		"flex flex-col gap-1 text-sm")
}

// PopoverTitle renders a popover's heading as an <h2>.
func PopoverTitle(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.H2(attribsChildren...), "popover-title", "font-medium")
}

// PopoverDescription renders a popover's supporting description as a <p>.
func PopoverDescription(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.P(attribsChildren...), "popover-description",
		"text-muted-foreground")
}

// mergedStyleAttrib lazily combines one or more caller style attributes with a
// component style fragment at render time, preserving the render context and
// propagating any attribute error.
type mergedStyleAttrib struct {
	existing     []mx.Attrib
	fragment     string
	fragmentFunc func(context.Context) (string, error)
}

func (mergedStyleAttrib) AttribName() string { return "style" }

func (m mergedStyleAttrib) AttribValue(ctx context.Context) (string, error) {
	parts := make([]string, 0, len(m.existing)+1)
	for _, a := range m.existing {
		v, err := a.AttribValue(ctx)
		if err != nil {
			return "", err
		}
		if v = strings.TrimRight(strings.TrimSpace(v), "; "); v != "" {
			parts = append(parts, v)
		}
	}
	frag := m.fragment
	if m.fragmentFunc != nil {
		var err error
		frag, err = m.fragmentFunc(ctx)
		if err != nil {
			return "", err
		}
		frag = strings.TrimRight(strings.TrimSpace(frag), "; ")
	}
	if frag != "" {
		parts = append(parts, frag)
	}
	return strings.Join(parts, "; "), nil
}

// mergeStyle appends fragment to the element's style attribute. If no style
// is present a new one is created; otherwise all existing style attributes
// are combined lazily in order with fragment using "; " separators into a
// single style attribute evaluated with the render context (so multiple caller
// html.Style attributes never cause StyleSlot's last-wins deduplication to
// drop the component's fragment, and context-dependent styles keep their ctx).
func mergeStyle(e *mx.Element, fragment string) {
	if fragment == "" {
		return
	}
	var existing []mx.Attrib
	kept := make([]mx.Attrib, 0, len(e.Attribs)+1)
	for _, a := range e.Attribs {
		if !mx.IsNilAttrib(a) && a.AttribName() == "style" {
			existing = append(existing, a)
			continue
		}
		kept = append(kept, a)
	}
	if len(existing) == 0 {
		e.Attribs = append(kept, html.Style(fragment))
		return
	}
	e.Attribs = append(kept, mergedStyleAttrib{existing: existing, fragment: fragment})
}

// mergeStyleFunc appends a render-time style fragment computed with ctx to
// the element's style attribute, preserving any existing caller style
// attributes lazily.
func mergeStyleFunc(e *mx.Element, fn func(context.Context) (string, error)) {
	if fn == nil {
		return
	}
	var existing []mx.Attrib
	kept := make([]mx.Attrib, 0, len(e.Attribs)+1)
	for _, a := range e.Attribs {
		if !mx.IsNilAttrib(a) && a.AttribName() == "style" {
			existing = append(existing, a)
			continue
		}
		kept = append(kept, a)
	}
	e.Attribs = append(kept, mergedStyleAttrib{existing: existing, fragmentFunc: fn})
}
