package openui

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"unger.software/go-mx"
)

func TestDefineAction(t *testing.T) {
	type cart struct {
		Article string  `openui:"article"`
		Count   float64 `openui:"count,optional"`
	}
	var got cart
	var gotEvent Event
	lib, err := NewLibrary("Stack", append(InteractiveComponents(),
		DefineAction("AddToCart", "Puts an article into the cart", func(r *http.Request, event Event, p cart) (mx.Component, error) {
			got, gotEvent = p, event
			return nil, nil
		}),
	)...)
	if err != nil {
		t.Fatal(err)
	}
	prompt := lib.SystemPrompt(PromptOptions{})
	if !strings.Contains(prompt, "@AddToCart(article: string, count?: number)") {
		t.Errorf("the action is not in the prompt:\n%s", prompt)
	}
	h := newTestHandler(t, lib)
	page := h.open(t, `root = Stack([add])
add = Button("Add", @AddToCart("tea", 2))`)
	h.post(t, click(t, page, "add"))
	if got != (cart{"tea", 2}) || gotEvent.AnswerID != "a" {
		t.Errorf("called with %v for %v", got, gotEvent)
	}
}

// An action never runs without an argument that has the wrong type.
func TestActionWithWrongArgumentIsDisabled(t *testing.T) {
	type cart struct {
		Article string  `openui:"article"`
		Count   float64 `openui:"count,optional"`
	}
	lib, err := NewLibrary("Stack", append(InteractiveComponents(),
		DefineAction("AddToCart", "", func(r *http.Request, event Event, p cart) (mx.Component, error) {
			t.Errorf("called with %v", p)
			return nil, nil
		}),
	)...)
	if err != nil {
		t.Fatal(err)
	}
	const program = `$n = "three"
root = Stack([add])
add = Button("Add", @AddToCart("tea", $n))`
	_, problems := lib.Render(t.Context(), program)
	if got := codes(problems); got != "runtime-error" {
		t.Errorf("problems %q", got)
	}
	if got := actionTokens(newTestHandler(t, lib).open(t, program)); len(got) > 0 {
		t.Errorf("the button is enabled: %v", got)
	}
}

// Two buttons can differ in nothing but whether the rules are checked.
func TestButtonsWithSameLabelKeepTheirRules(t *testing.T) {
	const program = `root = Form("order", Buttons([a, b]), [name])
name = Input("name", "Name", "text", {required: true})
a = Button("Continue", @ToAssistant("Continue"), "secondary")
b = Button("Continue", @ToAssistant("Continue"), "primary")`
	h := newTestHandler(t, Interactive())
	page := h.open(t, program)
	h.post(t, click(t, page, "b"))
	if len(h.messages) != 0 {
		t.Error("the primary button did not check the rules")
	}
	h.post(t, click(t, page, "a"))
	if len(h.messages) != 1 {
		t.Error("the secondary button did not send")
	}
}

// The only button of a repeated template can be for another item by now.
func TestRepeatedButtonIsNotReplacedByAnother(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `$names = ["tea"]
root = Stack([Stack(@Each($names, "item", Button("Add", Action([@ToAssistant("Add " + item)])))), swap])
swap = Button("Swap", @Set($names, ["milk"]))`)
	tokens := actionTokens(page)
	h.post(t, click(t, page, "swap"))
	got := h.post(t, url.Values{paramAction: {tokens[0]}})
	if len(h.messages) != 0 || !strings.Contains(got, englishLabels.Changed) {
		t.Errorf("messages %v, want none", h.messages)
	}
}

// A list elsewhere in the program is no reason to refuse a click that was made
// before the response to an input arrived.
func TestInlineButtonBesideRepeatedOnes(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `$q = ""
$names = ["milk"]
root = Stack([search, Button("Find", @ToAssistant("Find " + $q)), Stack(@Each($names, "item", Button("Add", @ToAssistant("Add " + item))))])
search = Input("q", "Search", "text", null, $q)`)
	tokens := actionTokens(page)
	h.post(t, enter(t, page, "search", "tea"))
	h.post(t, url.Values{paramAction: {tokens[0]}})
	if len(h.messages) != 1 || h.messages[0].Text != "Find tea" {
		t.Errorf("messages %v, want \"Find tea\"", h.messages)
	}
}

func TestTokensDependOnProgram(t *testing.T) {
	tokens := make(map[string]bool)
	for _, note := range []string{"one", "two"} {
		h := newTestHandler(t, Interactive())
		page := h.open(t, `root = Stack([TextContent("`+note+`"), go])
go = Button("Go", @ToAssistant("Go", "not shown"))`)
		tokens[click(t, page, "go").Get(paramAction)] = true
	}
	if len(tokens) != 2 {
		t.Error("the token of an action is the same in every program, so it can be guessed")
	}
}

func TestButtonWithTooManyStepsIsDisabled(t *testing.T) {
	program := `root = Stack([go])
go = Button("Go", Action([` + strings.Repeat(`@ToAssistant("Go"), `, maxEventActions) + `@ToAssistant("Go")]))`
	comp, problems := Interactive().Render(t.Context(), program)
	if codes(problems) != "too-large" || !strings.Contains(markup(t, comp), "disabled") {
		t.Errorf("problems %v", problems)
	}
	h := newTestHandler(t, Interactive())
	if got := actionTokens(h.open(t, program)); len(got) > 0 {
		t.Errorf("tokens %v", got)
	}
}
