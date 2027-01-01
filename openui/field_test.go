package openui

import (
	"strings"
	"testing"

	"unger.software/go-mx"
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
