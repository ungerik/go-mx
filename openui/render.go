package openui

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"time"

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
	// maxFrameBytes bounds the markup of the whole interface.
	maxFrameBytes = 4 << 20
	// maxFrameTextBytes bounds the texts passed to components, which work on
	// them before there is any markup to count, such as a table that measures
	// its cells.
	maxFrameTextBytes = maxFrameBytes
	// maxFrameWritten bounds the markup written for all components together.
	// That of a component is written again for every component around it.
	maxFrameWritten = 16 << 20
	// maxFrameValues bounds the values in lists of data, such as the cells
	// of tables and the points of charts. Each becomes several elements
	// before there is any markup to count.
	maxFrameValues = 20_000
	// maxContainerBytes is what a component around others may still write
	// itself when the interface becomes too large inside of it, so that what
	// fits is shown.
	maxContainerBytes = 4096
)

// The errors of this file are sentinels and texts for the model. They come from
// the standard library because the text of a go-errs error holds the call stack.

// errFrameTooLarge stops the rendering of a component past one of the limits
// for bytes and values.
var errFrameTooLarge = errors.New("openui: frame too large")

// renderer renders one frame. Every component is rendered into a buffer of
// its own, so that one that fails can be left out of the component around it.
type renderer struct {
	ctx context.Context
	lib *Library
	// streaming is true until the program is complete.
	streaming bool
	// lastGood holds the markup the components of the last frame had, by their
	// keys, while the program is streaming, and good that of this frame.
	lastGood, good map[string]string
	// reported holds the names of the components with an error reported
	// while the program is streaming, which would come back in every frame.
	reported map[string]bool

	// interactive reports whether inputs and buttons work: the program is
	// complete and a Handler takes the events.
	interactive bool
	// answerID tells the ids of this interface from those of others.
	answerID string
	runtime  *oui.Runtime
	// mutations holds the names of the program's mutations, and places counts
	// the components of each place. fixed counts those that the program has in a
	// fixed position, and not in a template that is repeated or a condition, and
	// repeats reports that there is such a template. salt makes the hashes of the
	// program's actions its own.
	mutations map[string]bool
	places    map[place]int
	fixed     map[place]int
	repeats   bool
	salt      string

	// current is the component whose props are being decoded, and owner the
	// element the props belong to: that of current, or a data component in it.
	current *parent
	owner   *oui.Element
	// form is the name of the form around current, and control what the
	// component around it with a Control gets to know of the next one.
	form    string
	control *Control
	ids     map[string]int // how often a key has been used
	// actions and fields are those of the components rendered so far.
	actions    []*actionState
	fields     []*fieldState
	actionTime time.Duration

	components int
	values     int
	textBytes  int
	bytes      int
	written    int
	tooLarge   bool // the components not begun yet are left out
	problems   []Problem
	known      map[Problem]bool // the same problems
}

// parent is what the components inside of a component need to know about it.
type parent struct {
	element *oui.Element
	key     string
	// depth counts the components around it, and itself.
	depth int
	// inline counts the components written inside of it, and bytes is the
	// markup of all components in it.
	inline, bytes int
	// control is set when the component is in the Control of another one.
	control *Control
}

// key identifies e from frame to frame: by the name of its statement, or by its
// place among those written inside of the component around it. Named ones do not
// count for that, because they are missing until their statement arrives.
func (r *renderer) key(e *oui.Element) string {
	if r.current == nil {
		return cmp.Or(e.Statement, e.Name)
	}
	if e.Statement != "" {
		return e.Statement
	}
	r.current.inline++
	return fmt.Sprintf("%s/%d:%s", r.current.key, r.current.inline, e.Name)
}

// depth returns how often the markup of a component inside of the current one is
// written: for itself and for every component around it.
func (r *renderer) depth() int {
	if r.current == nil {
		return 1
	}
	return r.current.depth + 1
}

// room returns how many bytes of markup a component at depth may still add.
func (r *renderer) room(depth int) int {
	return max(0, min(maxFrameBytes-r.bytes, (maxFrameWritten-r.written)/depth))
}

// count adds the n bytes of markup that a component at depth added itself.
func (r *renderer) count(n, depth int) {
	r.bytes += n
	r.written += n * depth
}

// element renders e and reports whether it has any markup.
//
// A component that fails while the program is streaming is usually one whose
// data has arrived in part, such as a chart with fewer values than labels. It
// keeps the markup it had, and is not reported. In a complete program it is
// left out: what it showed before may be wrong.
func (r *renderer) element(e *oui.Element) (markup string, ok bool) {
	key := r.key(e)
	c := r.lib.components[e.Name]
	if c == nil {
		return "", false // the language runtime reports it
	}
	if c.render == nil {
		r.renderError(e, "the component only carries data for another one and shows nothing by itself")
		return "", false
	}
	r.components++
	if r.tooLarge || r.components > maxFrameComponents || r.room(r.depth()) == 0 {
		r.tooLarge = true
		return "", false
	}
	markup, err := r.component(c, e, key)
	if err == nil {
		if r.streaming {
			r.good[key] = markup
		}
		return markup, true
	}
	if errors.Is(err, errFrameTooLarge) {
		r.tooLarge = true
		return "", false
	}
	message, forModel := mx.UserMessage(err)
	if !forModel {
		message = "the component could not be rendered"
		if !r.streaming || !r.reported[e.Name] {
			mx.ReportHiddenError(r.ctx, err)
		}
	}
	if r.streaming {
		if !forModel {
			r.reported[e.Name] = true
		}
		markup, ok = r.lastGood[key]
		if !ok {
			return "", false
		}
		if len(markup) > r.room(r.depth()) {
			r.tooLarge = true
			return "", false
		}
		r.count(len(markup), r.depth())
		if r.current != nil {
			r.current.bytes += len(markup)
		}
		r.good[key] = markup
		return markup, true
	}
	r.renderError(e, message)
	return "", false
}

// renderError adds the problem that e could not be rendered, unless the program
// is streaming, when e may only be unfinished.
func (r *renderer) renderError(e *oui.Element, message string) {
	if !r.streaming {
		r.report(Problem{Code: "render-error", Statement: e.Statement, Component: e.Name, Message: message})
	}
}

// report adds a problem, once: a statement used in several places renders in
// each of them.
func (r *renderer) report(p Problem) {
	if !r.known[p] {
		r.known[p] = true
		r.problems = append(r.problems, p)
	}
}

// component renders e with c, turning a panic into an error.
func (r *renderer) component(c *Component, e *oui.Element, key string) (markup string, err error) {
	outer := r.current
	self := &parent{element: e, key: key, depth: r.depth(), control: r.control}
	r.current, r.control = self, nil
	values, textBytes := r.values, r.textBytes
	form, actions, fields := r.form, len(r.actions), len(r.fields)
	// The language runtime groups the fields of a form in the same way.
	if name, ok := e.Prop("name").(oui.String); ok && e.Name == "Form" {
		r.form = string(name)
	}
	defer func() {
		r.current, r.form = outer, form
		if err == errFrameTooLarge {
			// Without its data the component around it may fit.
			r.values, r.textBytes = values, textBytes
		}
		if p := recover(); p != nil {
			err = errs.AsErrorWithDebugStack(p)
		}
		if err != nil {
			// What is not shown cannot be used.
			r.actions, r.fields = r.actions[:actions], r.fields[:fields]
		}
	}()
	props := reflect.New(c.propsType).Elem()
	for _, p := range c.props {
		err := r.decodeArgument(p, e, props)
		if err == errFrameTooLarge {
			return "", err
		}
		if err != nil {
			return "", mx.FormMessage(argumentMessage(p, err))
		}
	}
	comp := c.render(props)
	if comp == nil {
		return "", nil
	}
	// The markup of the components inside has been counted already.
	room := r.room(self.depth)
	if c.container {
		room = max(room, maxContainerBytes)
	}
	buf := limitedBuffer{limit: self.bytes + room}
	err = comp.Render(r.ctx, mx.DefaultWriterFactory.NewWriter(&buf))
	if err != nil {
		return "", err
	}
	r.count(max(0, buf.Len()-self.bytes), self.depth)
	if outer != nil {
		outer.bytes += buf.Len()
	}
	return buf.String(), nil
}

// limitedBuffer collects the markup of one component up to a limit.
type limitedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > b.limit {
		return 0, errFrameTooLarge
	}
	return b.Buffer.Write(p)
}

// The errors of decode complete the sentence `argument "name" …`. errNull is
// returned unwrapped for a value that is null itself, and wrapped for one that
// has a null inside. errLeftOut is a component that could not be rendered,
// which has a problem of its own.
var (
	errNull    = errors.New("is null")
	errLeftOut = errors.New("could not be rendered")
	errType    = errors.New("has the wrong type")
)

func argumentMessage(p prop, err error) string {
	return fmt.Sprintf("argument %q %s", p.name, err)
}

// decodeArgument stores the argument p of e in its field of props. An optional
// one that cannot be stored is left out, which is no error but a problem.
func (r *renderer) decodeArgument(p prop, e *oui.Element, props reflect.Value) error {
	outer := r.owner
	r.owner = e
	defer func() { r.owner = outer }()
	field := props.Field(p.field)
	var err error
	if p.typ.kind == propAction {
		var action Action
		action, err = r.action(p, e.Prop(p.name))
		field.Set(reflect.ValueOf(action))
	} else {
		err = r.decode(p.typ, e.Prop(p.name), field)
	}
	if err == nil || err == errFrameTooLarge || !p.optional {
		return err
	}
	field.SetZero()
	if err != errNull && err != errLeftOut && !r.streaming {
		r.report(Problem{Code: "type-mismatch", Statement: e.Statement, Component: e.Name, Path: "/" + p.name, Message: argumentMessage(p, err)})
	}
	return nil
}

// countText counts a text passed to a component and reports whether it is
// within the limit.
func (r *renderer) countText(text string) bool {
	r.textBytes += len(text)
	return r.textBytes <= maxFrameTextBytes
}

// decode stores v in dst, a value of the Go type t was derived from. The
// language runtime has checked literal arguments already; a computed one can
// still have any type.
func (r *renderer) decode(t propType, v oui.Value, dst reflect.Value) error {
	if t.kind == propField {
		state := r.field(t.elem.kind, v)
		value := r.fieldValue(state, v)
		if text, ok := scalarText(value); ok && !r.countText(text) {
			return errFrameTooLarge
		}
		dst.Addr().Interface().(field).bind(state, value)
		return nil
	}
	if v == nil {
		if t.nullable() {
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
		if !r.countText(text) {
			return errFrameTooLarge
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
			if !r.countText(string(v)) {
				return errFrameTooLarge
			}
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
				return errLeftOut
			}
			dst.Set(reflect.ValueOf(mx.Raw(markup)))
			return nil
		}
		text, ok := scalarText(v)
		if !ok {
			return errType
		}
		if !r.countText(text) {
			return errFrameTooLarge
		}
		dst.Set(reflect.ValueOf(mx.Text(text)))
	case propRules:
		dst.Set(reflect.ValueOf(rulesOf(v)))
	case propControl:
		e, ok := v.(*oui.Element)
		if !ok || !slices.Contains(t.names, e.Name) {
			return errors.New("is not an input")
		}
		control := &Control{hint: textProp(r.owner, "hint") != ""}
		r.control = control
		markup, ok := r.element(e)
		r.control = nil
		if !ok {
			return errLeftOut
		}
		control.Component = mx.Raw(markup)
		dst.Set(reflect.ValueOf(*control))
	case propData:
		e, ok := v.(*oui.Element)
		if !ok || !slices.Contains(t.names, e.Name) {
			return fmt.Errorf("is not a %s", t.names[0])
		}
		for _, p := range r.lib.components[e.Name].props {
			err := r.decodeArgument(p, e, dst)
			if err == errFrameTooLarge {
				return err
			}
			if err != nil {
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
			if t.elem.kind != propComponent {
				if r.values++; r.values > maxFrameValues {
					return errFrameTooLarge
				}
			}
			value := reflect.New(dst.Type().Elem()).Elem()
			err := r.decode(*t.elem, item, value)
			if err == errFrameTooLarge {
				return err
			}
			if err != nil && t.elem.kind == propComponent {
				// The others render without it.
				if err == errType {
					r.renderError(r.current.element, fmt.Sprintf("item %d of a list of components is no component", i+1))
				}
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

// decodeParams returns the arguments of an action made with DefineAction. The
// language runtime has checked them: a button whose action has a wrong one is
// disabled.
func (l *Library) decodeParams(ctx context.Context, c *Component, params *oui.Map) (reflect.Value, error) {
	r := &renderer{ctx: ctx, lib: l, known: make(map[Problem]bool)}
	e := &oui.Element{Name: c.name, Props: params}
	dst := reflect.New(c.propsType).Elem()
	for _, p := range c.props {
		err := r.decodeArgument(p, e, dst)
		if err != nil {
			return dst, errors.New(argumentMessage(p, err))
		}
	}
	return dst, nil
}
