package openui

import (
	"regexp"
	"strings"
	"testing"
)

func TestInteractiveComponentsRender(t *testing.T) {
	const program = `root = Form("all", Buttons([ok, more], "column"), [a, b, c, d, e, f, g, h])
a = FormControl("Name", Input("name", "Your name", "text", {required: true, minLength: 2}, "Ann"), "As on the card")
b = FormControl("Note", TextArea("note", "Anything else", 4, null, "Two\nlines"))
c = FormControl("Size", Select("size", [SelectItem("s", "Small"), SelectItem("l", "Large")], "Pick one", {required: true}, "l"))
d = FormControl("Colour", RadioGroup("colour", [RadioItem("Red", "", "red"), RadioItem("Blue", "Like the sky", "blue")], null, "blue"))
e = FormControl("Extras", CheckBoxGroup("extras", [CheckBoxItem("Gift", "", "gift")], null, {gift: true}))
f = FormControl("Settings", SwitchGroup("settings", [SwitchItem("News", "Once a week", "news")]))
g = FormControl("Amount", Slider("amount", 0, 10, 1, null, 4))
h = FormControl("Day", DatePicker("day", null, "2026-03-31"))
ok = Button("OK", null, "primary", "normal", "large")
more = Button("More", null, "tertiary", "destructive", "extra-small")`
	h := newTestHandler(t, Interactive())
	page := h.open(t, program)
	for _, want := range []string{"Two\nlines", "Like the sky", "Once a week", "As on the card", "2026-03-31", ">4<", "Pick one"} {
		if !strings.Contains(page, want) {
			t.Errorf("no %q in %s", want, page)
		}
	}
	if n := strings.Count(page, "checked"); n < 2 {
		t.Errorf("%d options are checked, want 2", n)
	}
	// Every id is used once, and what refers to an id refers to one there is.
	ids := make(map[string]bool)
	for _, m := range regexp.MustCompile(` id=['"]([^'"]*)['"]`).FindAllStringSubmatch(page, -1) {
		if ids[m[1]] {
			t.Errorf("id %s is used twice", m[1])
		}
		ids[m[1]] = true
	}
	for _, m := range regexp.MustCompile(` (?:for|aria-labelledby|aria-describedby)=['"]([^'"]*)['"]`).FindAllStringSubmatch(page, -1) {
		for id := range strings.FieldsSeq(m[1]) {
			if !ids[id] {
				t.Errorf("no element with the id %s in %s", id, page)
			}
		}
	}
	// The defaults reach the model although nobody touched the inputs.
	h.post(t, click(t, page, "ok"))
	if len(h.messages) != 1 {
		t.Fatalf("%d messages", len(h.messages))
	}
	state := string(h.messages[0].FormState)
	for _, want := range []string{`"name":{"value":"Ann"`, `"size":{"value":"l"`, `"colour":{"value":"blue"`, `"amount":{"value":4`, `"day":{"value":"2026-03-31"`} {
		if !strings.Contains(state, want) {
			t.Errorf("no %s in %s", want, state)
		}
	}
}

func TestInteractivePrompt(t *testing.T) {
	prompt := Interactive().SystemPrompt(PromptOptions{})
	for _, want := range []string{
		"Button(label: string, action?: ActionExpression",
		"value?: $binding<string>",
		"@Set(", "@Reset(", "@ToAssistant(", "@OpenUrl(",
		"{required?: boolean, email?: boolean",
		missingInteractiveRule,
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	for _, unwanted := range []string{"Query(", "Mutation(", "@Run", missingComponentRule} {
		if strings.Contains(prompt, unwanted) {
			t.Errorf("prompt teaches %q", unwanted)
		}
	}
}
