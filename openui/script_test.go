package openui

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/hx"
	"unger.software/go-mx/internal/headless"
)

// testdata/js holds the scripts the page loads from the CDN, so that the test
// needs no network. They have to be the same versions.
func TestScriptsOfTestAreThoseOfCDN(t *testing.T) {
	for file, script := range map[string]*mx.Element{
		"htmx.min.js":      hx.ScriptFromCDN,
		"sse.min.js":       hx.ScriptSSEFromCDN,
		"idiomorph.min.js": hx.ScriptIdiomorphFromCDN,
	} {
		data, err := os.ReadFile("testdata/js/" + file)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha512.Sum384(data)
		if want := "sha384-" + base64.StdEncoding.EncodeToString(sum[:]); !strings.Contains(markup(t, script), want) {
			t.Errorf("testdata/js/%s has the hash %s, which is not that of hx", file, want)
		}
	}
}

// testPage is a page with an interface whose script runs in headless Chrome.
// test is the body of an async function that returns an object, which run
// decodes; it can use root, $ for an element of the interface by its text or
// name, wait, until and type.
type testPage struct {
	program string
	test    string
	change  func(*HandlerOptions)
	wrap    func(next http.Handler) http.Handler
	// form puts the interface into a <form> of the page with inputs of its own.
	form bool
	// stream sends the program as events instead of showing the stored one.
	stream bool
}

const testFunctions = /*js*/ `
const wait = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
const until = async (what, check) => {
  for (let i = 0; i < 200; i++) {
    if (check()) return;
    await wait(20);
  }
  throw new Error('timeout: ' + what);
};
const button = (label) => Array.from(document.querySelectorAll('button')).find((b) => b.textContent === label);
const input = (placeholder) => document.querySelector('[placeholder="' + placeholder + '"]');
const text = () => document.querySelector('[data-mx-openui]')?.textContent ?? '';
const type = (field, value) => {
  field.focus();
  field.value = value;
  field.dispatchEvent(new InputEvent('input', { bubbles: true }));
};
const blur = (field) => {
  field.dispatchEvent(new Event('change', { bubbles: true }));
  field.blur();
};
`

// browsers bounds how many run at the same time.
var browsers = make(chan struct{}, 4)

func (p testPage) run(t *testing.T, result any) *testHandler {
	t.Helper()
	chrome := headless.Chrome(t)
	t.Parallel()
	browsers <- struct{}{}
	defer func() { <-browsers }()
	h := newTestHandler(t, Interactive(), func(opts *HandlerOptions) {
		onMessage := opts.OnMessage
		var mu sync.Mutex
		opts.OnMessage = func(r *http.Request, message Message) (mx.Component, error) {
			mu.Lock()
			defer mu.Unlock()
			return onMessage(r, message)
		}
		if p.change != nil {
			p.change(opts)
		}
	})
	err := h.SaveProgram(t.Context(), "a", p.program)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /js/", http.StripPrefix("/js/", http.FileServer(http.Dir("testdata/js"))))
	var events http.Handler = h
	if p.wrap != nil {
		events = p.wrap(events)
	}
	mux.Handle("/openui", events)
	mux.HandleFunc("GET /stream", func(w http.ResponseWriter, r *http.Request) {
		response, err := mx.NewSSEResponse(w, mx.DefaultWriterFactory)
		if err != nil {
			t.Error(err)
			return
		}
		s := h.NewStream("a")
		s.FrameInterval = -1
		err = s.SendSSE(r.Context(), response, "frame", func(yield func(string, error) bool) {
			for line := range strings.Lines(p.program) {
				if !yield(line, nil) {
					return
				}
				time.Sleep(30 * time.Millisecond)
			}
		})
		if err != nil {
			t.Error(err)
			return
		}
		err = response.Send(r.Context(), "done", mx.Text("done"))
		if err != nil {
			t.Error(err)
		}
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var content mx.Component
		if p.stream {
			content = html.Div(hx.Ext("sse"), hx.SSEConnect("/stream"), hx.SSEClose("done"), html.Div(SwapFrames("frame")))
		} else {
			var err error
			content, _, err = h.Render(r.Context(), "a")
			if err != nil {
				t.Error(err)
			}
		}
		if p.form {
			content = html.Form(html.ID("page"),
				html.Input(html.Name("action"), html.Value("page")),
				html.Input(html.Name("secret"), html.Value("page")),
				html.Input(html.Name("field"), html.Value("page")),
				html.Input(html.Type("hidden"), html.Name("csrf"), html.Value("token")),
				content,
			)
		}
		doc := &html.Document{
			Title: "test",
			HeadCustom: mx.Components{
				html.ScriptSrc("/js/htmx.min.js"),
				html.ScriptSrc("/js/sse.min.js"),
				html.ScriptSrc("/js/idiomorph.min.js"),
				Script(),
			},
			BodyChildren: mx.Components{
				content,
				html.DivID("chat"),
				html.Pre(html.ID("result")),
				html.ScriptJS(testFunctions + /*js*/ `
(async () => {
  let result;
  try { result = await (async () => {` + p.test + `})(); } catch (e) { result = { error: String(e) + ' ' + text() }; }
  document.getElementById('result').textContent = JSON.stringify(result);
})();`),
			},
		}
		mx.ComponentHTTPHandler(doc, mx.DefaultWriterFactory, nil)(w, r)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	dom, err := headless.DumpDOM(ctx, chrome, server.URL+"/", 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := headless.Result(dom)
	if !ok || got == "" {
		t.Fatalf("no result in %s", dom)
	}
	var failed struct{ Error string }
	err = json.Unmarshal([]byte(got), &failed)
	if err != nil {
		t.Fatalf("%v in %s", err, got)
	}
	if failed.Error != "" {
		t.Fatal(failed.Error)
	}
	err = json.Unmarshal([]byte(got), result)
	if err != nil {
		t.Fatalf("%v in %s", err, got)
	}
	return h
}

const searchProgram = `$q = ""
root = Stack([search, TextContent("query: " + $q), note, go])
search = Input("q", "Search", "text", null, $q)
note = Input("note", "Note")
go = Button("Find", Action([@ToAssistant("Find " + $q)]))`

func TestScriptKeepsFocusAndCursor(t *testing.T) {
	var got struct {
		Same, Focused bool
		Start         int
		Note          string
	}
	testPage{
		program: searchProgram,
		test: /*js*/ `
const field = input('Search');
type(input('Note'), 'not sent');
type(field, 'green tea');
field.setSelectionRange(5, 5);
await until('the query', () => text().includes('query: green tea'));
return { same: field === input('Search'), focused: document.activeElement === field, start: field.selectionStart, note: input('Note').value };`,
	}.run(t, &got)
	if !got.Same || !got.Focused || got.Start != 5 {
		t.Errorf("the input was replaced, or lost the focus or the cursor: %+v", got)
	}
	if got.Note != "not sent" {
		t.Errorf("the text of the other input is %q", got.Note)
	}
}

// What is typed while a request is under way is in neither the request nor its
// response.
func TestScriptKeepsWhatIsTypedMeanwhile(t *testing.T) {
	var got struct{ Meanwhile, End string }
	testPage{
		program: searchProgram,
		test: /*js*/ `
const field = input('Search');
document.addEventListener('htmx:beforeSend', () => type(field, 'green tea'), { once: true });
type(field, 'green');
let meanwhile;
document.addEventListener('htmx:afterSwap', () => { meanwhile = text().includes('query: greenF') && field.value; }, { once: true });
await until('the second response', () => text().includes('query: green tea'));
return { meanwhile, end: field.value };`,
	}.run(t, &got)
	if got.Meanwhile != "green tea" || got.End != "green tea" {
		t.Errorf("the input has %q, then %q", got.Meanwhile, got.End)
	}
}

func TestScriptSendsInputWithClick(t *testing.T) {
	var got struct{ Done bool }
	h := testPage{
		program: searchProgram,
		change:  addToChat,
		test: /*js*/ `
type(input('Search'), 'milk');
button('Find').click();
button('Find').click();
await until('the message', () => document.getElementById('chat').textContent);
await wait(500);
return { done: true };`,
	}.run(t, &got)
	if len(h.messages) != 1 || h.messages[0].Text != "Find milk" {
		t.Errorf("messages %v, want \"Find milk\" once", h.messages)
	}
}

// addToChat lets OnMessage add the message to the element with the id chat.
func addToChat(opts *HandlerOptions) {
	onMessage := opts.OnMessage
	opts.OnMessage = func(r *http.Request, message Message) (mx.Component, error) {
		_, err := onMessage(r, message)
		return html.DivID("chat", html.Attrib("hx-swap-oob", "beforeend"), html.P(message.Text)), err
	}
}

func TestScriptSendsEveryClickOfACounter(t *testing.T) {
	var got struct{ Text string }
	testPage{
		program: `$n = 1
root = Stack([TextContent("n is " + $n), more])
more = Button("More", @Set($n, $n + 1))`,
		test: /*js*/ `
for (let i = 0; i < 5; i++) button('More').click();
await until('five clicks', () => text().includes('n is 6'));
return { text: text() };`,
	}.run(t, &got)
}

// What is entered after a click was not there when the user clicked.
func TestScriptSendsValuesOfTheTimeOfTheClick(t *testing.T) {
	var got struct{ Value string }
	h := testPage{
		program: searchProgram,
		change:  addToChat,
		test: /*js*/ `
const field = input('Search');
document.addEventListener('htmx:beforeSend', () => {
  type(field, 'tea');
  button('Find').click();
  type(field, 'coffee');
}, { once: true });
type(field, 'milk');
await until('the message', () => document.getElementById('chat').textContent);
await until('the last value', () => text().includes('query: coffee'));
return { value: field.value };`,
	}.run(t, &got)
	if len(h.messages) != 1 || h.messages[0].Text != "Find tea" || got.Value != "coffee" {
		t.Errorf("messages %v, want \"Find tea\"; the input has %q", h.messages, got.Value)
	}
}

// The server can answer the first click before the second one of a double click.
func TestScriptSendsDoubleClickOnce(t *testing.T) {
	var got struct{ Done bool }
	h := testPage{
		program: searchProgram,
		change:  addToChat,
		test: /*js*/ `
const click = (detail) => button('Find').dispatchEvent(new MouseEvent('click', { bubbles: true, detail }));
click(1);
await until('the message', () => document.getElementById('chat').textContent);
click(2);
await wait(500);
return { done: true };`,
	}.run(t, &got)
	if len(h.messages) != 1 {
		t.Errorf("%d messages, want 1", len(h.messages))
	}
}

func TestScriptSendsTheCopyThatWasChanged(t *testing.T) {
	var got struct{ Values []string }
	testPage{
		program: `$q = ""
root = Stack([search, search, TextContent("query: " + $q)])
search = Input("q", "Search", "text", null, $q)`,
		test: /*js*/ `
const fields = Array.from(document.querySelectorAll('[placeholder="Search"]'));
type(fields[1], 'tea');
await until('the query', () => text().includes('query: tea'));
return { values: fields.map((f) => f.value) };`,
	}.run(t, &got)
	if strings.Join(got.Values, " ") != "tea tea" {
		t.Errorf("the inputs have %q", got.Values)
	}
}

// The last change counts, also after a request failed and for inputs that share
// a variable.
func TestScriptSendsLastChangeLast(t *testing.T) {
	failures := 1
	var got struct{ Same, Shared string }
	h := testPage{
		program: `$q = ""
root = Stack([search, search, other, Button("Go", @ToAssistant("Go " + $q))])
search = Input("q", "Search", "text", null, $q)
other = Input("o", "Other", "text", null, $q)`,
		change: addToChat,
		wrap: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if failures > 0 {
					failures--
					http.Error(w, "down", http.StatusServiceUnavailable)
					return
				}
				next.ServeHTTP(w, r)
			})
		},
		test: /*js*/ `
const chat = () => document.getElementById('chat').textContent;
const fields = document.querySelectorAll('[placeholder="Search"]');
document.addEventListener('htmx:beforeSend', () => {
  type(fields[1], 'coffee');
  button('Go').click();
}, { once: true });
type(fields[0], 'tea');
await until('the notice', () => document.querySelector('[role=status]').textContent);
button('Go').click();
await until('the message', chat);
const same = chat();
document.getElementById('chat').textContent = '';
type(input('Other'), 'tea');
type(fields[0], 'coffee');
type(input('Other'), 'juice');
button('Go').click();
await until('the second message', chat);
return { same, shared: chat() };`,
	}.run(t, &got)
	if got.Same != "Go coffee" || got.Shared != "Go juice" {
		t.Errorf("got %+v after %d messages", got, len(h.messages))
	}
}

// An input keeps its identity when something appears before it.
func TestScriptKeepsInputThatMoves(t *testing.T) {
	var got struct {
		Same, Focused bool
		Meanwhile     string
	}
	testPage{
		program: `$q = ""
root = Stack([$q == "" ? null : TextContent("Searching"), Input("q", "Search", "text", null, $q), TextContent("query: " + $q)])`,
		test: /*js*/ `
const field = input('Search');
let meanwhile;
document.addEventListener('htmx:beforeSend', () => type(field, 'ab'), { once: true });
document.addEventListener('htmx:afterSwap', () => { meanwhile = input('Search').value; }, { once: true });
type(field, 'a');
await until('the query', () => text().includes('query: ab'));
return { same: field === input('Search'), focused: document.activeElement === field, meanwhile };`,
	}.run(t, &got)
	if !got.Same || !got.Focused || got.Meanwhile != "ab" {
		t.Errorf("the input was replaced, or lost the focus or its text: %+v", got)
	}
}

func TestScriptForm(t *testing.T) {
	var got struct {
		Focused, Invalid bool
		Values           []string
	}
	h := testPage{
		change: addToChat,
		program: `root = Form("order", Buttons([cancel, send]), [a, b, c, d])
a = FormControl("Email", mail)
mail = Input("email", "Email", "email", {required: true, email: true})
b = FormControl("Size", Select("size", [SelectItem("s", "Small"), SelectItem("l", "Large")]))
c = FormControl("Extras", CheckBoxGroup("extras", [CheckBoxItem("Gift", "", "gift"), CheckBoxItem("Bag", "", "bag")]))
d = FormControl("Colour", RadioGroup("colour", [RadioItem("Red", "", "red"), RadioItem("Blue", "", "blue")]))
cancel = Button("Cancel", Action([@ToAssistant("Cancel")]), "secondary")
send = Button("Send", Action([@ToAssistant("Order")]))`,
		test: /*js*/ `
const enter = () => input('Email').dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }));
button('Send').focus();
button('Send').click();
await until('the error', () => text().includes('This field is required'));
const focused = document.activeElement === input('Email');
const invalid = input('Email').getAttribute('aria-invalid') === 'true';
document.querySelector('select').value = 'l';
blur(document.querySelector('select'));
for (const value of ['gift', 'bag', 'blue']) document.querySelector('input[value="' + value + '"]').click();
type(input('Email'), 'ann@example.com');
enter();
await until('the message', () => document.getElementById('chat').textContent);
const values = [input('Email').value, document.querySelector('select').value,
  ...Array.from(document.querySelectorAll('input:checked'), (o) => o.value)];
return { focused, invalid, values };`,
	}.run(t, &got)
	if !got.Focused || !got.Invalid {
		t.Errorf("the input that breaks the rule is not marked and focused: %+v", got)
	}
	if want := "ann@example.com l gift bag blue"; strings.Join(got.Values, " ") != want {
		t.Errorf("the inputs show %v after sending, want %s", got.Values, want)
	}
	if len(h.messages) != 1 || h.messages[0].Text != "Order" {
		t.Fatalf("messages %v, want the one of the primary button", h.messages)
	}
	const want = `{"order":{"size":{"value":"l","componentType":"select"},"extras":{"value":{"gift":true,"bag":true},"componentType":"checkboxgroup"},"colour":{"value":"blue","componentType":"radiogroup"},"email":{"value":"ann@example.com","componentType":"input"}}}`
	if !equalJSON(t, h.messages[0].FormState, json.RawMessage(want)) {
		t.Errorf("form %s, want %s", h.messages[0].FormState, want)
	}
}

func TestScriptKeepsInputAfterFailure(t *testing.T) {
	failures := 1
	var got struct{ Notice, Text, After string }
	testPage{
		program: `$q = ""
$n = 0
root = Stack([search, more, TextContent("query: " + $q + ", clicks: " + $n)])
search = Input("q", "Search", "text", null, $q)
more = Button("More", Action([@Set($n, $n + 1)]))`,
		wrap: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if failures > 0 {
					failures--
					http.Error(w, "down", http.StatusServiceUnavailable)
					return
				}
				next.ServeHTTP(w, r)
			})
		},
		test: /*js*/ `
type(input('Search'), 'milk');
await until('the notice', () => document.querySelector('[role=status]').textContent);
const notice = document.querySelector('[role=status]').textContent;
// The click changes nothing in the field, so its value has to be remembered.
button('More').click();
await until('the click', () => text().includes('clicks: 1'));
return { notice, text: text(), after: document.querySelector('[role=status]').textContent };`,
	}.run(t, &got)
	if !strings.Contains(got.Text, "query: milk, clicks: 1") {
		t.Errorf("the click was sent without the input: %q", got.Text)
	}
	if got.Notice != englishLabels.Failed || got.After != "" {
		t.Errorf("notice %q, then %q", got.Notice, got.After)
	}
}

func TestScriptStreamsIntoPage(t *testing.T) {
	var got struct {
		Disabled, Same bool
		Text           string
	}
	testPage{
		stream: true,
		program: `$q = ""
root = Stack([search, TextContent("query: " + $q)])
search = Input("q", "Search", "text", null, $q)
` + strings.Repeat("// more\n", 20),
		test: /*js*/ `
let field, disabled;
const observer = new MutationObserver(() => {
  if (field || !input('Search')) return;
  field = input('Search');
  disabled = field.disabled;
});
observer.observe(document.body, { childList: true, subtree: true });
await until('the input', () => field);
await until('the end', () => !input('Search').disabled);
type(input('Search'), 'tea');
await until('the query', () => text().includes('query: tea'));
return { disabled, same: field === input('Search'), text: text() };`,
	}.run(t, &got)
	if !got.Disabled || !got.Same {
		t.Errorf("the input works while streaming, or was replaced: %+v", got)
	}
}

func TestScriptOpensURLs(t *testing.T) {
	var got struct{ Opened [][]string }
	testPage{
		program: `root = Stack([go])
go = Button("Go", Action([@OpenUrl("/help"), @ToAssistant("Opened")]))`,
		change: func(opts *HandlerOptions) {
			opts.Library = opts.Library.WithURLs(allowAll)
		},
		test: /*js*/ `
const opened = [];
window.open = (...args) => { opened.push(args); };
button('Go').click();
await until('the window', () => opened.length);
await wait(200);
return { opened };`,
	}.run(t, &got)
	if len(got.Opened) != 1 || got.Opened[0][0] != "/help" || !strings.Contains(got.Opened[0][2], "noopener") {
		t.Errorf("opened %v", got.Opened)
	}
}

// The inputs of a form of the page are not sent to the handler, and Enter does
// not send that form.
func TestScriptInsideFormOfPage(t *testing.T) {
	var got struct {
		Submitted bool
		Notice    string
	}
	var mu sync.Mutex
	var sent url.Values
	testPage{
		program: searchProgram,
		form:    true,
		wrap: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r)
				mu.Lock()
				defer mu.Unlock()
				sent = r.PostForm
			})
		},
		test: /*js*/ `
// The browser sends the form of the page unless the event was canceled.
const enter = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true });
const submitted = input('Search').dispatchEvent(enter);
type(input('Search'), 'tea');
await until('the query', () => text().includes('query: tea'));
button('Find').click(); // without a field
await until('the response', () => !document.querySelector('[aria-busy]'));
return { submitted, notice: document.querySelector('[role=status]').textContent };`,
	}.run(t, &got)
	if got.Submitted || got.Notice != "" {
		t.Errorf("got %+v", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if sent.Has("secret") || sent.Has("field") || sent.Get("action") == "page" || sent.Get("csrf") != "token" {
		t.Errorf("sent %v", sent)
	}
}

// A login page in place of the interface must not look like success.
func TestScriptTellsResponseWithoutInterface(t *testing.T) {
	var got struct{ Notice, Value string }
	testPage{
		program: searchProgram,
		wrap: func(next http.Handler) http.Handler {
			return mx.ComponentHTTPHandler(html.P("Log in"), mx.DefaultWriterFactory, http.Header{"Content-Type": {mx.ContentTypeHTML}})
		},
		test: /*js*/ `
type(input('Search'), 'tea');
await until('the notice', () => document.querySelector('[role=status]').textContent);
return { notice: document.querySelector('[role=status]').textContent, value: input('Search').value };`,
	}.run(t, &got)
	if got.Notice != englishLabels.Failed || got.Value != "tea" {
		t.Errorf("got %+v", got)
	}
}
