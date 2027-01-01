package openui

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	oui "github.com/Aniket-508/openui-go/openui-lang"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// FieldValue is what a [Field] can hold: a text, a number, a yes or no, or the
// options that are switched on, by their names.
type FieldValue interface {
	string | float64 | bool | map[string]bool
}

// Field is the value of an input, as a field of the props of a component made
// with [Define]. What the user entered is kept on the server: in the variable
// the program binds it to, as in Input("search", "Search", "text", null, $query), or
// else as a field of the form around it.
//
// An input that is a single element takes [Field.Attribs], such as a text input
// or a select:
//
//	type noteProps struct {
//		Name  string               `openui:"name"`
//		Value openui.Field[string] `openui:"value,optional"`
//	}
//
//	openui.Define("Note", "Input for a note", func(p noteProps) mx.Component {
//		return shadcn.Textarea(p.Value.Attribs(), p.Value.Value())
//	})
//
// One made of several radio buttons or checkboxes takes [Field.GroupAttribs] on
// the element around them, and [Field.OptionAttribs] on each.
//
// The zero Field is an empty input that is disabled.
type Field[T FieldValue] struct {
	state *fieldState
	value T
	set   bool
}

// field is a *Field of any type of value.
type field interface {
	valueKind() propKind
	bind(state *fieldState, v oui.Value)
}

// fieldState is what a Field knows about its place in the interface. The Field
// and the target of the handler share it.
type fieldState struct {
	// form, name and binding say where the value is kept: in the variable
	// binding if there is one, else in the field name of form.
	form, name, binding string
	// component is the name of the component, and kind the type of the value.
	component string
	kind      propKind
	// initial is the value the program gives an input without a binding.
	initial oui.Value

	id, token string
	label     string // an accessible name, for an input without a Control
	err       string
	control   *Control
	required  bool
	enabled   bool
	// choices are the values the browser may send; nil allows any.
	choices []string
	// shown is what the input shows when it cannot show the value it has.
	shown oui.Value
}

func (*Field[T]) valueKind() propKind {
	var zero T
	switch any(zero).(type) {
	case float64:
		return propNumber
	case bool:
		return propBool
	case map[string]bool:
		return propFlags
	}
	return propString
}

// bind stores the value v, which a program can have computed: one of another
// type is converted if that loses nothing, and otherwise counts as not set.
func (f *Field[T]) bind(state *fieldState, v oui.Value) {
	f.state = state
	switch dst := any(&f.value).(type) {
	case *string:
		*dst, f.set = scalarText(v)
	case *float64:
		switch v := v.(type) {
		case oui.Number:
			*dst, f.set = float64(v), true
		case oui.String:
			n, err := strconv.ParseFloat(string(v), 64)
			*dst, f.set = n, err == nil
		}
		if math.IsNaN(*dst) || math.IsInf(*dst, 0) {
			*dst, f.set = 0, false
		}
	case *bool:
		b, ok := v.(oui.Bool)
		*dst, f.set = bool(b), ok
	case *map[string]bool:
		m, ok := v.(*oui.Map)
		if !ok {
			return
		}
		*dst, f.set = make(map[string]bool, m.Len()), true
		for name, on := range m.All() {
			(*dst)[name] = on == oui.Bool(true)
		}
	}
}

// Value returns what the user entered, or else the value the program gives.
func (f Field[T]) Value() T { return f.value }

// IsSet reports whether there is a value, also an empty one.
func (f Field[T]) IsSet() bool { return f.set }

// stateOrZero returns the state, also for the zero Field.
func (f Field[T]) stateOrZero() *fieldState {
	if f.state == nil {
		return &fieldState{}
	}
	return f.state
}

// Required reports whether the [Rules] of the input ask for a value.
func (f Field[T]) Required() bool { return f.stateOrZero().required }

// Error returns the message of the rule the value breaks, if there is one and
// the component has to show it, in an element with the id [Field.ErrorID].
// Inside of a component with a [Control] it is empty: that one shows it.
func (f Field[T]) Error() string {
	if s := f.stateOrZero(); s.control == nil {
		return s.err
	}
	return ""
}

// ErrorID returns the id of the element that shows [Field.Error], which the
// input's aria-describedby names.
func (f Field[T]) ErrorID() string { return f.stateOrZero().id + errorSuffix }

// Suffixes of the ids that belong to an input.
const (
	labelSuffix = "-label"
	hintSuffix  = "-hint"
	errorSuffix = "-error"
)

// Attribs returns the attributes of an input that is a single element: an
// <input>, <textarea> or <select>. They are its id, what the script of this
// package needs, the aria attributes, and disabled while the program is
// streaming. The component adds the value itself.
func (f Field[T]) Attribs() []mx.Attrib {
	s := f.stateOrZero()
	attribs := append(s.attribs(), s.ariaAttribs()...)
	if s.control == nil && s.label != "" {
		attribs = append(attribs, html.Attrib("aria-label", s.label))
	}
	if !s.enabled {
		attribs = append(attribs, html.Disabled)
	}
	return attribs
}

// GroupAttribs returns the attributes of the element around the options of an
// input, such as a shadcn.RadioGroup, except its role. What is checked inside of
// it is its value.
func (f Field[T]) GroupAttribs() []mx.Attrib {
	s := f.stateOrZero()
	attribs := append(s.attribs(), s.ariaAttribs()...)
	switch {
	case s.control != nil:
		s.control.Group = true
		attribs = append(attribs, html.Attrib("aria-labelledby", s.id+labelSuffix))
	case s.label != "":
		attribs = append(attribs, html.Attrib("aria-label", s.label))
	}
	return attribs
}

// OptionAttribs returns the attributes of the radio button or checkbox for one
// value inside of the element with [Field.GroupAttribs]: its id, name and value,
// and whether it is checked or disabled. See [Field.OptionID].
func (f Field[T]) OptionAttribs(value string) []mx.Attrib {
	attribs := []mx.Attrib{html.ID(f.OptionID(value)), html.Name(f.stateOrZero().id), html.Value(value)}
	checked := false
	switch v := any(f.value).(type) {
	case string:
		checked = f.set && v == value
	case map[string]bool:
		checked = v[value]
	}
	if checked {
		attribs = append(attribs, html.Checked)
	}
	if !f.stateOrZero().enabled {
		attribs = append(attribs, html.Disabled)
	}
	return attribs
}

// OptionID returns the id of the radio button or checkbox for value, for the
// element that labels it.
func (f Field[T]) OptionID(value string) string {
	return f.stateOrZero().id + "-" + shortHash(value)
}

// Name returns the name that the options of the input share.
func (f Field[T]) Name() string { return f.stateOrZero().id }

// Choices names the values the user can choose from. The handler refuses all
// others, which only a changed page can send. When the program gives the input
// another one, it counts as not chosen. A Field[map[string]bool] needs the
// choices: the browser sends the options that are on, and the rest is off.
func (f Field[T]) Choices(values ...string) {
	if f.state == nil {
		return
	}
	f.state.choices = append([]string{}, values...)
	switch v := any(f.value).(type) {
	case string:
		if f.set && v != "" && !slices.Contains(values, v) {
			f.state.shown = oui.String("")
		}
	case map[string]bool:
		shown := oui.NewMap(len(v))
		for _, name := range values {
			if on, ok := v[name]; ok {
				shown.Set(name, oui.Bool(on))
			}
		}
		if shown.Len() < len(v) {
			f.state.shown = shown
		}
	}
}

// shows notes that the input shows v, because it cannot show its value. A click
// that sends the input then sends v, which is what the user agreed to.
func (f Field[T]) shows(v oui.Value) {
	if f.state != nil {
		f.state.shown = v
	}
}

func (s *fieldState) attribs() []mx.Attrib {
	attribs := []mx.Attrib{html.ID(s.id)}
	if !s.enabled {
		return attribs
	}
	attribs = append(attribs, html.DataAttr("mx-openui-field", s.token))
	if s.form != "" {
		attribs = append(attribs, html.DataAttr("mx-openui-form", shortHash(s.form)))
	}
	if s.binding != "" {
		// Something else may show the value, so it is sent while typing.
		attribs = append(attribs, html.DataAttr("mx-openui-live", ""))
	}
	return attribs
}

func (s *fieldState) ariaAttribs() []mx.Attrib {
	var attribs []mx.Attrib
	if s.required {
		attribs = append(attribs, html.Attrib("aria-required", "true"))
	}
	var describedBy []string
	if s.control != nil && s.control.hint {
		describedBy = append(describedBy, s.id+hintSuffix)
	}
	if s.err != "" {
		attribs = append(attribs, html.Attrib("aria-invalid", "true"))
		describedBy = append(describedBy, s.id+errorSuffix)
	}
	if len(describedBy) > 0 {
		attribs = append(attribs, html.Attrib("aria-describedby", strings.Join(describedBy, " ")))
	}
	return attribs
}

// parse returns the value for what the browser sent, or false for what the input
// cannot have sent.
func (s *fieldState) parse(sent []string) (oui.Value, bool) {
	if s.choices != nil {
		for _, value := range sent {
			if value != "" && !slices.Contains(s.choices, value) {
				return nil, false
			}
		}
	}
	text := ""
	if len(sent) > 0 {
		text = sent[0]
	}
	switch s.kind {
	case propNumber:
		if len(sent) > 0 && text == "" {
			// The user cleared the input. Without a value, it would show the one
			// the program gives it again.
			return oui.String(""), true
		}
		n, err := strconv.ParseFloat(text, 64)
		return oui.Number(n), err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
	case propBool:
		return oui.Bool(text == "true"), true
	case propFlags:
		on := oui.NewMap(len(s.choices))
		for _, choice := range s.choices {
			on.Set(choice, oui.Bool(slices.Contains(sent, choice)))
		}
		return on, true
	}
	// A browser sends the line breaks of a textarea as CRLF.
	return oui.String(strings.ReplaceAll(text, "\r\n", "\n")), true
}

// Rules are the validation rules of an input, as a field of its props: an object
// the model writes, such as {required: true, minLength: 3}. Only a primary
// button in a Form checks them before sending a message or calling an
// application action. [Field.Error] and [Control].Error have the message.
type Rules struct {
	// Required reports whether the input needs a value.
	Required bool
}

// ruleTypes are the rules of section 5.4 of the OpenUI Lang specification.
var ruleTypes = []struct{ name, typ string }{
	{"required", "boolean"},
	{"email", "boolean"},
	{"url", "boolean"},
	{"numeric", "boolean"},
	{"min", "number"},
	{"max", "number"},
	{"minLength", "number"},
	{"maxLength", "number"},
	{"pattern", "string"},
}

func rulesOf(v oui.Value) Rules {
	rules, ok := v.(*oui.Map)
	if !ok {
		return Rules{}
	}
	required, _ := rules.Get("required")
	return Rules{Required: required == oui.Bool(true)}
}

// Control is an input inside of another component that labels it: any component
// of the library with a [Field], already rendered, and what its label needs. It
// is a field of the props of the component around it.
//
//	type labeledProps struct {
//		Label string         `openui:"label"`
//		Input openui.Control `openui:"input"`
//	}
//
// A string field named hint of the same component is announced as the input's
// description, and has to be shown in an element with the id [Control.HintID].
type Control struct {
	// Component is the rendered input.
	mx.Component
	// ID is the id of the input, for the for attribute of its label.
	ID string
	// Group reports that the input is a group of options. It has no single
	// element to label: the label is an element with the id [Control.LabelID],
	// without a for attribute.
	Group bool
	// Required reports whether the input's rules ask for a value.
	Required bool
	// Error is the message of the rule the value breaks, or empty. It has to be
	// shown in an element with the id [Control.ErrorID].
	Error string

	hint bool
}

// LabelID returns the id of the element with the label.
func (c Control) LabelID() string { return c.ID + labelSuffix }

// HintID returns the id of the element with the hint.
func (c Control) HintID() string { return c.ID + hintSuffix }

// ErrorID returns the id of the element with the error.
func (c Control) ErrorID() string { return c.ID + errorSuffix }

// field returns the Field of a component for the value v of its argument.
func (r *renderer) field(kind propKind, v oui.Value) *fieldState {
	e := r.owner
	s := &fieldState{
		form:      r.form,
		name:      textProp(e, "name"),
		component: strings.ToLower(e.Name),
		kind:      kind,
		label:     cmp.Or(textProp(e, "placeholder"), strings.ReplaceAll(textProp(e, "name"), "_", " ")),
		control:   r.current.control,
		required:  rulesOf(e.Prop("rules")).Required,
		enabled:   r.interactive,
	}
	if binding, ok := v.(oui.Binding); ok {
		s.binding = string(binding)
	} else {
		s.initial = v
	}
	s.token = shortHash("field", s.form, s.name, s.binding, s.component)
	// An input written inside of another component is known by what it is for:
	// its place changes when something appears before it.
	key := r.current.key
	if e.Statement == "" {
		key = s.token
	}
	s.id = r.id("field", key)
	if r.interactive {
		if message := r.runtime.FieldError(s.form, s.name); message != "" {
			s.err = LabelsFromContext(r.ctx).validation(message)
		}
		r.fields = append(r.fields, s)
	}
	if s.control != nil {
		s.control.ID = s.id
		s.control.Group = kind == propFlags
		s.control.Required = s.required
		s.control.Error = s.err
	}
	return s
}

// fieldValue returns what the user entered into the field s, or else the value
// v the program gives it.
func (r *renderer) fieldValue(s *fieldState, v oui.Value) oui.Value {
	if s.binding != "" {
		return r.runtime.Field("", s.binding)
	}
	if entered := r.runtime.Field(s.form, s.name); entered != nil {
		return entered
	}
	return v
}

// textProp returns the text of an argument of e, or "".
func textProp(e *oui.Element, name string) string {
	text, _ := scalarText(e.Prop(name))
	return text
}
