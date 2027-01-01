package openui

import (
	"strings"
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// A component can be rendered by itself, for instance in a test.
func TestZeroFieldAndAction(t *testing.T) {
	got := markup(t, mx.Components{
		renderInput(inputProps{Name: "a"}),
		renderRadioGroup(radioGroupProps{Name: "b", Items: nil, Value: Field[string]{state: &fieldState{id: "b"}}}),
		shadcn.Button("", "", Action{}.Attribs(), "Go"),
	})
	if strings.Count(got, "disabled") < 2 {
		t.Errorf("a control is enabled: %s", got)
	}
}

// What an input cannot show is not what the user agreed to send.
func TestInputsSendWhatTheyShow(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{`Select("x", [SelectItem("s", "Small")], null, null, "xl")`, `""`},
		{`Select("x", [SelectItem("s", "Small")], null, null, "s")`, `"s"`},
		{`CheckBoxGroup("x", [CheckBoxItem("A", "", "a"), CheckBoxItem("B", "", "b")], null, {a: true, z: true})`, `{"a":true}`},
		{`DatePicker("x", null, "tomorrow")`, `""`},
		{`DatePicker("x", null, "2027-02-28")`, `"2027-02-28"`},
		{`Input("x", null, "number", null, "a few")`, `""`},
		{`Input("x", null, "number", null, "2.5")`, `"2.5"`},
		{`Slider("x", 0, 10, 1, null, 25)`, `10`},
		{`Slider("x", 0, 10, 4, null, 10)`, `8`},
		{`Slider("x", 0, 1, 0.1, null, 0.32)`, `0.3`},
		{`Slider("x", 0, 1, 0.1, null, 0.3)`, `0.3`},
		{`Slider("x", 0.0000000001, 0.0000000004, 0.0000000001, null, 0.00000000024)`, `2e-10`},
		{`Input("x", null, "number", null, "NaN")`, `""`},
		{`Input("x", null, "number", null, "+5")`, `""`},
		{`Input("x", null, "number", null, "-1.5e3")`, `"-1.5e3"`},
	} {
		h := newTestHandler(t, Interactive())
		page := h.open(t, `root = Form("f", go, [`+tt.input+`])
go = Button("Go")`)
		h.post(t, click(t, page, "go"))
		if len(h.messages) != 1 {
			t.Errorf("%s: %d messages", tt.input, len(h.messages))
			continue
		}
		if got := string(h.messages[0].FormState); !strings.Contains(got, `{"x":{"value":`+tt.want+`,`) {
			t.Errorf("%s sends %s, want %s", tt.input, got, tt.want)
		}
	}
}

func TestRequiredChecksWhatIsShown(t *testing.T) {
	for _, value := range []string{`"xl"`, `$size`} {
		h := newTestHandler(t, Interactive())
		page := h.open(t, `$size = "xl"
root = Form("f", go, [Select("size", [SelectItem("s", "Small")], null, {required: true}, `+value+`)])
go = Button("Go")`)
		got := h.post(t, click(t, page, "go"))
		if len(h.messages) > 0 || !strings.Contains(got, "This field is required") {
			t.Errorf("value %s: messages %v, response %s", value, h.messages, got)
		}
	}
}

func TestNumberFieldCanBeCleared(t *testing.T) {
	type numberProps struct {
		Name  string         `openui:"name"`
		Value Field[float64] `openui:"value,optional"`
	}
	lib, err := NewLibrary("Stack", append(InteractiveComponents(), Define("Number", "", func(p numberProps) mx.Component {
		return html.Input(append(p.Value.Attribs(), html.Type("number"))...)
	}))...)
	if err != nil {
		t.Fatal(err)
	}
	h := newTestHandler(t, lib)
	page := h.open(t, `$n = 5
root = Form("f", go, [bound, free, TextContent($n == "" ? "no number" : "n is " + $n)])
bound = Number("bound", $n)
free = Number("free", 7)
go = Button("Go")`)
	got := h.post(t, enter(t, page, "bound", ""))
	if !strings.Contains(got, "no number") {
		t.Errorf("response %s", got)
	}
	h.post(t, enter(t, page, "free", ""))
	h.post(t, click(t, page, "go"))
	const want = `{"f":{"free":{"value":"","componentType":"number"},"bound":{"value":"","componentType":"number"}}}`
	if len(h.messages) != 1 || string(h.messages[0].FormState) != want {
		t.Errorf("messages %v, want the form %s", h.messages, want)
	}
}

// A group has no single element that a <label> could be for.
func TestRadioGroupIsLabeledAsGroup(t *testing.T) {
	h := newTestHandler(t, Interactive())
	page := h.open(t, `root = FormControl("Colour", colour)
colour = RadioGroup("colour", [RadioItem("Red", "", "red")])`)
	id := elementID("field", "colour")
	if strings.Contains(page, `for="`+id+`"`) || attribute(t, page, id, "aria-labelledby") != id+"-label" {
		t.Errorf("page %s", page)
	}
}

// Each input sends what it shows, and leaves a variable alone that another one
// shows.
func TestInputsThatShareAVariable(t *testing.T) {
	for _, tt := range []struct{ state, first, second, want string }{
		{
			`$v = 25`,
			`Input("a", null, "number", null, $v)`, `Slider("b", 0, 10, 1, null, $v)`,
			`{"f":{"a":{"value":25,"componentType":"input"},"b":{"value":10,"componentType":"slider"}}}`,
		},
		{
			`$v = {x: true, y: true}`,
			`CheckBoxGroup("a", [CheckBoxItem("X", "", "x")], null, $v)`, `CheckBoxGroup("b", [CheckBoxItem("Y", "", "y")], null, $v)`,
			`{"f":{"a":{"value":{"x":true},"componentType":"checkboxgroup"},"b":{"value":{"y":true},"componentType":"checkboxgroup"}}}`,
		},
	} {
		h := newTestHandler(t, Interactive())
		page := h.open(t, tt.state+`
root = Form("f", go, [`+tt.first+`, `+tt.second+`])
go = Button("Go")`)
		got := h.post(t, click(t, page, "go"))
		if len(h.messages) != 1 || string(h.messages[0].FormState) != tt.want {
			t.Errorf("messages %v, want the form %s", h.messages, tt.want)
		}
		if got != page {
			t.Errorf("the click changed the interface\n%s\nto\n%s", page, got)
		}
	}
}
