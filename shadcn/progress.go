package shadcn

import (
	"context"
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
// With no children (or with a single direct [ProgressIndicator] child),
// Progress renders a compact single-element track directly. When other
// children such as [ProgressLabel] or [ProgressValue] are passed, Progress
// renders upstream's flex-wrap layout and appends a [ProgressTrack] holding
// the indicator unless the rendered children already emit a [ProgressTrack] or
// [ProgressIndicator] (including via [mx.If] or [mx.ComponentFunc]); a bare
// [ProgressIndicator] alongside labels is wrapped in a [ProgressTrack].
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

	if len(e.Children) == 0 {
		e.Children = append(e.Children, ProgressIndicator(value))
		return StyleSlot(e, "progress", "bg-muted relative h-1.5 w-full overflow-hidden rounded-full")
	}
	if len(e.Children) == 1 && elementSlot(e.Children[0]) == "progress-indicator" {
		return StyleSlot(e, "progress", "bg-muted relative h-1.5 w-full overflow-hidden rounded-full")
	}

	children := e.Children
	e.Children = mx.Components{mx.ComponentFunc(func(ctx context.Context, w mx.Writer) error {
		pw := &progressChildWriter{Writer: w}
		if err := children.Render(ctx, pw); err != nil {
			return err
		}
		if !pw.sawTrack {
			return ProgressTrack(ProgressIndicator(value)).Render(ctx, w)
		}
		return nil
	})}
	return StyleSlot(e, "progress", "flex flex-wrap gap-3")
}

func elementSlot(c mx.Component) string {
	el, ok := c.(*mx.Element)
	if !ok || el == nil {
		return ""
	}
	for i := len(el.Attribs) - 1; i >= 0; i-- {
		a := el.Attribs[i]
		if mx.IsNilAttrib(a) || a.AttribName() != "data-slot" {
			continue
		}
		switch s := a.(type) {
		case mx.Attribute, mx.ConstAttrib:
			val, err := s.AttribValue(context.Background())
			if err == nil {
				return val
			}
		}
		return ""
	}
	return ""
}

const progressTrackClasses = "bg-muted h-1.5 rounded-full relative flex w-full items-center overflow-x-hidden"

type bufferedAttr struct {
	name, value string
}

// progressChildWriter intercepts rendered children of a multi-child [Progress].
// It wraps any bare top-level progress-indicator (whether passed directly or
// emitted via [mx.If], [mx.Components], or [mx.ComponentFunc]) in a
// progress-track element and records whether a track or indicator was emitted
// so Progress only appends a fallback track when none was rendered.
type progressChildWriter struct {
	mx.Writer
	depth           int
	sawTrack        bool
	buffering       bool
	pendingElem     string
	pendingAttrs    []bufferedAttr
	isBareIndicator bool
	wrappedTrack    bool
}

func (p *progressChildWriter) BeginElement(elem string) error {
	p.depth++
	if p.depth == 1 {
		p.buffering = true
		p.pendingElem = elem
		p.pendingAttrs = p.pendingAttrs[:0]
		p.isBareIndicator = false
		return nil
	}
	return p.Writer.BeginElement(elem)
}

func (p *progressChildWriter) Attribute(name, value string) error {
	if name == "data-slot" {
		if value == "progress-track" {
			p.sawTrack = true
			if p.buffering {
				p.isBareIndicator = false
			}
		} else if value == "progress-indicator" {
			p.sawTrack = true
			if p.buffering {
				p.isBareIndicator = true
			}
		}
	}
	if p.buffering {
		p.pendingAttrs = append(p.pendingAttrs, bufferedAttr{name: name, value: value})
		return nil
	}
	return p.Writer.Attribute(name, value)
}

func (p *progressChildWriter) flushStartTag() error {
	p.buffering = false
	if p.isBareIndicator {
		if err := p.Writer.BeginElement("div"); err != nil {
			return err
		}
		if err := p.Writer.Attribute("data-slot", "progress-track"); err != nil {
			return err
		}
		if err := p.Writer.Attribute("class", progressTrackClasses); err != nil {
			return err
		}
		if err := p.Writer.CloseElementStartTag(); err != nil {
			return err
		}
		p.wrappedTrack = true
	}
	if err := p.Writer.BeginElement(p.pendingElem); err != nil {
		return err
	}
	for _, a := range p.pendingAttrs {
		if err := p.Writer.Attribute(a.name, a.value); err != nil {
			return err
		}
	}
	return nil
}

func (p *progressChildWriter) CloseElementStartTag() error {
	if p.buffering {
		if err := p.flushStartTag(); err != nil {
			return err
		}
	}
	return p.Writer.CloseElementStartTag()
}

func (p *progressChildWriter) EndElement() error {
	if p.buffering {
		if err := p.flushStartTag(); err != nil {
			return err
		}
	}
	if err := p.Writer.EndElement(); err != nil {
		return err
	}
	p.depth--
	if p.depth == 0 && p.wrappedTrack {
		p.wrappedTrack = false
		return p.Writer.EndElement()
	}
	return nil
}

// ProgressTrack renders the muted track bar for a [ProgressIndicator].
// [Progress] wraps its indicator in a ProgressTrack automatically when
// children such as [ProgressLabel] or [ProgressValue] are supplied; callers
// assembling a custom layout can compose ProgressTrack([ProgressIndicator](v))
// directly.
func ProgressTrack(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "progress-track", progressTrackClasses)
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
