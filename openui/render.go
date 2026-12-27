package openui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"

	oui "github.com/Aniket-508/openui-go/openui-lang"
	"github.com/domonda/go-errs"

	"unger.software/go-mx"
)

// Limits of one frame. A short program can ask for an enormous interface, by
// referring to the same statement many times or by repeating a template, and
// a frame is rendered several times a second.
const (
	// maxFrameComponents bounds the components rendered.
	maxFrameComponents = 4096
	// maxFrameBytes bounds the markup written for all components together. A
	// component's markup counts again in every component around it.
	maxFrameBytes = 16 << 20
)

// errFrameTooLarge stops the rendering of a component past maxFrameBytes.
var errFrameTooLarge = errors.New("openui: frame too large")

// renderer renders one frame. Every component is rendered into a buffer of
// its own, so that one that fails can be left out of the component around it.
type renderer struct {
	ctx context.Context
	lib *Library
	// lastGood holds the markup every named statement rendered to last, while
	// the program is streaming, and is nil once it is complete.
	lastGood map[string]string

	components int
	bytes      int
	tooLarge   bool
	problems   []Problem
}

// element renders e and reports whether it has any markup.
//
// A component that fails while the program is streaming is usually one whose
// data has arrived in part, such as a chart with fewer values than labels. It
// keeps the markup it had, and is not reported. In a complete program it is
// left out: what it showed before may be wrong.
func (r *renderer) element(e *oui.Element) (markup string, ok bool) {
	c := r.lib.components[e.Name]
	if c == nil {
		return "", false // the language runtime reports it
	}
	if c.render == nil {
		if r.lastGood == nil {
			r.report(Problem{Code: "render-error", Statement: e.Statement, Component: e.Name,
				Message: "the component only carries data for another one and shows nothing by itself"})
		}
		return "", false
	}
	if r.components++; r.components > maxFrameComponents {
		r.tooLarge = true
		return "", false
	}
	markup, err := r.component(c, e)
	switch {
	case err == nil:
		if r.lastGood != nil && e.Statement != "" {
			r.lastGood[e.Statement] = markup
		}
		return markup, true
	case errors.Is(err, errFrameTooLarge):
		r.tooLarge = true
		return "", false
	case r.lastGood != nil:
		markup, ok = r.lastGood[e.Statement]
		return markup, ok
	}
	message, ok := mx.UserMessage(err)
	if !ok {
		message = "the component could not be rendered"
		mx.ReportHiddenError(r.ctx, err)
	}
	r.report(Problem{Code: "render-error", Statement: e.Statement, Component: e.Name, Message: message})
	return "", false
}

// report adds a problem, once: a statement used in several places renders in
// each of them.
func (r *renderer) report(p Problem) {
	if !slices.Contains(r.problems, p) {
		r.problems = append(r.problems, p)
	}
}

// component renders e with c, turning a panic into an error.
func (r *renderer) component(c *Component, e *oui.Element) (markup string, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = errs.AsErrorWithDebugStack(p)
		}
	}()
	props := reflect.New(c.propsType).Elem()
	for _, p := range c.props {
		field := props.Field(p.field)
		err := r.decode(p.typ, e.Prop(p.name), field)
		if err == nil {
			continue
		}
		message := fmt.Sprintf("argument %q %s", p.name, err)
		if !p.optional {
			return "", mx.FormMessage(message)
		}
		field.SetZero()
		if err != errNull && r.lastGood == nil {
			r.report(Problem{Code: "type-mismatch", Statement: e.Statement, Component: e.Name, Path: "/" + p.name, Message: message})
		}
	}
	comp := c.render(props)
	if comp == nil {
		return "", nil
	}
	buf := limitedBuffer{renderer: r}
	if err := comp.Render(r.ctx, mx.DefaultWriterFactory.NewWriter(&buf)); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// limitedBuffer collects the markup of one component and counts it against
// the renderer's maxFrameBytes.
type limitedBuffer struct {
	bytes.Buffer
	renderer *renderer
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.renderer.bytes += len(p); b.renderer.bytes > maxFrameBytes {
		return 0, errFrameTooLarge
	}
	return b.Buffer.Write(p)
}

// The errors of decode complete the sentence `argument "name" …`. errNull is
// returned unwrapped for a value that is null itself, and wrapped for one that
// has a null inside.
var (
	errNull = errors.New("is null")
	errType = errors.New("has the wrong type")
)

// decode stores v in dst, a value of the Go type t was derived from. The
// language runtime has checked literal arguments already; a computed one can
// still have any type.
func (r *renderer) decode(t propType, v oui.Value, dst reflect.Value) error {
	if v == nil {
		if t.kind == propScalar || t.kind == propNullableNumber {
			return nil
		}
		return errNull
	}
	switch t.kind {
	case propString:
		text, ok := scalarText(v)
		if !ok {
			return errType
		}
		dst.SetString(text)
	case propEnum:
		text, ok := v.(oui.String)
		if !ok {
			return errType
		}
		if !slices.Contains(t.names, string(text)) {
			return fmt.Errorf("is not one of %q", t.names)
		}
		dst.SetString(string(text))
	case propBool:
		b, ok := v.(oui.Bool)
		if !ok {
			return errType
		}
		dst.SetBool(bool(b))
	case propNumber, propNullableNumber:
		n, ok := v.(oui.Number)
		if !ok {
			return errType
		}
		if math.IsNaN(float64(n)) || math.IsInf(float64(n), 0) {
			return errors.New("is not a finite number")
		}
		if t.kind == propNullableNumber {
			dst.Set(reflect.New(dst.Type().Elem()))
			dst = dst.Elem()
		}
		dst.SetFloat(float64(n))
	case propScalar:
		switch v := v.(type) {
		case oui.String:
			dst.Set(reflect.ValueOf(string(v)))
		case oui.Number:
			dst.Set(reflect.ValueOf(float64(v)))
		case oui.Bool:
			dst.Set(reflect.ValueOf(bool(v)))
		default:
			return errType
		}
	case propComponent:
		if e, ok := v.(*oui.Element); ok {
			markup, ok := r.element(e)
			if !ok {
				return errNull // left out, and reported where it matters
			}
			dst.Set(reflect.ValueOf(mx.Raw(markup)))
			return nil
		}
		text, ok := scalarText(v)
		if !ok {
			return errType
		}
		dst.Set(reflect.ValueOf(mx.Text(text)))
	case propData:
		e, ok := v.(*oui.Element)
		if !ok || !slices.Contains(t.names, e.Name) {
			return fmt.Errorf("is not a %s", t.names[0])
		}
		for _, p := range r.lib.components[e.Name].props {
			if err := r.decode(p.typ, e.Prop(p.name), dst.Field(p.field)); err != nil {
				if err == errNull && p.optional {
					continue
				}
				return fmt.Errorf("has a %s whose %q %w", e.Name, p.name, err)
			}
		}
	case propList:
		list, ok := v.(oui.List)
		if !ok {
			return errType
		}
		items := reflect.MakeSlice(dst.Type(), 0, len(list))
		for i, item := range list {
			value := reflect.New(dst.Type().Elem()).Elem()
			err := r.decode(*t.elem, item, value)
			if err == errNull && t.elem.kind == propComponent {
				continue
			}
			if err != nil {
				return fmt.Errorf("has an item %d that %w", i+1, err)
			}
			items = reflect.Append(items, value)
		}
		dst.Set(items)
	}
	return nil
}

// scalarText returns the text of a string, number or boolean, numbers written
// as JavaScript writes them.
func scalarText(v oui.Value) (string, bool) {
	switch v := v.(type) {
	case oui.String:
		return string(v), true
	case oui.Number, oui.Bool:
		return string(oui.MarshalJSON(v)), true
	}
	return "", false
}
