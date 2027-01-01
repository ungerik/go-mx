package openui

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	oui "github.com/Aniket-508/openui-go/openui-lang"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// Action is what a click on a component does, as a field of the props of a
// component made with [Define]: the steps the model wrote, such as
// Action([@Set($page, 2), @ToAssistant("Next page")]), or when it wrote none,
// sending the text of the component's argument named label to the model.
//
//	type linkButtonProps struct {
//		Label  string        `openui:"label"`
//		Action openui.Action `openui:"action,optional"`
//	}
//
//	openui.Define("LinkButton", "Button", func(p linkButtonProps) mx.Component {
//		return shadcn.Button(shadcn.ButtonLink, "", p.Action.Attribs(), p.Label)
//	})
//
// The steps stay on the server. The browser gets a token that only says which
// component was clicked, except for [Action.Link].
//
// A button inside of a form that sends something checks the rules of the form's
// inputs first. One whose argument named variant is "secondary" or "tertiary"
// does not, as in the component library of OpenUI: it is the one that cancels.
//
// The zero Action is a disabled button.
type Action struct {
	state *actionState
}

type actionState struct {
	id, label, form string
	plan            *oui.Plan
	// exact identifies what the action does, and place the component by its
	// statement, label and form. place is empty when that does not tell which
	// component it is: when another one has the same, or when it can come from a
	// repeated template, whose only button may be for another item by now.
	exact, place string
	// sends reports that the action reaches the model or the application, and
	// validates that the rules of the form are checked before.
	sends, validates bool
	enabled          bool
	link             string
}

// Attribs returns the attributes of the <button> that runs the action. It is
// disabled while the program is streaming, and in an interface without a
// [Handler].
func (a Action) Attribs() []mx.Attrib {
	if a.state == nil {
		return []mx.Attrib{html.Type("button"), html.Disabled}
	}
	attribs := []mx.Attrib{html.Type("button"), html.ID(a.state.id)}
	if !a.state.enabled {
		return append(attribs, html.Disabled)
	}
	attribs = append(attribs, html.DataAttr("mx-openui-action", a.state.token()))
	if a.state.sends {
		form := ""
		if a.state.validates {
			form = shortHash(a.state.form)
		}
		attribs = append(attribs, html.DataAttr("mx-openui-sends", form))
	}
	return attribs
}

// Link returns the URL when opening one is all the action does, so that the
// component can be a link, which works in an interface without a [Handler] too:
//
//	if href, ok := p.Action.Link(); ok {
//		return html.A(html.HRef(href), html.TargetBlank, html.Rel("noopener", "noreferrer"), p.Label)
//	}
//
// The library has allowed the URL, see [Library.WithURLs].
func (a Action) Link() (href string, ok bool) {
	if a.state == nil {
		return "", false
	}
	return a.state.link, a.state.link != ""
}

func (a *actionState) token() string { return a.exact + "-" + a.place }

// maxActionTime bounds the time a frame may take to work out what its buttons
// do. Each may evaluate an expression of its own, and a short program can have
// thousands of them.
const maxActionTime = time.Second

// maxEventActions bounds what one click sends to the model and the application.
// Every step can be a call of the model.
const maxEventActions = 10

// action returns the action of a component for the value v of its argument p.
func (r *renderer) action(p prop, v oui.Value) (Action, error) {
	plan, isPlan := v.(*oui.Plan)
	if v != nil && !isPlan {
		return Action{}, errType
	}
	e := r.owner
	s := &actionState{id: r.id("action", r.current.key), label: textProp(e, "label"), form: r.form, plan: plan}
	if r.streaming || isPlan && plan.Len() == 0 {
		return Action{s}, nil
	}
	start := time.Now()
	actions := r.runtime.Actions(plan)
	r.actionTime += time.Since(start)
	if r.actionTime > maxActionTime {
		return Action{}, errFrameTooLarge
	}
	steps := make(oui.List, len(actions))
	events := 0
	s.sends = plan == nil
	for i, action := range actions {
		switch action.Name {
		case "Set", "Reset":
		case "OpenUrl":
			events++
			raw, _ := scalarText(action.Args[0])
			href, ok := r.lib.checkURL(r.ctx, raw)
			if !ok {
				r.report(Problem{
					Code:      "not-allowed",
					Statement: e.Statement,
					Component: e.Name,
					Path:      "/" + p.name,
					Message:   fmt.Sprintf("the URL %q may not be opened, so the button is disabled", shorten(raw, 200)),
					Hint:      "Use @OpenUrl only with a URL the instructions name",
				})
				return Action{s}, nil
			}
			if len(actions) == 1 {
				s.link = href
			}
		case "Run":
			name, _ := action.Args[0].(oui.String)
			s.sends = s.sends || r.mutations[string(name)]
		default: // ToAssistant, or an action of the application
			events++
			s.sends = true
		}
		steps[i] = oui.List{oui.String(action.Name), action.Args}
	}
	if events > maxEventActions {
		r.report(Problem{
			Code:      "too-large",
			Statement: e.Statement,
			Component: e.Name,
			Path:      "/" + p.name,
			Message:   fmt.Sprintf("the button sends or opens %d things at once, and at most %d are allowed, so it is disabled", events, maxEventActions),
			Hint:      "Send one message that says everything",
		})
		return Action{s}, nil
	}
	if !r.interactive {
		return Action{s}, nil
	}
	variant := buttonVariant(textProp(e, "variant"))
	s.validates = s.sends && s.form != "" && variant != buttonSecondary && variant != buttonTertiary
	s.enabled = true
	// The salt keeps the user from finding out by trial what an action does.
	s.exact = shortHash(r.salt, "exact", s.label, s.form, strconv.FormatBool(s.validates), strconv.FormatBool(plan == nil), string(oui.MarshalJSON(steps)))
	// A component of a repeated template has no statement and is not fixed.
	if at := placeOf(e); r.places[at] == 1 && (e.Statement != "" || !r.repeats || r.fixed[at] == 1) {
		s.place = shortHash(r.salt, "place", e.Statement, e.Name, s.label, s.form)
	}
	r.actions = append(r.actions, s)
	return Action{s}, nil
}

// place is what tells a component from the others for the user: a button is
// known by its label.
type place struct{ statement, component, label string }

func placeOf(e *oui.Element) place {
	return place{e.Statement, e.Name, textProp(e, "label")}
}

// countPlaces counts the components of each place in v.
func countPlaces(v oui.Value, counts map[place]int) {
	switch v := v.(type) {
	case oui.List:
		for _, item := range v {
			countPlaces(item, counts)
		}
	case *oui.Map:
		for _, item := range v.All() {
			countPlaces(item, counts)
		}
	case *oui.Element:
		counts[placeOf(v)]++
		for _, item := range v.Props.All() {
			countPlaces(item, counts)
		}
	}
}

// id returns an id for an element of the current component, which key tells from
// the others. It is the same in every frame, which is what keeps the focus on
// the element.
func (r *renderer) id(kind, key string) string {
	key = kind + "/" + key
	r.ids[key]++
	return "ou-" + shortHash(r.answerID, key, strconv.Itoa(r.ids[key]))
}

// shortHash returns a hash of parts that can be part of an id.
func shortHash(parts ...string) string {
	h := sha256.New()
	for _, part := range parts {
		fmt.Fprintf(h, "%d:%s", len(part), part)
	}
	return hex.EncodeToString(h.Sum(nil)[:8])
}

// shorten cuts text to at most n runes.
func shorten(text string, n int) string {
	runes := []rune(text)
	if len(runes) <= n {
		return text
	}
	return string(runes[:n]) + "…"
}
