package openui

import (
	"context"
	"net/url"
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
	// interactive reports whether a component has an Action or a Field.
	interactive bool
	allowURL    func(ctx context.Context, u *url.URL) bool
}

// NewLibrary returns a library of components in the order the system prompt
// lists them. root names the default root component shown in the system
// prompt, usually a container. Any component made with [Define] can be the
// root. Data components and actions have no markup of their own.
//
// It returns an error for a component the language cannot call or whose props
// struct does not follow the rules of [Define].
func NewLibrary(root string, components ...Component) (*Library, error) {
	lib := &Library{components: make(map[string]*Component, len(components))}
	names := componentNames{byProps: make(map[reflect.Type][]string, len(components))}
	for i := range components {
		c := components[i] // a copy, so that the caller's value stays unresolved
		c.props = nil
		switch {
		case c.propsType == nil:
			return nil, errs.New("openui: component made without Define, DefineData or DefineAction")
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
		if c.run != nil {
			continue
		}
		names.byProps[c.propsType] = append(names.byProps[c.propsType], c.name)
		if c.render != nil {
			names.renderable = append(names.renderable, c.name)
			if c.hasField() {
				names.controls = append(names.controls, c.name)
			}
		}
	}
	if c := lib.components[root]; c == nil || c.render == nil {
		return nil, errs.Errorf("openui: root component %q is not a component of the library with markup", root)
	}

	// The LibrarySpec of the OpenUI prompt specification, section 2: the
	// schema checks programs, the signatures go into the system prompt.
	properties := oui.NewMap(len(components))
	defs := oui.NewMap(len(components))
	specs := oui.NewMap(len(components))
	actions := oui.NewMap(0)
	actionSpecs := oui.NewMap(0)
	for i := range components {
		c := lib.components[components[i].name]
		err := c.resolveProps(names)
		if err != nil {
			return nil, err
		}
		args := oui.NewMap(len(c.props))
		required := oui.List{}
		for _, p := range c.props {
			args.Set(p.name, p.typ.schema())
			if p.typ.kind == propAction || p.typ.kind == propField {
				lib.interactive = true
			}
			// The language runtime refuses null for a required argument,
			// whatever its type.
			if !p.optional && !p.typ.nullable() {
				required = append(required, oui.String(p.name))
			}
		}
		spec := object(
			"signature", oui.String(c.signature()),
			"description", oui.String(c.description),
		)
		if c.run != nil {
			actions.Set(c.name, object(
				"description", oui.String(c.description),
				"params", object(
					"type", oui.String("object"),
					"properties", args,
					"required", required,
				),
			))
			actionSpecs.Set(c.name, spec)
			continue
		}
		properties.Set(c.name, componentRef(c.name))
		defs.Set(c.name, object(
			"type", oui.String("object"),
			"description", oui.String(c.description),
			"properties", args,
			"required", required,
		))
		specs.Set(c.name, spec)
	}
	defs.Set("ActionExpression", object("type", oui.String("object")))
	for _, c := range lib.components {
		c.container = c.holdsComponents(lib.components, make(map[*Component]bool))
	}
	var err error
	lib.lang, err = oui.NewLibrary(object(
		"root", oui.String(root),
		"schema", object("properties", properties, "$defs", defs, "actions", actions),
		"components", specs,
		"actions", actionSpecs,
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

// These rules keep a model from imitating what the library lacks, such as a note
// that says "Buy now" in place of a button.
const (
	missingComponentRule = "When the request needs something that no component above can do, such as a form, a button, a link, a picture or a filter, say so in the interface and show what you can instead. Never imitate it or claim that it works"
	// missingInteractiveRule is the one for a library with buttons and inputs.
	missingInteractiveRule = "When the request needs something that no component and no @step above can do, such as a picture, a map, a file upload, or saving, buying and looking something up, say so in the interface and show what you can instead. Never imitate it or claim that it works. A button can hand the task to you with @ToAssistant"
)

// SystemPrompt returns the system prompt that teaches a model to answer with
// a program for the library: the rules of the language, the signature and
// description of every component, to say so when no component can do what was
// asked, and what opts adds. The same library and
// options always give the same text, so it can be cached by the model
// provider.
func (l *Library) SystemPrompt(opts PromptOptions) string {
	rule := missingComponentRule
	if l.interactive {
		rule = missingInteractiveRule
	}
	return l.lang.SystemPrompt(oui.PromptOptions{
		Preamble:        opts.Preamble,
		Examples:        opts.Examples,
		AdditionalRules: append([]string{rule}, opts.Rules...),
		Bindings:        &l.interactive,
	})
}

// WithURLs returns a copy of the library whose programs may use the URLs that
// allow accepts, such as the target of an @OpenUrl. Without it, a program can use
// none: a model that was misled by a text it read can write data of the
// conversation into a URL, and whoever gets the request reads it. So allow should
// know the hosts it accepts, and for a host with pages of strangers the paths.
//
// u is an http or https URL with a host, or the path of a page of the
// application, beginning with a slash, without one. All others are refused
// without asking allow. ctx is the context the program is rendered with.
func (l *Library) WithURLs(allow func(ctx context.Context, u *url.URL) bool) *Library {
	lib := *l
	lib.allowURL = allow
	return &lib
}

// checkURL returns raw in the form a browser may get, or false when a program
// may not use it.
func (l *Library) checkURL(ctx context.Context, raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || l.allowURL == nil || u.Opaque != "" || u.User != nil {
		return "", false
	}
	switch u.Scheme {
	case "http", "https":
		if u.Hostname() == "" {
			return "", false
		}
	case "":
		if u.Host != "" || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
			return "", false
		}
	default:
		return "", false
	}
	if !l.allowURL(ctx, u) {
		return "", false
	}
	// Written anew, so that the browser reads the URL that was checked, and
	// not, for instance, a backslash as a slash.
	return u.String(), true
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
