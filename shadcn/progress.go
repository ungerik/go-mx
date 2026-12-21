package shadcn

import (
	"context"
	"math"
	"slices"
	"strconv"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

func clampPercent(value float64) float64 {
	if math.IsNaN(value) || value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

// Progress renders a shadcn/ui progress bar as a <div role="progressbar">
// containing a [ProgressIndicator] sized via a CSS transform. value is the
// percent filled, clamped to [0, 100]; pass 0 for an empty bar.
//
// With no children, Progress renders a single-element track directly (the
// classic compact form). When children such as [ProgressLabel] or
// [ProgressValue] are passed, Progress renders upstream's flex-wrap layout
// with those children above a [ProgressTrack] holding the indicator; if the
// caller already passed an explicit [ProgressTrack] or [ProgressIndicator]
// child (e.g. to customize track height), Progress keeps it without appending
// a duplicate track.
//
// role, aria-valuemin/max/now default here and are overridable.
func Progress(value float64, attribsChildren ...any) *mx.Element {
	value = clampPercent(value)

	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("progressbar"))
	}
	if e.AttribIndex("aria-valuemin") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-valuemin", "0"))
	}
	if e.AttribIndex("aria-valuemax") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-valuemax", "100"))
	}
	if e.AttribIndex("aria-valuenow") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-valuenow", value))
	}

	if len(e.Children) > 0 {
		if !hasChildSlot(e.Children, "progress-track", "progress-indicator") {
			e.Children = append(e.Children, ProgressTrack(ProgressIndicator(value)))
		}
		return StyleSlot(e, "progress", "flex flex-wrap gap-3")
	}
	e.Children = append(e.Children, ProgressIndicator(value))
	return StyleSlot(e, "progress", "bg-muted relative h-1.5 w-full overflow-hidden rounded-full")
}

func hasChildSlot(children mx.Components, slots ...string) bool {
	for _, c := range children {
		switch v := c.(type) {
		case *mx.Element:
			if v == nil {
				continue
			}
			for _, a := range v.Attribs {
				if mx.IsNilAttrib(a) || a.AttribName() != "data-slot" {
					continue
				}
				val, err := a.AttribValue(context.Background())
				if err == nil && slices.Contains(slots, val) {
					return true
				}
			}
			if hasChildSlot(v.Children, slots...) {
				return true
			}
		case mx.Components:
			if hasChildSlot(v, slots...) {
				return true
			}
		}
	}
	return false
}

// ProgressTrack renders the muted track bar for a [ProgressIndicator].
// [Progress] wraps its indicator in a ProgressTrack automatically when
// children such as [ProgressLabel] or [ProgressValue] are supplied; callers
// assembling a custom layout can compose ProgressTrack([ProgressIndicator](v))
// directly.
func ProgressTrack(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "progress-track",
		"bg-muted h-1.5 rounded-full relative flex w-full items-center overflow-x-hidden")
}

// ProgressIndicator renders the filled bar inside a [Progress] or
// [ProgressTrack], translated according to value (clamped to [0, 100]).
func ProgressIndicator(value float64, attribsChildren ...any) *mx.Element {
	offset := strconv.FormatFloat(100-clampPercent(value), 'f', -1, 64)
	e := html.Div(attribsChildren...)
	mergeStyle(e, "transform: translateX(-"+offset+"%)")
	return StyleSlot(e, "progress-indicator", "bg-primary h-full w-full flex-1 transition-all")
}

// ProgressLabel renders the label above a [Progress] track.
func ProgressLabel(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Span(attribsChildren...), "progress-label", "text-sm font-medium")
}

// ProgressValue renders the right-aligned tabular value label above a
// [Progress] track.
func ProgressValue(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Span(attribsChildren...), "progress-value",
		"text-muted-foreground ml-auto text-sm tabular-nums")
}
