package openui

import (
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"

	oui "github.com/Aniket-508/openui-go/openui-lang"
	"github.com/domonda/go-errs"

	"unger.software/go-mx"
)

// Component is a component a program can call: its name, its props and how to
// render it. Make one with [Define], [DefineData] or [DefineAction] and pass it
// to [NewLibrary].
type Component struct {
	name        string
	description string
	propsType   reflect.Type
	// render is nil for a data component and for an action.
	render func(props reflect.Value) mx.Component
	// run is only set for an action, see DefineAction.
	run func(r *http.Request, event Event, params reflect.Value) (mx.Component, error)

	// props and container are filled in by NewLibrary, which knows the other
	// components. container reports whether other components can be inside of
	// this one.
	props     []prop
	container bool
}

// Define returns a component that a program calls by name with the fields of
// the struct P as arguments, in the order of the fields.
//
//	type calloutProps struct {
//		Title string `openui:"title"`
//		Text  string `openui:"text,optional"`
//	}
//
//	openui.Define("Callout", "Highlighted note", func(p calloutProps) mx.Component {
//		return shadcn.Alert("", shadcn.AlertTitle(p.Title), shadcn.AlertDescription(p.Text))
//	})
//
// Every exported field needs an openui tag with the name the model sees;
// ",optional" marks an argument that may be left out, whose field then has its
// zero value. Optional fields come last. `openui:"-"` leaves a field out. The
// type of a field is one of:
//
//   - string, bool or float64;
//   - *float64: a number, or nil for null, such as a missing measurement, or
//     when the argument is left out;
//   - a string type with an EnumStrings method, as go-enum generates it: the
//     model may pass only one of its values;
//   - [mx.Component]: any component of the library, already rendered, and
//     [mx.Components] for a list of them;
//   - the props struct of another component of the library: the model writes
//     that component, and render gets its props instead of its markup;
//   - any: a string, a bool or a float64, or nil for null or when the argument
//     is left out;
//   - a slice of one of these, or of a slice.
//
// A component the user can interact with has fields of these types, which a
// slice cannot hold:
//
//   - [Action]: what a click does, for a button;
//   - [Field]: the value of an input, named value and optional. The component
//     also needs a required string field tagged openui:"name";
//   - [Rules]: the validation rules of an input, named rules and optional;
//   - [Control]: an input together with what its label needs to know.
//
// A component named Form with a string field named name groups the inputs inside
// of it. A primary button in the form checks their rules before sending a
// message or calling an application action. Rules only run inside a form.
//
// The description is part of the system prompt, so it should tell the model
// what the names and types do not: when to use the component, and the units or
// format of its arguments. It has to be a single line.
//
// To refuse props that have valid types but make no sense together, render
// returns an [mx.NewErrElement] with an [mx.FormMessage], whose text becomes
// the message of the [Problem]. An error without an [mx.UserMessage] is
// reported through [mx.ReportError] and described to the model only in general
// terms. While the program is streaming, only the first such error of each
// component is reported. A component that fails is left out; the rest renders.
func Define[P any](name, description string, render func(props P) mx.Component) Component {
	return Component{
		name:        name,
		description: description,
		propsType:   reflect.TypeFor[P](),
		render:      func(props reflect.Value) mx.Component { return render(props.Interface().(P)) },
	}
}

// DefineData returns a component that only carries data for another one, such
// as a column of a table: it has no markup of its own and is used through a
// field of its props type P in the props of another component. See [Define]
// for P and the description. P cannot have [Field], [Rules] or [Control] fields.
func DefineData[P any](name, description string) Component {
	return Component{name: name, description: description, propsType: reflect.TypeFor[P]()}
}

// DefineAction returns an action of the application that a program can call in a
// button as @name(…), such as @AddToCart("sku-1", 2), next to the built-in
// @Set, @Reset, @ToAssistant and @OpenUrl. The fields of the struct P are its
// arguments, as in [Define]. They hold only scalars or slices of scalars.
// Pass the result to [NewLibrary] alongside the components the program uses.
//
// run does the work when the user clicks, with the request of the click and so
// with its context. The component it returns, which may be nil, is added to the
// response as it is for [HandlerOptions.OnMessage], and an error is handled the
// same way. The arguments come from the program the model wrote: run has to check
// that the user may do what they ask for. The button's label comes from the model
// too, and can promise something else.
func DefineAction[P any](name, description string, run func(r *http.Request, event Event, params P) (mx.Component, error)) Component {
	return Component{
		name:        name,
		description: description,
		propsType:   reflect.TypeFor[P](),
		run: func(r *http.Request, event Event, params reflect.Value) (mx.Component, error) {
			return run(r, event, params.Interface().(P))
		},
	}
}

// Name returns the name programs call the component by.
func (c Component) Name() string { return c.name }

// holdsComponents reports whether other components can be inside of c, also in
// the props of a data component it takes, such as the content of a tab.
// visited holds the components looked at already, since data can hold data of
// its own type.
func (c *Component) holdsComponents(components map[string]*Component, visited map[*Component]bool) bool {
	if visited[c] {
		return false
	}
	visited[c] = true
	return slices.ContainsFunc(c.props, func(p prop) bool {
		typ := p.typ
		for typ.kind == propList {
			typ = *typ.elem
		}
		return typ.kind == propComponent || typ.kind == propControl ||
			typ.kind == propData && components[typ.names[0]].holdsComponents(components, visited)
	})
}

// prop is one argument of a component.
type prop struct {
	name     string
	field    int
	optional bool
	typ      propType
}

type propKind int

const (
	propString propKind = iota
	propBool
	propNumber
	propNullableNumber // *float64: a number or null
	propEnum
	propScalar    // any: a string, bool or number
	propComponent // mx.Component: any renderable component
	propData      // the props struct of a component
	propList
	propAction  // Action
	propField   // Field
	propRules   // Rules
	propControl // Control: a component with a Field
	propFlags   // map[string]bool, only as the value of a propField
)

// propType is the type of a prop, derived from the Go type of its field.
type propType struct {
	kind propKind
	// names holds the values of a propEnum, or the names of the components a
	// propComponent, propData or propControl takes.
	names []string
	// elem is the element type of a propList, or the type of the value of a
	// propField.
	elem *propType
}

var (
	componentType  = reflect.TypeFor[mx.Component]()
	componentsType = reflect.TypeFor[mx.Components]()
	anyType        = reflect.TypeFor[any]()
	nullableNumber = reflect.TypeFor[*float64]()
	enumType       = reflect.TypeFor[interface{ EnumStrings() []string }]()
	actionType     = reflect.TypeFor[Action]()
	rulesType      = reflect.TypeFor[Rules]()
	controlType    = reflect.TypeFor[Control]()
	fieldType      = reflect.TypeFor[field]()
)

// componentNames are the names of the components a prop can take.
type componentNames struct {
	// renderable are the components with markup, and controls those of them
	// with a Field.
	renderable, controls []string
	// byProps holds the components by their props type.
	byProps map[reflect.Type][]string
}

// hasField reports whether a prop of c is a Field.
func (c *Component) hasField() bool {
	if c.propsType.Kind() != reflect.Struct {
		return false
	}
	for f := range c.propsType.Fields() {
		if reflect.PointerTo(f.Type).Implements(fieldType) {
			return true
		}
	}
	return false
}

// resolveProps reads the props of c from its struct type.
func (c *Component) resolveProps(names componentNames) error {
	if c.propsType.Kind() != reflect.Struct {
		return errs.Errorf("openui: props of component %s are a %s, not a struct", c.name, c.propsType)
	}
	for i := range c.propsType.NumField() {
		field := c.propsType.Field(i)
		tag, tagged := field.Tag.Lookup("openui")
		if tag == "-" || !field.IsExported() && !tagged {
			continue
		}
		where := fmt.Sprintf("field %s of the props of component %s", field.Name, c.name)
		if !field.IsExported() {
			return errs.Errorf("openui: %s is not exported", where)
		}
		name, option, hasOption := strings.Cut(tag, ",")
		if !isIdentifier(name) {
			return errs.Errorf("openui: %s needs an openui tag with a name of letters, digits and underscores, or \"-\"", where)
		}
		if hasOption && option != "optional" {
			return errs.Errorf("openui: %s has the unknown tag option %q", where, option)
		}
		if slices.ContainsFunc(c.props, func(p prop) bool { return p.name == name }) {
			return errs.Errorf("openui: %s repeats the name %q", where, name)
		}
		if !hasOption && len(c.props) > 0 && c.props[len(c.props)-1].optional {
			return errs.Errorf("openui: %s is required but follows an optional one", where)
		}
		typ, err := propTypeOf(field.Type, names)
		if err != nil {
			return errs.Errorf("openui: %s: %w", where, err)
		}
		// The language runtime finds the parts of an input by their names.
		switch {
		case typ.kind == propField && (name != "value" || !hasOption):
			return errs.Errorf("openui: %s is a Field, so its tag has to be \"value,optional\"", where)
		case typ.kind == propRules && (name != "rules" || !hasOption):
			return errs.Errorf("openui: %s is of type Rules, so its tag has to be \"rules,optional\"", where)
		case c.render == nil && c.run == nil && (typ.kind == propField || typ.kind == propRules || typ.kind == propControl):
			return errs.Errorf("openui: %s: a component without markup cannot have the type %s", where, field.Type)
		case c.run != nil && !typ.plain():
			return errs.Errorf("openui: %s: an argument of an action cannot be of type %s", where, field.Type)
		}
		c.props = append(c.props, prop{name: name, field: i, optional: hasOption, typ: typ})
	}
	isName := func(p prop) bool { return p.name == "name" && p.typ.kind == propString && !p.optional }
	if c.hasField() && !slices.ContainsFunc(c.props, isName) {
		return errs.Errorf("openui: component %s has a Field and needs a required string field with the tag \"name\"", c.name)
	}
	return nil
}

func propTypeOf(t reflect.Type, names componentNames) (propType, error) {
	switch {
	case t == componentType:
		return propType{kind: propComponent, names: names.renderable}, nil
	case t == actionType:
		return propType{kind: propAction}, nil
	case t == rulesType:
		return propType{kind: propRules}, nil
	case t == controlType:
		if len(names.controls) == 0 {
			return propType{}, errs.New("no component of the library has a Field")
		}
		return propType{kind: propControl, names: names.controls}, nil
	case reflect.PointerTo(t).Implements(fieldType):
		kind := reflect.New(t).Interface().(field).valueKind()
		return propType{kind: propField, elem: &propType{kind: kind}}, nil
	case t == anyType:
		return propType{kind: propScalar}, nil
	case t == nullableNumber:
		return propType{kind: propNullableNumber}, nil
	case t.Kind() == reflect.String && t.Implements(enumType):
		names := reflect.Zero(t).Interface().(interface{ EnumStrings() []string }).EnumStrings()
		if len(names) == 0 {
			return propType{}, errs.Errorf("enum type %s has no values", t)
		}
		return propType{kind: propEnum, names: names}, nil
	case t.Kind() == reflect.String:
		return propType{kind: propString}, nil
	case t.Kind() == reflect.Bool:
		return propType{kind: propBool}, nil
	case t.Kind() == reflect.Float64:
		return propType{kind: propNumber}, nil
	case t.Kind() == reflect.Slice && t.Elem() == componentType && t != componentsType:
		// Passed on as a child it would show up as text, see mx.AsComponent.
		return propType{}, errs.Errorf("type %s does not render as a child, use mx.Components", t)
	case t.Kind() == reflect.Slice:
		elem, err := propTypeOf(t.Elem(), names)
		switch elem.kind {
		case propAction, propField, propRules, propControl:
			return propType{}, errs.Errorf("a list cannot hold the type %s", t.Elem())
		}
		return propType{kind: propList, elem: &elem}, err
	case t.Kind() == reflect.Struct:
		switch names := names.byProps[t]; len(names) {
		case 0:
			return propType{}, errs.Errorf("%s is not the props type of a component of the library", t)
		case 1:
			return propType{kind: propData, names: names}, nil
		default:
			return propType{}, errs.Errorf("%s is the props type of several components: %s", t, strings.Join(names, ", "))
		}
	}
	return propType{}, errs.Errorf("type %s is not supported", t)
}

// nullable reports whether null is a value of the type.
func (t propType) nullable() bool {
	return t.kind == propScalar || t.kind == propNullableNumber
}

// plain reports whether a value of the type is data without components,
// bindings or actions.
func (t propType) plain() bool {
	switch t.kind {
	case propList:
		return t.elem.plain()
	case propComponent, propData, propAction, propField, propRules, propControl:
		return false
	}
	return true
}

// schema returns the JSON Schema of the type, which programs are checked
// against.
func (t propType) schema() *oui.Map {
	switch t.kind {
	case propBool:
		return object("type", oui.String("boolean"))
	case propNumber:
		return object("type", oui.String("number"))
	case propNullableNumber:
		return object("anyOf", oui.List{
			object("type", oui.String("number")),
			object("type", oui.String("null")),
		})
	case propEnum:
		values := make(oui.List, len(t.names))
		for i, name := range t.names {
			values[i] = oui.String(name)
		}
		return object("type", oui.String("string"), "enum", values)
	case propScalar:
		return object("anyOf", oui.List{
			object("type", oui.String("string")),
			object("type", oui.String("number")),
			object("type", oui.String("boolean")),
			object("type", oui.String("null")),
		})
	case propAction:
		return componentRef("ActionExpression")
	case propField:
		return t.elem.schema()
	case propFlags:
		return object("type", oui.String("object"))
	case propRules:
		properties := oui.NewMap(len(ruleTypes))
		for _, rule := range ruleTypes {
			properties.Set(rule.name, object("type", oui.String(rule.typ)))
		}
		return object("type", oui.String("object"), "properties", properties)
	case propComponent, propData, propControl:
		refs := make(oui.List, len(t.names))
		for i, name := range t.names {
			refs[i] = componentRef(name)
		}
		if len(refs) == 1 {
			return refs[0].(*oui.Map)
		}
		return object("anyOf", refs)
	case propList:
		return object("type", oui.String("array"), "items", t.elem.schema())
	}
	return object("type", oui.String("string"))
}

// signature returns the type as the system prompt writes it (section 5.1 of
// the OpenUI prompt specification).
func (t propType) signature() string {
	switch t.kind {
	case propBool:
		return "boolean"
	case propNumber:
		return "number"
	case propNullableNumber:
		return "number | null"
	case propEnum:
		quoted := make([]string, len(t.names))
		for i, name := range t.names {
			quoted[i] = fmt.Sprintf("%q", name)
		}
		return strings.Join(quoted, " | ")
	case propScalar:
		return "string | number | boolean | null"
	case propComponent, propData, propControl:
		return strings.Join(t.names, " | ")
	case propAction:
		return "ActionExpression"
	case propField:
		// The language runtime reads from this which props bind a variable.
		return "$binding<" + t.elem.signature() + ">"
	case propFlags:
		return "Record<string, boolean>"
	case propRules:
		rules := make([]string, len(ruleTypes))
		for i, rule := range ruleTypes {
			rules[i] = rule.name + "?: " + rule.typ
		}
		return "{" + strings.Join(rules, ", ") + "}"
	case propList:
		elem := t.elem.signature()
		if strings.Contains(elem, " | ") && t.elem.kind != propList {
			elem = "(" + elem + ")"
		}
		return elem + "[]"
	}
	return "string"
}

// signature returns the line that shows the model how to call the component.
func (c *Component) signature() string {
	args := make([]string, len(c.props))
	for i, p := range c.props {
		mark := ""
		if p.optional {
			mark = "?"
		}
		args[i] = p.name + mark + ": " + p.typ.signature()
	}
	return c.name + "(" + strings.Join(args, ", ") + ")"
}

func componentRef(name string) *oui.Map {
	return object("$ref", oui.String("#/$defs/"+name))
}

// object returns a JSON object of alternating keys and values, in that order.
func object(keysValues ...any) *oui.Map {
	m := oui.NewMap(len(keysValues) / 2)
	for i := 0; i < len(keysValues); i += 2 {
		m.Set(keysValues[i].(string), keysValues[i+1].(oui.Value))
	}
	return m
}

// isIdentifier reports whether s is a name of OpenUI Lang.
func isIdentifier(s string) bool {
	for i, r := range s {
		letter := r == '_' || 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z'
		if !letter && (i == 0 || r < '0' || r > '9') {
			return false
		}
	}
	return s != ""
}
