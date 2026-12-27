package openui

import (
	"context"
	"reflect"
	"strings"

	oui "github.com/Aniket-508/openui-go/openui-lang"
	"github.com/domonda/go-errs"

	"unger.software/go-mx"
)

// Library is the set of components a program may use. It is immutable and
// safe for concurrent use; make one with [NewLibrary] or use [Display].
type Library struct {
	components map[string]*Component
	lang       *oui.Library
}

// NewLibrary returns a library of components in the order the system prompt
// lists them. root names the default root component shown in the system
// prompt, usually a container (any component of the library can be root at
// render time).
//
// It returns an error for a component the language cannot call or whose props
// struct does not follow the rules of [Define].
func NewLibrary(root string, components ...Component) (*Library, error) {
	lib := &Library{components: make(map[string]*Component, len(components))}
	var renderable []string
	byProps := make(map[reflect.Type][]string, len(components))
	for i := range components {
		c := components[i] // a copy, so that the caller's value stays unresolved
		c.props = nil
		switch {
		case c.propsType == nil:
			return nil, errs.New("openui: component made without Define or DefineData")
		case !isIdentifier(c.name) || c.name[0] < 'A' || c.name[0] > 'Z':
			return nil, errs.Errorf("openui: component name %q is not an uppercase letter followed by letters, digits and underscores", c.name)
		case oui.IsReserved(c.name):
			return nil, errs.Errorf("openui: component name %s has a meaning of its own in OpenUI Lang", c.name)
		case lib.components[c.name] != nil:
			return nil, errs.Errorf("openui: two components are named %s", c.name)
		case strings.ContainsAny(c.description, "\r\n"):
			return nil, errs.Errorf("openui: description of component %s has more than one line", c.name)
		}
		lib.components[c.name] = &c
		byProps[c.propsType] = append(byProps[c.propsType], c.name)
		if c.render != nil {
			renderable = append(renderable, c.name)
		}
	}
	if c := lib.components[root]; c == nil || c.render == nil {
		return nil, errs.Errorf("openui: root component %q is not a component of the library with markup", root)
	}

	// The LibrarySpec of the OpenUI prompt specification, section 2: the
	// schema checks programs, the signatures go into the system prompt.
	names := oui.NewMap(len(components))
	defs := oui.NewMap(len(components))
	specs := oui.NewMap(len(components))
	for i := range components {
		c := lib.components[components[i].name]
		err := c.resolveProps(renderable, byProps)
		if err != nil {
			return nil, err
		}
		properties := oui.NewMap(len(c.props))
		required := oui.List{}
		for _, p := range c.props {
			properties.Set(p.name, p.typ.schema())
			// The language runtime refuses null for a required argument,
			// whatever its type.
			if !p.optional && !p.typ.nullable() {
				required = append(required, oui.String(p.name))
			}
		}
		names.Set(c.name, componentRef(c.name))
		defs.Set(c.name, object(
			"type", oui.String("object"),
			"description", oui.String(c.description),
			"properties", properties,
			"required", required,
		))
		specs.Set(c.name, object(
			"signature", oui.String(c.signature()),
			"description", oui.String(c.description),
		))
	}
	for _, c := range lib.components {
		c.container = c.holdsComponents(lib.components, make(map[*Component]bool))
	}
	var err error
	lib.lang, err = oui.NewLibrary(object(
		"root", oui.String(root),
		"schema", object("properties", names, "$defs", defs),
		"components", specs,
	))
	if err != nil {
		return nil, errs.Errorf("openui: %w", err)
	}
	return lib, nil
}

// PromptOptions adds to the text of [Library.SystemPrompt].
type PromptOptions struct {
	// Preamble replaces the opening paragraph, which tells the model that it
	// answers with a program and nothing else. A replacement has to say so
	// too.
	Preamble string
	// Examples are complete programs to learn from. The best ones use the
	// components in the way the application wants to see them.
	Examples []string
	// Rules are further rules, one sentence each, such as "Show amounts of
	// money in euro."
	Rules []string
}

// missingComponentRule keeps a model from imitating what the library lacks,
// such as a note that says "Buy now" in place of a button.
const missingComponentRule = "When the request needs something that no component above can do, such as a form, a button, a link, a picture or a filter, say so in the interface and show what you can instead. Never imitate it or claim that it works"

// SystemPrompt returns the system prompt that teaches a model to answer with
// a program for the library: the rules of the language, the signature and
// description of every component, to say so when no component can do what was
// asked, and what opts adds. The same library and
// options always give the same text, so it can be cached by the model
// provider.
func (l *Library) SystemPrompt(opts PromptOptions) string {
	return l.lang.SystemPrompt(oui.PromptOptions{
		Preamble:        opts.Preamble,
		Examples:        opts.Examples,
		AdditionalRules: append([]string{missingComponentRule}, opts.Rules...),
	})
}

// Render renders a complete program, such as a stored answer of a model, and
// returns its problems. The component is nil when nothing of the program can
// be rendered; [Problem.Fatal] marks the reason.
func (l *Library) Render(ctx context.Context, program string) (mx.Component, []Problem) {
	stream := l.NewStream()
	stream.Push(program)
	stream.End()
	frame, _ := stream.Frame(ctx)
	return frame, stream.Problems()
}
