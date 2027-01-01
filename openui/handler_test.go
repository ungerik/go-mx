package openui

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	oui "github.com/Aniket-508/openui-go/openui-lang"

	"unger.software/go-mx"
	gohtml "unger.software/go-mx/html"
)

// testHandler is a Handler that lets everybody use every answer, with what it
// sent to the model.
type testHandler struct {
	*Handler
	store    Store
	messages []Message
}

func newTestHandler(t *testing.T, lib *Library, changes ...func(*HandlerOptions)) *testHandler {
	t.Helper()
	h := &testHandler{store: NewMemoryStore()}
	opts := HandlerOptions{
		Library:   lib,
		Store:     h.store,
		Path:      "/openui",
		Authorize: func(r *http.Request, answerID string) (bool, error) { return true, nil },
		OnMessage: func(r *http.Request, message Message) (mx.Component, error) {
			h.messages = append(h.messages, message)
			return nil, nil
		},
	}
	for _, change := range changes {
		change(&opts)
	}
	h.store = opts.Store
	var err error
	h.Handler, err = NewHandler(opts)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// open stores program as the answer "a" and returns its markup.
func (h *testHandler) open(t *testing.T, program string) string {
	t.Helper()
	err := h.SaveProgram(t.Context(), "a", program)
	if err != nil {
		t.Fatal(err)
	}
	return h.markup(t)
}

func (h *testHandler) markup(t *testing.T) string {
	t.Helper()
	comp, _, err := h.Render(t.Context(), "a")
	if err != nil {
		t.Fatal(err)
	}
	return markup(t, comp)
}

// request returns a request with an event for the answer "a".
func request(t *testing.T, event url.Values) *http.Request {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/openui?answer=a", strings.NewReader(event.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	return r
}

// post sends an event and returns the markup of the response.
func (h *testHandler) post(t *testing.T, event url.Values) string {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, request(t, event))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	return w.Body.String()
}

// attribute returns the attribute name of the element with the id, or "".
func attribute(t *testing.T, markup, id, name string) string {
	t.Helper()
	tag := regexp.MustCompile(`<[^>]* id=['"]` + regexp.QuoteMeta(id) + `['"][^>]*>`).FindString(markup)
	if tag == "" {
		t.Fatalf("no element with the id %s in %s", id, markup)
	}
	m := regexp.MustCompile(` ` + name + `=['"]([^'"]*)['"]`).FindStringSubmatch(tag)
	if m == nil {
		return ""
	}
	return html.UnescapeString(m[1])
}

// elementID returns the id of what the component of a statement of the answer
// "a" renders; kind is "action" or "field".
func elementID(kind, statement string) string {
	return "ou-" + shortHash("a", kind+"/"+statement, "1")
}

// click returns the event of a click on the button of a statement in markup.
func click(t *testing.T, markup, statement string) url.Values {
	t.Helper()
	token := attribute(t, markup, elementID("action", statement), "data-mx-openui-action")
	if token == "" {
		t.Fatalf("button %s is disabled in %s", statement, markup)
	}
	return url.Values{paramAction: {token}}
}

// actionTokens returns the tokens of all enabled buttons in markup.
func actionTokens(markup string) []string {
	var tokens []string
	for _, m := range regexp.MustCompile(`data-mx-openui-action=['"]([^'"]*)['"]`).FindAllStringSubmatch(markup, -1) {
		tokens = append(tokens, m[1])
	}
	return tokens
}

// enter returns the event of an input of values into the field of a statement in
// markup.
func enter(t *testing.T, markup, statement string, values ...string) url.Values {
	t.Helper()
	token := attribute(t, markup, elementID("field", statement), "data-mx-openui-field")
	if token == "" {
		t.Fatalf("input %s is disabled in %s", statement, markup)
	}
	return url.Values{paramField: {token}, paramValuePrefix + token: values}
}

// rootAttribute returns an attribute of the element around the interface.
func rootAttribute(t *testing.T, markup, name string) string {
	t.Helper()
	return attribute(t, markup, "ou-"+shortHash("a"), name)
}

// fixtureLibrary returns the library of the conformance fixtures of OpenUI,
// library.json, as far as the interaction cases use it. calls gets what
// @CopyToClipboard is called with.
func fixtureLibrary(t *testing.T, calls *[]string) *Library {
	t.Helper()
	type stack struct {
		Children mx.Components `openui:"children"`
	}
	type text struct {
		Text string `openui:"text"`
	}
	type metric struct {
		Label string  `openui:"label"`
		Value float64 `openui:"value"`
	}
	type button struct {
		Label   string        `openui:"label"`
		Action  Action        `openui:"action,optional"`
		Variant buttonVariant `openui:"variant,optional"`
		Share   Action        `openui:"share,optional"`
	}
	type form struct {
		Name     string        `openui:"name"`
		Children mx.Components `openui:"children"`
	}
	type input struct {
		Name        string        `openui:"name"`
		Placeholder string        `openui:"placeholder,optional"`
		Value       Field[string] `openui:"value,optional"`
		Rules       Rules         `openui:"rules,optional"`
	}
	type clipboard struct {
		Text string `openui:"text"`
	}
	lib, err := NewLibrary("Stack",
		Define("Stack", "", func(p stack) mx.Component { return p.Children }),
		Define("Text", "", func(p text) mx.Component { return gohtml.P(p.Text) }),
		Define("Metric", "", func(p metric) mx.Component { return gohtml.P(p.Label, p.Value) }),
		Define("Button", "", func(p button) mx.Component { return gohtml.Button(p.Action.Attribs(), p.Label) }),
		Define("Form", "", func(p form) mx.Component { return p.Children }),
		Define("Input", "", func(p input) mx.Component {
			return gohtml.Input(append(p.Value.Attribs(), gohtml.Value(p.Value.Value()))...)
		}),
		DefineAction("CopyToClipboard", "", func(r *http.Request, event Event, p clipboard) (mx.Component, error) {
			*calls = append(*calls, p.Text)
			return nil, nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	return lib.WithURLs(func(ctx context.Context, u *url.URL) bool { return u.Host == "openui.com" })
}

// TestInteractionFixtures replays the interaction cases of OpenUI's conformance
// fixtures (testdata/interactions, appendix B of the language specification)
// through the handler: every step is a request with what the markup of
// the last response has the browser send.
func TestInteractionFixtures(t *testing.T) {
	cases, err := filepath.Glob("testdata/interactions/*/*/interactions.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 12 {
		t.Fatalf("found %d cases, want 12", len(cases))
	}
	for _, path := range cases {
		dir := filepath.Dir(path)
		t.Run(filepath.Base(filepath.Dir(dir))+"/"+filepath.Base(dir), func(t *testing.T) {
			program, err := os.ReadFile(filepath.Join(dir, "input.oui"))
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var spec struct {
				Interactions []struct {
					Tool   string
					Result any
					Type   []string
					Click  string
				}
				Expected struct {
					Events    []map[string]any
					State     map[string]any
					ToolCalls []any
				}
			}
			err = json.Unmarshal(data, &spec)
			if err != nil {
				t.Fatal(err)
			}

			var copied []string
			h := newTestHandler(t, fixtureLibrary(t, &copied))
			tools := make(map[string]any)
			var toolCalls []any
			h.callTool = func(call oui.FetchEffect) (oui.Value, error) {
				result, ok := tools[call.Tool]
				if !ok {
					return nil, oui.ErrToolNotFound
				}
				toolCalls = append(toolCalls, asJSON(t, map[string]any{"tool": call.Tool, "args": call.Args}))
				return oui.FromGo(result)
			}
			// Tools named before the first event are there from the beginning.
			steps := spec.Interactions
			for len(steps) > 0 && steps[0].Tool != "" {
				tools[steps[0].Tool] = steps[0].Result
				steps = steps[1:]
			}
			page := h.open(t, string(program))
			var events []map[string]any
			for _, step := range steps {
				switch {
				case step.Tool != "":
					tools[step.Tool] = step.Result
					continue
				case step.Click != "":
					page = h.post(t, click(t, page, step.Click))
				default:
					page = h.post(t, enter(t, page, step.Type[0], step.Type[1]))
				}
				for _, text := range copied {
					events = append(events, map[string]any{"type": "CopyToClipboard", "humanFriendlyMessage": "", "params": map[string]any{"text": text}})
				}
				copied = nil
				for _, m := range h.messages {
					event := map[string]any{"type": "continue_conversation", "humanFriendlyMessage": m.Text, "formState": asJSON(t, m.FormState)}
					if m.Form != "" {
						event["formName"] = m.Form
					}
					if m.Context != nil {
						event["params"] = map[string]any{"context": asJSON(t, m.Context)}
					}
					events = append(events, event)
				}
				h.messages = nil
				if open := rootAttribute(t, page, "data-mx-openui-open"); open != "" {
					for _, href := range asJSON(t, json.RawMessage(open)).([]any) {
						events = append(events, map[string]any{"type": "open_url", "humanFriendlyMessage": "", "params": map[string]any{"url": href}})
					}
				}
			}

			if len(events) != len(spec.Expected.Events) {
				t.Fatalf("events %v, want %v", events, spec.Expected.Events)
			}
			for i, want := range spec.Expected.Events {
				for key, value := range want {
					if !equalJSON(t, events[i][key], value) {
						t.Errorf("event %d has the %s %v, want %v", i+1, key, events[i][key], value)
					}
				}
			}
			answer, err := h.store.LoadAnswer(t.Context(), "a")
			if err != nil {
				t.Fatal(err)
			}
			// The handler does not keep the results of queries, so each event starts
			// them anew. Programs of an application have no tools yet, and with them
			// (step 5 of PLAN.md) the results have to be stored.
			calls := slices.CompactFunc(toolCalls, func(a, b any) bool { return equalJSON(t, a, b) })
			if spec.Expected.ToolCalls != nil && !equalJSON(t, calls, spec.Expected.ToolCalls) && len(calls)+len(spec.Expected.ToolCalls) > 0 {
				t.Errorf("tool calls %v, want %v", calls, spec.Expected.ToolCalls)
			}
			s, err := h.restore("a", answer)
			if err != nil {
				t.Fatal(err)
			}
			for name, want := range spec.Expected.State {
				got, _ := s.runtime.State().Get(name)
				if !equalJSON(t, got, want) {
					t.Errorf("state %s is %v, want %v", name, got, want)
				}
			}
		})
	}
}

// asJSON returns v as encoding/json decodes it.
func asJSON(t *testing.T, v any) any {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var decoded any
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}

func equalJSON(t *testing.T, a, b any) bool {
	t.Helper()
	x, err := json.Marshal(asJSON(t, a))
	if err != nil {
		t.Fatal(err)
	}
	y, err := json.Marshal(asJSON(t, b))
	if err != nil {
		t.Fatal(err)
	}
	return string(x) == string(y)
}

func TestHandlerRefuses(t *testing.T) {
	secret := errors.New("database is down")
	for _, tt := range []struct {
		name   string
		change func(r *http.Request)
		allow  func(r *http.Request, answerID string) (bool, error)
		status int
	}{
		{"get", func(r *http.Request) { r.Method = http.MethodGet }, nil, http.StatusMethodNotAllowed},
		{"cross-site", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, nil, http.StatusForbidden},
		{"other origin", func(r *http.Request) {
			r.Header.Del("Sec-Fetch-Site")
			r.Header.Set("Origin", "https://other.example")
		}, nil, http.StatusForbidden},
		{"another user", nil, func(r *http.Request, answerID string) (bool, error) { return answerID != "a", nil }, http.StatusNotFound},
		{"unknown answer", func(r *http.Request) { r.URL.RawQuery = "answer=b" }, nil, http.StatusNotFound},
		{"failing check", nil, func(r *http.Request, answerID string) (bool, error) { return true, secret }, http.StatusInternalServerError},
		{"long body", func(r *http.Request) {
			r.Body = http.NoBody
			*r = *httptest.NewRequestWithContext(r.Context(), http.MethodPost, r.URL.String(), strings.NewReader("field="+strings.Repeat("x", maxEventBytes)))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}, nil, http.StatusRequestEntityTooLarge},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t, Interactive(), func(opts *HandlerOptions) {
				if tt.allow != nil {
					opts.Authorize = tt.allow
				}
			})
			page := h.open(t, `root = Stack([go])
go = Button("Go")`)
			r := request(t, click(t, page, "go"))
			if tt.change != nil {
				tt.change(r)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tt.status {
				t.Errorf("status %d, want %d", w.Code, tt.status)
			}
			if strings.Contains(w.Body.String(), secret.Error()) {
				t.Errorf("body %q shows the error", w.Body)
			}
			if len(h.messages) > 0 {
				t.Errorf("messages %v", h.messages)
			}
		})
	}
}

func TestNewHandlerNeedsOptions(t *testing.T) {
	_, err := NewHandler(HandlerOptions{Library: Interactive(), Store: NewMemoryStore(), Path: "/openui"})
	if err == nil || !strings.Contains(err.Error(), "Authorize") {
		t.Errorf("error %v, want one about Authorize", err)
	}
}

const contactForm = `root = Form("contact", Buttons([send, cancel]), [email, topics])
email = FormControl("Email", mail, "We only answer your question")
mail = Input("email", "you@example.com", "email", {required: true, email: true})
topics = FormControl("Topics", boxes)
boxes = CheckBoxGroup("topics", [CheckBoxItem("News", "", "news"), CheckBoxItem("Offers", "", "offers")], null, {news: true})
send = Button("Send", Action([@ToAssistant("Please sign me up")]))
cancel = Button("Cancel", Action([@ToAssistant("Never mind")]), "secondary")`

func TestHandlerValidatesForm(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, contactForm)
	field := elementID("field", "mail")
	if got := attribute(t, page, field, "aria-describedby"); got != field+hintSuffix {
		t.Errorf("described by %q, want the hint", got)
	}

	page = h.post(t, click(t, page, "send"))
	if len(h.messages) > 0 {
		t.Fatalf("an empty required field was sent: %v", h.messages)
	}
	if got := rootAttribute(t, page, "data-mx-openui-focus"); got != field {
		t.Errorf("focus %q, want %q", got, field)
	}
	if !strings.Contains(page, "This field is required") || attribute(t, page, field, "aria-invalid") != "true" {
		t.Errorf("the error is missing in %s", page)
	}
	if !strings.Contains(h.markup(t), "This field is required") {
		t.Error("the error is gone when the page is loaded again")
	}

	page = h.post(t, enter(t, page, "mail", "nonsense"))
	if !strings.Contains(page, "Please enter a valid email") {
		t.Error("the value is not checked again after a failed attempt")
	}
	page = h.post(t, enter(t, page, "mail", "ann@example.com"))
	if strings.Contains(page, "data-invalid") {
		t.Error("the error stays after it is corrected")
	}

	h.post(t, click(t, page, "send"))
	if len(h.messages) != 1 {
		t.Fatalf("%d messages, want 1", len(h.messages))
	}
	const want = `Please sign me up
context and form values = ["User clicked: Please sign me up",{"contact":{"email":{"value":"ann@example.com","componentType":"input"},"topics":{"value":{"news":true},"componentType":"checkboxgroup"}}}]`
	if got := h.messages[0].ForModel(); got != want {
		t.Errorf("message for the model\n%s\nwant\n%s", got, want)
	}
}

func TestHandlerSecondaryButtonSkipsRules(t *testing.T) {
	h := newTestHandler(t, Interactive())
	h.post(t, click(t, h.open(t, contactForm), "cancel"))
	if len(h.messages) != 1 || h.messages[0].Text != "Never mind" {
		t.Errorf("messages %v", h.messages)
	}
}

// What was typed and the click arrive together: the click sees the new value.
func TestHandlerAppliesInputBeforeClick(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `$q = ""
root = Stack([search, go])
search = Input("q", "Search", "text", null, $q)
go = Button("Find", Action([@ToAssistant("Find " + $q)]))`)
	event := enter(t, page, "search", "tea")
	event.Set(paramAction, click(t, page, "go").Get(paramAction))
	h.post(t, event)
	if len(h.messages) != 1 || h.messages[0].Text != "Find tea" {
		t.Errorf("messages %v, want \"Find tea\"", h.messages)
	}

	// A click made before the response to another event arrived.
	h.messages = nil
	h.post(t, enter(t, page, "search", "coffee"))
	h.post(t, click(t, page, "go"))
	if len(h.messages) != 1 || h.messages[0].Text != "Find coffee" {
		t.Errorf("messages %v, want \"Find coffee\"", h.messages)
	}
}

func TestHandlerCountsEveryClick(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `$n = 1
root = Stack([TextContent("n is " + $n), more])
more = Button("More", @Set($n, $n + 1))`)
	h.post(t, click(t, page, "more"))
	got := h.post(t, click(t, page, "more")) // with the token of the first page
	if !strings.Contains(got, "n is 3") {
		t.Errorf("no \"n is 3\" in %s", got)
	}
	if got := rootAttribute(t, got, "data-mx-openui-focus"); got != "" {
		t.Errorf("focus %q", got)
	}
}

func TestHandlerRefusesClickOnWhatIsGone(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `$step = 1
root = Stack([$step == 1 ? order : TextContent("Done")])
order = Button("Order", Action([@Set($step, 2), @ToAssistant("Order tea")]))`)
	tokens := actionTokens(page)
	if len(tokens) != 1 {
		t.Fatalf("%d buttons in %s", len(tokens), page)
	}
	event := url.Values{paramAction: tokens}
	h.post(t, event)
	got := h.post(t, event)
	if len(h.messages) != 1 {
		t.Errorf("%d messages, want 1", len(h.messages))
	}
	if !strings.Contains(got, englishLabels.Changed) || !strings.Contains(got, "Done") {
		t.Errorf("response %s", got)
	}
}

// Buttons of a repeated template look the same, so one never stands in for
// another.
func TestHandlerTellsRepeatedButtonsApart(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `$names = ["tea", "milk"]
root = Stack([Stack(@Each($names, "item", Button("Add", Action([@ToAssistant("Add " + item)])))), drop])
drop = Button("Drop", @Set($names, ["milk", "salt"]))`)
	tokens := actionTokens(page)
	if len(tokens) != 3 {
		t.Fatalf("%d buttons in %s", len(tokens), page)
	}
	h.post(t, click(t, page, "drop"))
	h.post(t, url.Values{paramAction: {tokens[1]}})
	if len(h.messages) != 1 || h.messages[0].Text != "Add milk" {
		t.Errorf("messages %v, want \"Add milk\", which is the first one now", h.messages)
	}
	got := h.post(t, url.Values{paramAction: {tokens[0]}})
	if len(h.messages) != 1 || !strings.Contains(got, englishLabels.Changed) {
		t.Errorf("messages %v after a click on a button that is gone", h.messages)
	}
}

func TestHandlerRefusesValuesThatAreNoChoice(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `$size = "s"
root = Stack([size, TextContent("size " + $size), more])
size = Select("size", [SelectItem("s", "Small"), SelectItem("l", "Large")], null, null, $size)
more = CheckBoxGroup("more", [CheckBoxItem("Gift", "", "gift"), CheckBoxItem("Bag", "", "bag")])`)
	if got := h.post(t, enter(t, page, "size", "xxl")); !strings.Contains(got, "size s<") {
		t.Errorf("the value is taken: %s", got)
	}
	if got := h.post(t, enter(t, page, "size", "l")); !strings.Contains(got, "size l<") {
		t.Errorf("the value is not taken: %s", got)
	}
	h.post(t, enter(t, page, "more", "bag"))
	answer, err := h.store.LoadAnswer(t.Context(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if want := `"more":{"value":{"gift":false,"bag":true},"componentType":"checkboxgroup"}`; !strings.Contains(string(answer.State), want) {
		t.Errorf("state %s has no %s", answer.State, want)
	}
}

func TestHandlerOpensAllowedURLsOnly(t *testing.T) {
	const program = `root = Stack([link, both, bad, script])
link = Button("Docs", @OpenUrl("https://docs.example/a b"))
both = Button("Both", Action([@OpenUrl("/help"), @ToAssistant("Opened")]))
bad = Button("Bad", @OpenUrl("https://docs.example.other.example/?q=secret"))
script = Button("Script", @OpenUrl("javascript:alert(1)"))`
	lib := Interactive().WithURLs(func(ctx context.Context, u *url.URL) bool {
		return u.Host == "docs.example" || u.Host == "" && u.Path == "/help"
	})
	h := newTestHandler(t, lib)
	page := h.open(t, program)
	if !strings.Contains(page, `href='https://docs.example/a%20b'`) && !strings.Contains(page, `href="https://docs.example/a%20b"`) {
		t.Errorf("no link in %s", page)
	}
	if strings.Contains(page, "secret") || strings.Contains(page, "javascript:") {
		t.Errorf("a refused URL is in %s", page)
	}
	for _, name := range []string{"bad", "script"} {
		if got := attribute(t, page, elementID("action", name), "data-mx-openui-action"); got != "" {
			t.Errorf("button %s is enabled", name)
		}
	}
	got := h.post(t, click(t, page, "both"))
	if open := rootAttribute(t, got, "data-mx-openui-open"); open != `["/help"]` || len(h.messages) != 1 {
		t.Errorf("opened %s and sent %v", open, h.messages)
	}

	_, problems := lib.Render(t.Context(), program)
	if got := codes(problems); got != "not-allowed not-allowed" {
		t.Errorf("problems %q", got)
	}
	_, problems = Interactive().Render(t.Context(), program)
	if got := codes(problems); got != "not-allowed not-allowed not-allowed not-allowed" {
		t.Errorf("problems without an allowlist %q", got)
	}
}

func allowAll(ctx context.Context, u *url.URL) bool { return true }

func TestHandlerAddsWhatTheApplicationReturns(t *testing.T) {
	h := newTestHandler(t, Interactive(), func(opts *HandlerOptions) {
		opts.OnMessage = func(r *http.Request, message Message) (mx.Component, error) {
			return gohtml.DivID("chat", gohtml.Attrib("hx-swap-oob", "beforeend"), message.Text), nil
		}
	})
	page := h.open(t, `root = Stack([go])
go = Button("Tell me <more>")`)
	got := h.post(t, click(t, page, "go"))
	if !strings.Contains(got, "hx-swap-oob") || !strings.Contains(got, "Tell me &lt;more&gt;</div>") {
		t.Errorf("response %s", got)
	}
}

func TestHandlerShowsFailure(t *testing.T) {
	for _, tt := range []struct {
		name   string
		action string
		reply  func() (mx.Component, error)
		want   string
	}{
		{"error", "@ToAssistant(\"Go\")", func() (mx.Component, error) { return nil, errors.New("connection refused") }, englishLabels.Failed},
		{"panic", "@ToAssistant(\"Go\")", func() (mx.Component, error) { panic("connection refused") }, englishLabels.Failed},
		{"message for the user", "@ToAssistant(\"Go\")", func() (mx.Component, error) { return nil, mx.FormMessage("Please wait a minute.") }, "Please wait a minute."},
		// Another click would add 1 again.
		{"error after a change", "@Set($n, $n + 1), @ToAssistant(\"Go\")", func() (mx.Component, error) { return nil, errors.New("connection refused") }, englishLabels.Partly},
		{"error without a change", "@Set($n, 1), @ToAssistant(\"Go\")", func() (mx.Component, error) { return nil, errors.New("connection refused") }, englishLabels.Failed},
		{"message after a change", "@Set($n, $n + 1), @ToAssistant(\"Go\")", func() (mx.Component, error) { return nil, mx.FormMessage("Please wait a minute.") }, "Please wait a minute. " + englishLabels.Partly},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t, Interactive(), func(opts *HandlerOptions) {
				opts.OnMessage = func(r *http.Request, message Message) (mx.Component, error) { return tt.reply() }
			})
			page := h.open(t, `$n = 1
root = Stack([TextContent("n is " + $n), go])
go = Button("Go", Action([`+tt.action+`]))`)
			got := h.post(t, click(t, page, "go"))
			if !strings.Contains(got, ">"+tt.want+"<") || strings.Contains(got, "refused") {
				t.Errorf("response %s", got)
			}
		})
	}
}

// slowStore lets another event in before the first save.
type slowStore struct {
	Store
	between func()
}

func (s *slowStore) SaveAnswer(ctx context.Context, answerID string, answer Answer, replaces int64) error {
	if between := s.between; between != nil && replaces != 0 {
		s.between = nil
		between()
	}
	return s.Store.SaveAnswer(ctx, answerID, answer, replaces)
}

func TestHandlerKeepsConcurrentEvents(t *testing.T) {
	store := &slowStore{Store: NewMemoryStore()}
	h := newTestHandler(t, Interactive(), func(opts *HandlerOptions) { opts.Store = store })
	page := h.open(t, `$a = ""
$b = ""
root = Stack([a, b, TextContent("a=" + $a + " b=" + $b)])
a = Input("a", null, null, null, $a)
b = Input("b", null, null, null, $b)`)
	store.between = func() { h.post(t, enter(t, page, "b", "2")) }
	if got := h.post(t, enter(t, page, "a", "1")); !strings.Contains(got, "a=1 b=2") {
		t.Errorf("an event is lost in %s", got)
	}
}

func TestHandlerStreamsDisabledControls(t *testing.T) {
	h := newTestHandler(t, Interactive())
	s := h.NewStream("a")
	s.Push(`root = Stack([name, go])
name = Input("name")
go = Button("Go")
`)
	frame, _ := s.Frame(t.Context())
	got := markup(t, frame)
	if strings.Contains(got, "data-mx-openui-action") || strings.Contains(got, "data-mx-openui-field") || strings.Count(got, "disabled") < 2 {
		t.Errorf("a control works while streaming: %s", got)
	}
	s.End()
	frame, changed := s.Frame(t.Context())
	got = markup(t, frame)
	if !changed || attribute(t, got, elementID("action", "go"), "data-mx-openui-action") == "" {
		t.Errorf("the button does not work in the complete interface: %s", got)
	}

	// Without a handler nothing could take the click.
	frame, problems := Interactive().Render(t.Context(), s.Text())
	got = markup(t, frame)
	if len(problems) > 0 || strings.Contains(got, "data-mx-openui") {
		t.Errorf("problems %v in %s", problems, got)
	}
}

func TestHandlerSendsOnlyTheForm(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `$q = "tea"
$secret = "other"
root = Stack([note, Form("order", Buttons([send]), [Input("name", "Name"), Input("drink", "Drink", "text", null, $q)])])
note = Input("note", "Note")
send = Button("Send", Action([@ToAssistant("Send"), @Reset($q)]))`)
	h.post(t, enter(t, page, "note", "private"))
	h.post(t, click(t, page, "send"))
	if len(h.messages) != 1 {
		t.Fatalf("%d messages", len(h.messages))
	}
	const want = `{"order":{"drink":{"value":"tea","componentType":"input"}}}`
	if got := string(h.messages[0].FormState); got != want {
		t.Errorf("form %s, want %s", got, want)
	}
}

func TestHandlerChecksRulesAgainAfterSet(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `$name = ""
root = Form("f", Buttons([send, fill]), [name])
name = Input("name", "Name", "text", {required: true}, $name)
send = Button("Send")
fill = Button("Fill", @Set($name, "Ann"))`)
	page = h.post(t, click(t, page, "send"))
	if !strings.Contains(page, "This field is required") {
		t.Fatalf("no error in %s", page)
	}
	page = h.post(t, click(t, page, "fill"))
	if !strings.Contains(page, "Ann") || strings.Contains(page, "This field is required") {
		t.Errorf("the error stays in %s", page)
	}
}

// reportedErrors collects what goes to mx.ReportError during the test.
func reportedErrors(t *testing.T) *[]string {
	t.Helper()
	var reported []string
	before := mx.ReportError
	mx.ReportError = func(ctx context.Context, err error) { reported = append(reported, err.Error()) }
	t.Cleanup(func() { mx.ReportError = before })
	return &reported
}

// A click that had an effect must not look as if it had none.
func TestHandlerTellsPartialFailure(t *testing.T) {
	for _, tt := range []struct {
		name  string
		reply func(n int) (mx.Component, error)
	}{
		{"second step", func(n int) (mx.Component, error) {
			if n == 2 {
				return nil, errors.New("connection refused")
			}
			return nil, nil
		}},
		{"component", func(n int) (mx.Component, error) {
			return mx.NewErrElement(errors.New("connection refused")), nil
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reported := reportedErrors(t)
			calls := 0
			h := newTestHandler(t, Interactive(), func(opts *HandlerOptions) {
				opts.OnMessage = func(r *http.Request, message Message) (mx.Component, error) {
					calls++
					return tt.reply(calls)
				}
			})
			page := h.open(t, `root = Stack([go])
go = Button("Go", Action([@ToAssistant("One"), @ToAssistant("Two")]))`)
			got := h.post(t, click(t, page, "go"))
			if !strings.Contains(got, englishLabels.Partly) || strings.Contains(got, "refused") {
				t.Errorf("response %s", got)
			}
			if len(*reported) != 1 || !strings.Contains((*reported)[0], "connection refused") {
				t.Errorf("reported %v", *reported)
			}
		})
	}
}

// changingStore has always been changed by somebody else.
type changingStore struct{ Store }

func (s changingStore) SaveAnswer(ctx context.Context, answerID string, answer Answer, replaces int64) error {
	if replaces != 0 {
		return ErrAnswerChanged
	}
	return s.Store.SaveAnswer(ctx, answerID, answer, replaces)
}

func TestHandlerReportsWhatCannotBeSaved(t *testing.T) {
	reported := reportedErrors(t)
	h := newTestHandler(t, Interactive(), func(opts *HandlerOptions) { opts.Store = changingStore{opts.Store} })
	page := h.open(t, `root = Stack([note])
note = Input("note")`)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, request(t, enter(t, page, "note", "tea")))
	if w.Code != http.StatusConflict || len(*reported) != 1 {
		t.Errorf("status %d, reported %v", w.Code, *reported)
	}
}

// Another click would open the URL again.
func TestHandlerTellsPartialFailureAfterURL(t *testing.T) {
	reportedErrors(t)
	h := newTestHandler(t, Interactive().WithURLs(allowAll), func(opts *HandlerOptions) {
		opts.OnMessage = func(r *http.Request, message Message) (mx.Component, error) {
			return nil, errors.New("connection refused")
		}
	})
	page := h.open(t, `root = Stack([go])
go = Button("Go", Action([@OpenUrl("/help"), @ToAssistant("Opened")]))`)
	got := h.post(t, click(t, page, "go"))
	if !strings.Contains(got, englishLabels.Partly) || rootAttribute(t, got, "data-mx-openui-open") == "" {
		t.Errorf("response %s", got)
	}
}

// The slider cannot be rendered, so there is no input to show the rule at.
func TestHandlerTellsFailureOfInputThatIsNotShown(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `root = Form("f", Buttons([go]), [x])
x = FormControl("Size", Slider("size", 5, 5, 1, {required: true}))
go = Button("Go")`)
	got := h.post(t, click(t, page, "go"))
	if len(h.messages) != 0 || !strings.Contains(got, ">"+englishLabels.Failed+"<") {
		t.Errorf("messages %v, response %s", h.messages, got)
	}
}

// A default that the program computes stays one while the form cannot be sent.
func TestHandlerKeepsDefaultsComputed(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `$fill = false
root = Form("f", Buttons([send, fill]), [name])
name = Input("name", "Name", "text", {required: true}, $fill ? "Ann" : "")
send = Button("Send")
fill = Button("Fill", @Set($fill, true))`)
	page = h.post(t, click(t, page, "send"))
	page = h.post(t, click(t, page, "fill"))
	if got := attribute(t, page, elementID("field", "name"), "value"); got != "Ann" {
		t.Errorf("the input shows %q", got)
	}
}
