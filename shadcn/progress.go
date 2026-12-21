package shadcn

import (
	"math"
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
// with those children above a [ProgressTrack] holding the indicator.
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

	indicator := ProgressIndicator(value)
	if len(e.Children) > 0 {
		e.Children = append(e.Children, ProgressTrack(indicator))
		return StyleSlot(e, "progress", "flex flex-wrap gap-3")
	}
	e.Children = append(e.Children, indicator)
	return StyleSlot(e, "progress", "bg-muted relative h-1.5 w-full overflow-hidden rounded-full")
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
