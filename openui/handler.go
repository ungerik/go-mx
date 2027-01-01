package openui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	oui "github.com/Aniket-508/openui-go/openui-lang"
	"github.com/domonda/go-errs"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

const (
	// maxEventBytes bounds the request of an event, which has the values of
	// the inputs changed since the last one.
	maxEventBytes = 256 << 10
	// maxStateBytes bounds the stored state of one answer.
	maxStateBytes = 1 << 20
	// maxSaveAttempts bounds how often an event is applied again because
	// another one was faster.
	maxSaveAttempts = 5
)

// HandlerOptions are the options of [NewHandler]. All but CrossOrigin are
// required.
type HandlerOptions struct {
	// Library is the library the programs are written for, usually
	// [Interactive].
	Library *Library
	// Store keeps the answers.
	Store Store
	// Path is the path the handler is registered at, such as "/openui".
	Path string
	// Authorize reports whether the user of the request may see and use the
	// answer. Anybody can send any answerID, so it has to look up whom the
	// answer belongs to. When it returns false, the response is the same as
	// for an answer that does not exist.
	Authorize func(r *http.Request, answerID string) (bool, error)
	// OnMessage is called when a click sends a message to the model. It adds
	// [Message.ForModel] to the conversation and starts the next answer. It has
	// to return soon, since the interface waits for it: the answer itself is
	// streamed by another request.
	//
	// The component it returns, which may be nil, is added to the response for
	// htmx to put elsewhere on the page, so its elements need an hx-swap-oob
	// attribute. That is how the new message and the place for the
	// answer get into the conversation.
	//
	// The state of the answer is stored already. When OnMessage returns an
	// error, the user gets its [mx.UserMessage] or else [Labels].Failed, and can
	// click again. If the click already had an effect, such as an @Set, or the
	// returned component fails to render, [Labels].Partly warns that another
	// click may repeat the effect. Any user message appears before the warning.
	OnMessage func(r *http.Request, message Message) (mx.Component, error)
	// CrossOrigin tells which requests come from another site, and are refused.
	// Nil allows only those of the same origin.
	CrossOrigin *http.CrossOriginProtection
}

// Event is what a click sent to the application.
type Event struct {
	// AnswerID is the answer with the button.
	AnswerID string
	// Form is the name of the form around the button, or empty.
	Form string
	// FormState is a JSON object with what the user entered, as the OpenUI Lang
	// specification has it in section 6.3: {"form": {"field": {"value": …,
	// "componentType": …}}}, or outside of a form all variables and fields of the
	// answer. An input bound to a variable is among the fields of its form too,
	// with the value it had when the user clicked.
	//
	// The user can send anything here, whatever the inputs offer.
	FormState json.RawMessage
}

// Message is a message that a click sends to the model.
type Message struct {
	Event
	// Text is the message, to be shown in the conversation like one the user
	// wrote. The model wrote it, or the label of the button.
	Text string
	// Context is a JSON value that the program adds for the model, or nil.
	Context json.RawMessage
}

// ForModel returns the text of the user's turn for the model: the message, and
// below it the form and the context, as OpenUI's reference client writes them.
func (m Message) ForModel() string {
	parts := [][]byte{oui.MarshalJSON(oui.String("User clicked: " + m.Text)), m.FormState}
	if m.Context != nil {
		parts = append(parts, m.Context)
	}
	return m.Text + "\ncontext and form values = [" + string(bytes.Join(parts, []byte(","))) + "]"
}

// Handler makes the interfaces of a [Library] interactive: it stores the
// programs and what the user does to them, and takes the clicks and
// inputs of all of them at one path. Make one with [NewHandler], and add
// [Script] to the page.
//
//	http.Handle("POST /openui", handler)
//
// A button that only opens an allowed URL is a plain link. For other buttons
// the browser sends a token and any changed inputs. The handler looks up the
// action in the stored program.
type Handler struct {
	opts        HandlerOptions
	crossOrigin *http.CrossOriginProtection
	// callTool answers the queries and mutations of a program. Nil, as long as
	// the package does not offer tools, answers that there is none.
	callTool func(call oui.FetchEffect) (oui.Value, error)
}

// NewHandler returns a handler, or an error if a required option is missing.
func NewHandler(opts HandlerOptions) (*Handler, error) {
	switch {
	case opts.Library == nil:
		return nil, errs.New("openui: HandlerOptions.Library is missing")
	case opts.Store == nil:
		return nil, errs.New("openui: HandlerOptions.Store is missing")
	case !strings.HasPrefix(opts.Path, "/"):
		return nil, errs.New("openui: HandlerOptions.Path has to begin with a slash")
	case opts.Authorize == nil:
		return nil, errs.New("openui: HandlerOptions.Authorize is missing")
	case opts.OnMessage == nil:
		return nil, errs.New("openui: HandlerOptions.OnMessage is missing")
	}
	h := &Handler{opts: opts, crossOrigin: opts.CrossOrigin}
	if h.crossOrigin == nil {
		h.crossOrigin = http.NewCrossOriginProtection()
	}
	return h, nil
}

// NewStream returns a stream for a new answer of a model, whose interface
// becomes interactive once it is complete. [Stream.SendSSE] stores the answer
// under answerID; whoever renders the frames in another way has to call
// [Handler.SaveProgram] before sending the last one.
func (h *Handler) NewStream(answerID string) *Stream {
	s := h.opts.Library.NewStream()
	s.handler, s.answerID = h, answerID
	return s
}

// SaveProgram stores the complete program of an answer. It replaces an earlier
// one with the same answerID, and what the user did to it.
func (h *Handler) SaveProgram(ctx context.Context, answerID, program string) error {
	return h.opts.Store.SaveAnswer(ctx, answerID, Answer{Program: program, Version: time.Now().UnixMicro()}, 0)
}

// Render renders a stored answer the way the user left it, for a page that
// shows the conversation again, and returns the program's problems. The
// component is nil when nothing of the program can be rendered. The caller has to
// check that the user may see the answer.
func (h *Handler) Render(ctx context.Context, answerID string) (mx.Component, []Problem, error) {
	answer, err := h.opts.Store.LoadAnswer(ctx, answerID)
	if err != nil {
		return nil, nil, err
	}
	s, err := h.restore(answerID, answer)
	if err != nil {
		return nil, nil, err
	}
	frame, _ := s.Frame(ctx)
	return frame, s.Problems(), nil
}

// storedState is the JSON of [Answer].State.
type storedState struct {
	Values *oui.Map `json:"values"`
	// Failed are the forms that broke a rule when they were sent last.
	Failed []string `json:"failed,omitempty"`
}

// restore returns the stream of a stored answer.
func (h *Handler) restore(answerID string, answer Answer) (*Stream, error) {
	s := h.NewStream(answerID)
	if answer.State != nil {
		var state storedState
		err := json.Unmarshal(answer.State, &state)
		if err != nil {
			return nil, errs.Errorf("openui: state of answer %q: %w", answerID, err)
		}
		s.state, s.failed = state.Values, state.Failed
	}
	s.Push(answer.Program)
	s.End()
	return s, nil
}

// storedState returns what [Handler.restore] needs, or nil if there is nothing.
func (s *Stream) storedState() (json.RawMessage, error) {
	values, _ := s.runtime.Snapshot()
	if values.Len() == 0 && len(s.failed) == 0 {
		return nil, nil
	}
	state, err := json.Marshal(storedState{values, s.failed})
	if err != nil {
		return nil, errs.Errorf("openui: state of answer %q: %w", s.answerID, err)
	}
	return state, nil
}

// validateFailed checks the forms again that broke a rule, so that the messages
// go away one by one.
func (s *Stream) validateFailed() {
	s.failed = slices.DeleteFunc(s.failed, func(form string) bool { return len(s.runtime.Validate(form)) == 0 })
}

// Names of the form values of an event. The values of a field have its token
// as the name, after a prefix.
const (
	paramAnswer      = "answer"
	paramAction      = "action"
	paramField       = "field"
	paramValuePrefix = "value-"
)

// ServeHTTP applies an event of the browser to the stored answer and responds
// with the new interface.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if p := recover(); p != nil {
			mx.RespondNonContextError(w, r, errs.AsErrorWithDebugStack(p))
		}
	}()
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	err := h.crossOrigin.Check(r)
	if err != nil {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	answerID := r.URL.Query().Get(paramAnswer)
	allowed, err := h.opts.Authorize(r, answerID)
	if err != nil {
		mx.RespondNonContextError(w, r, err)
		return
	}
	if !allowed {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxEventBytes)
	err = r.ParseForm()
	if err != nil {
		status := http.StatusBadRequest
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			status = http.StatusRequestEntityTooLarge
		}
		http.Error(w, http.StatusText(status), status)
		return
	}
	s, result, err := h.apply(r, answerID)
	switch {
	case errors.Is(err, ErrAnswerNotFound):
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	case errors.Is(err, ErrAnswerChanged):
		mx.ReportHiddenError(r.Context(), err)
		http.Error(w, "Conflict", http.StatusConflict)
		return
	case errors.Is(err, errStateTooLarge):
		mx.ReportHiddenError(r.Context(), err)
		http.Error(w, "Request Entity Too Large", http.StatusRequestEntityTooLarge)
		return
	case err != nil:
		mx.RespondNonContextError(w, r, err)
		return
	}

	// The state is stored, so from here on a failure is a part of the response:
	// one that looks as if nothing had happened would invite a second click.
	added, partly, err := h.deliver(r, s, &result)
	if err != nil {
		labels := LabelsFromContext(r.Context())
		message, forUser := mx.UserMessage(err)
		if !forUser {
			mx.ReportHiddenError(r.Context(), err)
		}
		switch {
		case partly && forUser:
			message += " " + labels.Partly
		case partly:
			message = labels.Partly
		case !forUser:
			message = labels.Failed
		}
		result.notice = message
	}
	var markup mx.Component
	if s.markup != "" {
		markup = mx.Raw(s.markup)
	}
	response := append(mx.Components{h.root(r.Context(), answerID, markup, result)}, added...)
	mx.ComponentHTTPHandler(response, mx.DefaultWriterFactory, http.Header{"Content-Type": {mx.ContentTypeHTML}})(w, r)
}

// errStateTooLarge is a sentinel.
var errStateTooLarge = errs.New("openui: state of the answer is too large")

// apply applies the event in r.PostForm to the stored answer.
func (h *Handler) apply(r *http.Request, answerID string) (*Stream, rootState, error) {
	ctx := r.Context()
	for attempt := 1; ; attempt++ {
		answer, err := h.opts.Store.LoadAnswer(ctx, answerID)
		if err != nil {
			return nil, rootState{}, err
		}
		s, err := h.restore(answerID, answer)
		if err != nil {
			return nil, rootState{}, err
		}
		result := s.act(ctx, r.PostForm)
		state, err := s.storedState()
		if err != nil {
			return nil, rootState{}, err
		}
		if bytes.Equal(state, answer.State) {
			return s, result, nil
		}
		if len(state) > maxStateBytes {
			return nil, rootState{}, errStateTooLarge
		}
		changed := Answer{Program: answer.Program, State: state, Version: answer.Version + 1}
		err = h.opts.Store.SaveAnswer(ctx, answerID, changed, answer.Version)
		if errors.Is(err, ErrAnswerChanged) && attempt < maxSaveAttempts {
			continue
		}
		return s, result, err
	}
}

// act applies an event to the interface: first what was entered, and then the
// click. s.events has what it sends, and s.markup the new interface.
func (s *Stream) act(ctx context.Context, event url.Values) rootState {
	s.Frame(ctx)
	// The button the user saw may look different with what they entered, or be
	// gone, and is the one they meant all the same.
	token := event.Get(paramAction)
	clicked := s.findAction(token)
	entered := false
	for _, fieldToken := range event[paramField] {
		i := slices.IndexFunc(s.fields, func(f *fieldState) bool { return f.token == fieldToken })
		if i < 0 {
			continue // shown no longer
		}
		f := s.fields[i]
		value, ok := f.parse(event[paramValuePrefix+fieldToken])
		if !ok {
			continue
		}
		entered = true
		if f.binding != "" {
			s.run(s.runtime.SetState(f.binding, value))
		} else {
			s.run(s.runtime.SetField(f.form, f.component, f.name, value))
		}
	}
	if entered {
		s.validateFailed()
		s.Frame(ctx)
	}
	var result rootState
	if token != "" {
		if clicked != nil {
			if now := s.findAction(clicked.token()); now != nil {
				clicked = now
			}
		}
		if clicked == nil {
			result.notice = LabelsFromContext(ctx).Changed
		} else {
			result.focus, result.changed = s.click(ctx, clicked)
			if result.focus == "" && clicked.validates && slices.Contains(s.failed, clicked.form) {
				// The input that breaks a rule could not be rendered, so nothing
				// else tells the user why the form was not sent.
				result.notice = LabelsFromContext(ctx).Failed
			}
		}
		s.Frame(ctx)
	}
	return result
}

// findAction returns the action of the current frame with the token: the one
// that does the same, wherever it is now, or else the one at the same place. A
// button whose action depends on a variable, such as one that adds 1, does
// something else after every click.
func (s *Stream) findAction(token string) *actionState {
	exact, place, _ := strings.Cut(token, "-")
	var found *actionState
	for _, a := range s.actions {
		switch {
		case a.exact == exact && a.place == place:
			return a
		case a.exact == exact && (found == nil || found.exact != exact):
			found = a
		case place != "" && a.place == place && found == nil:
			found = a
		}
	}
	return found
}

// click runs the action a, and reports whether that changed the state of the
// answer. When the form around it breaks a rule, it returns the id of the first
// input that does instead.
func (s *Stream) click(ctx context.Context, a *actionState) (focus string, changed bool) {
	if a.sends && s.keepShown(a.form) {
		// The action can depend on a value that was replaced.
		s.Frame(ctx)
		if now := s.findAction(a.token()); now != nil {
			a = now
		}
	}
	if a.validates {
		broken := s.runtime.Validate(a.form)
		s.failed = slices.DeleteFunc(s.failed, func(form string) bool { return form == a.form })
		if len(broken) > 0 {
			s.failed = append(s.failed, a.form)
			s.stale = true
			for _, f := range s.fields {
				if f.form == a.form && f.name == broken[0] {
					return f.id, false
				}
			}
			return "", false
		}
	}
	if a.sends {
		s.keepDefaults(a.form)
	}
	state := oui.MarshalJSON(s.runtime.State())
	bound := s.boundFields(a.form)
	before := len(s.events)
	s.run(s.runtime.Act(a.label, a.form, a.plan))
	for i := before; i < len(s.events); i++ {
		s.events[i].FormState = formState(s.events[i], bound)
	}
	s.validateFailed()
	return "", !bytes.Equal(state, oui.MarshalJSON(s.runtime.State()))
}

// keepShown replaces the values that the inputs of a form have but cannot show,
// so that the rules check what the user sees. It reports whether there was one.
func (s *Stream) keepShown(form string) (replaced bool) {
	inputs := make(map[string]int) // of each variable
	for _, f := range s.fields {
		inputs[f.binding]++
	}
	for _, f := range s.fields {
		switch {
		case f.form != form || f.shown == nil:
		case f.binding == "":
			s.run(s.runtime.SetField(f.form, f.component, f.name, f.shown))
			replaced = true
		case inputs[f.binding] == 1 && f.kind != propFlags:
			// Another input may show the value, and options without a checkbox
			// can have a use elsewhere in the program.
			s.run(s.runtime.SetState(f.binding, f.shown))
			replaced = true
		}
	}
	return replaced
}

// keepDefaults stores the values that the inputs of a form show without the user
// having changed them, which are missing from what is sent otherwise.
func (s *Stream) keepDefaults(form string) {
	for _, f := range s.fields {
		if f.form == form && f.binding == "" && f.initial != nil && s.runtime.Field(f.form, f.name) == nil {
			s.run(s.runtime.SetField(f.form, f.component, f.name, f.initial))
		}
	}
}

// boundFields returns the inputs of a form that keep their value in a variable,
// as they are now, in the shape of [Event].FormState.
func (s *Stream) boundFields(form string) *oui.Map {
	fields := oui.NewMap(0)
	if form == "" {
		return fields // the variables themselves are sent
	}
	for _, f := range s.fields {
		if f.form == form && f.binding != "" {
			value := f.shown
			if value == nil {
				value = s.runtime.Field("", f.binding)
			}
			field := oui.NewMap(2)
			field.Set("value", value)
			field.Set("componentType", oui.String(f.component))
			fields.Set(f.name, field)
		}
	}
	return fields
}

// formState returns what an event says about the form around the button: its
// inputs, with the bound ones. For a form without any other input that has a
// value, the language runtime gives all variables and inputs of the answer.
func formState(e oui.Event, bound *oui.Map) oui.Value {
	if e.FormName == "" {
		return e.FormState
	}
	fields := oui.NewMap(bound.Len())
	if state, ok := e.FormState.(*oui.Map); ok {
		if data, ok := state.Get(e.FormName); ok {
			if data, ok := data.(*oui.Map); ok {
				fields = data.Clone()
			}
		}
	}
	for name, field := range bound.All() {
		fields.Set(name, field)
	}
	form := oui.NewMap(1)
	form.Set(e.FormName, fields)
	return form
}

// deliver hands the events of a click to the application, in order, until one
// fails. It returns what the application adds to the response, and with an error
// whether the application has carried out something nevertheless.
func (h *Handler) deliver(r *http.Request, s *Stream, result *rootState) (added mx.Components, partly bool, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = errs.AsErrorWithDebugStack(p)
		}
	}()
	partly = result.changed
	for _, e := range s.events {
		event := Event{AnswerID: s.answerID, Form: e.FormName, FormState: oui.MarshalJSON(e.FormState)}
		var comp mx.Component
		switch e.Type {
		case "open_url":
			raw, _ := e.Params.Get("url")
			text, _ := scalarText(raw)
			if href, ok := h.opts.Library.checkURL(r.Context(), text); ok {
				result.open = append(result.open, href)
				partly = true
			}
			continue
		case "continue_conversation":
			message := Message{Event: event, Text: e.HumanFriendlyMessage}
			if value, ok := e.Params.Get("context"); ok {
				message.Context = oui.MarshalJSON(value)
			}
			comp, err = h.opts.OnMessage(r, message)
		default:
			comp, err = h.runAction(r, event, e)
		}
		if err != nil {
			return added, partly, err
		}
		partly = true
		if comp == nil {
			continue
		}
		var markup bytes.Buffer
		err = comp.Render(r.Context(), mx.DefaultWriterFactory.NewWriter(&markup))
		if err != nil {
			return added, partly, err
		}
		added = append(added, mx.Raw(markup.String()))
	}
	return added, false, nil
}

// runAction runs an action made with DefineAction.
func (h *Handler) runAction(r *http.Request, event Event, e oui.Event) (mx.Component, error) {
	c := h.opts.Library.components[e.Type]
	if c == nil || c.run == nil {
		return nil, errs.Errorf("openui: unknown action %q", e.Type)
	}
	params, err := h.opts.Library.decodeParams(r.Context(), c, e.Params)
	if err != nil {
		return nil, errs.Errorf("openui: action %s of answer %q: %w", c.name, event.AnswerID, err)
	}
	return c.run(r, event, params)
}

// rootState is what a response says besides the interface.
type rootState struct {
	// notice is a text for the user.
	notice string
	// focus is the id of the input that gets the focus.
	focus string
	// open holds the URLs to open.
	open []string
	// changed reports that the click changed the state of the answer.
	changed bool
}

// root returns the element around an interface. It has the same id in every
// frame, and what the script needs.
func (h *Handler) root(ctx context.Context, answerID string, markup mx.Component, state rootState) mx.Component {
	labels := LabelsFromContext(ctx)
	attribs := []mx.Attrib{
		html.ID("ou-" + shortHash(answerID)),
		html.Attrib("hx-ext", extensionName),
		html.DataAttr("mx-openui", h.opts.Path+"?"+url.Values{paramAnswer: {answerID}}.Encode()),
		html.DataAttr("mx-openui-failed", labels.Failed),
	}
	if state.focus != "" {
		attribs = append(attribs, html.DataAttr("mx-openui-focus", state.focus))
	}
	if len(state.open) > 0 {
		urls := make(oui.List, len(state.open))
		for i, href := range state.open {
			urls[i] = oui.String(href)
		}
		attribs = append(attribs, html.DataAttr("mx-openui-open", string(oui.MarshalJSON(urls))))
	}
	return html.Div(attribs,
		markup,
		// Always there, so that screen readers announce what changes in it.
		html.Div(
			html.Role("status"),
			html.DataAttr("mx-openui-status", ""),
			html.Class("text-sm text-muted-foreground not-empty:mt-2"),
			state.notice,
		),
	)
}
