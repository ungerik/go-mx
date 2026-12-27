package openui

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	oui "github.com/Aniket-508/openui-go/openui-lang"
	"github.com/domonda/go-errs"

	"unger.software/go-mx"
)

// Component is a component a program can call: its name, its props and how to
// render it. Make one with [Define] or [DefineData] and pass it to
// [NewLibrary].
type Component struct {
	name        string
	description string
	propsType   reflect.Type
	// render is nil for a data component.
	render func(props reflect.Value) mx.Component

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
// The description is part of the system prompt, so it should tell the model
// what the names and types do not: when to use the component, and the units or
// format of its arguments. It has to be a single line.
//
// To refuse props that have valid types but make no sense together, render
// returns an [mx.NewErrElement] with an [mx.FormMessage], whose text becomes
// the message of the [Problem]. Any other error, and a panic, is
// reported through [mx.ReportError] and described to the model only in general
// terms; while the program is streaming, only the first such error of each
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
// for P and the description.
func DefineData[P any](name, description string) Component {
	return Component{name: name, description: description, propsType: reflect.TypeFor[P]()}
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
		return typ.kind == propComponent ||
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
)

// propType is the type of a prop, derived from the Go type of its field.
type propType struct {
	kind propKind
	// names holds the values of a propEnum, or the names of the components a
	// propComponent or propData takes.
	names []string
	// elem is the element type of a propList.
	elem *propType
}

var (
	componentType  = reflect.TypeFor[mx.Component]()
	componentsType = reflect.TypeFor[mx.Components]()
	anyType        = reflect.TypeFor[any]()
	nullableNumber = reflect.TypeFor[*float64]()
	enumType       = reflect.TypeFor[interface{ EnumStrings() []string }]()
)

// resolveProps reads the props of c from its struct type. renderable are the
// names of the components with markup, byProps those of all components by
// their props type.
func (c *Component) resolveProps(renderable []string, byProps map[reflect.Type][]string) error {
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
		typ, err := propTypeOf(field.Type, renderable, byProps)
		if err != nil {
			return errs.Errorf("openui: %s: %w", where, err)
		}
		c.props = append(c.props, prop{name: name, field: i, optional: hasOption, typ: typ})
	}
	return nil
}

func propTypeOf(t reflect.Type, renderable []string, byProps map[reflect.Type][]string) (propType, error) {
	switch {
	case t == componentType:
		return propType{kind: propComponent, names: renderable}, nil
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
		elem, err := propTypeOf(t.Elem(), renderable, byProps)
		return propType{kind: propList, elem: &elem}, err
	case t.Kind() == reflect.Struct:
		switch names := byProps[t]; len(names) {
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
	case propComponent, propData:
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
	case propComponent, propData:
		return strings.Join(t.names, " | ")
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
