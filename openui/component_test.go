package openui

import (
	"net/http"
	"strings"
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

type leafProps struct {
	Text string `openui:"text"`
}

func renderLeaf(p leafProps) mx.Component { return html.Span(p.Text) }

func TestSignature(t *testing.T) {
	type props struct {
		Children mx.Components `openui:"children"`
		Leaf     leafProps     `openui:"leaf"`
		Rows     [][]any       `openui:"rows"`
		Values   []*float64    `openui:"values"`
		Ignored  int           `openui:"-"`
		private  int
		Kind     cardVariant `openui:"kind,optional"`
		Size     float64     `openui:"size,optional"`
		On       bool        `openui:"on,optional"`
	}
	lib, err := NewLibrary("Box",
		Define("Box", "A box", func(p props) mx.Component { _ = p.private; return nil }),
		Define("Leaf", "A leaf", renderLeaf),
		DefineData[seriesProps]("Series", "Data"),
	)
	if err != nil {
		t.Fatal(err)
	}
	want := `Box(children: (Box | Leaf)[], leaf: Leaf, rows: (string | number | boolean | null)[][], values: (number | null)[], kind?: "card" | "sunk" | "clear", size?: number, on?: boolean)`
	if got := lib.components["Box"].signature(); got != want {
		t.Errorf("signature\n got %s\nwant %s", got, want)
	}
}

func TestNewLibraryRefusesUnusableComponents(t *testing.T) {
	leaf := Define("Leaf", "A leaf", renderLeaf)
	type untagged struct{ Text string }
	type unexported struct {
		text string `openui:"text"` //nolint:unused
	}
	type unknownOption struct {
		Text string `openui:"text,omitempty"`
	}
	type repeated struct {
		A string `openui:"a"`
		B string `openui:"a"`
	}
	type requiredLast struct {
		A string `openui:"a,optional"`
		B string `openui:"b"`
	}
	type unsupported struct {
		N int `openui:"n"`
	}
	type unknownData struct {
		S seriesProps `openui:"s"`
	}
	type plainSlice struct {
		C []mx.Component `openui:"c"`
	}
	type takesLeaf struct {
		L leafProps `openui:"l"`
	}
	type actionList struct {
		A []Action `openui:"a"`
	}
	type requiredField struct {
		Name  string        `openui:"name"`
		Value Field[string] `openui:"value"`
	}
	type otherField struct {
		Name string        `openui:"name"`
		Text Field[string] `openui:"text,optional"`
	}
	type otherRules struct {
		R Rules `openui:"checks,optional"`
	}
	type namelessField struct {
		Value Field[string] `openui:"value,optional"`
	}
	type fieldData struct {
		Name  string        `openui:"name"`
		Value Field[string] `openui:"value,optional"`
	}
	type takesControl struct {
		C Control `openui:"c"`
	}
	type takesComponent struct {
		C mx.Component `openui:"c"`
	}
	for _, tt := range []struct {
		name       string
		root       string
		components []Component
		want       string
	}{
		{"no component", "Leaf", nil, "root component"},
		{"data root", "Series", []Component{DefineData[seriesProps]("Series", "")}, "root component"},
		{"zero component", "Leaf", []Component{{}}, "without Define"},
		{"lowercase name", "leaf", []Component{Define("leaf", "", renderLeaf)}, "uppercase"},
		{"empty name", "", []Component{Define("", "", renderLeaf)}, "uppercase"},
		{"reserved name", "Query", []Component{Define("Query", "", renderLeaf)}, "meaning of its own"},
		{"same name", "Leaf", []Component{leaf, leaf}, "two components"},
		{"description lines", "Leaf", []Component{Define("Leaf", "a\nb", renderLeaf)}, "more than one line"},
		{"no struct", "X", []Component{Define("X", "", func(string) mx.Component { return nil })}, "not a struct"},
		{"no tag", "X", []Component{Define("X", "", func(untagged) mx.Component { return nil })}, "needs an openui tag"},
		{"unexported", "X", []Component{Define("X", "", func(unexported) mx.Component { return nil })}, "not exported"},
		{"unknown option", "X", []Component{Define("X", "", func(unknownOption) mx.Component { return nil })}, "omitempty"},
		{"repeated name", "X", []Component{Define("X", "", func(repeated) mx.Component { return nil })}, "repeats"},
		{"required last", "X", []Component{Define("X", "", func(requiredLast) mx.Component { return nil })}, "follows an optional"},
		{"unsupported type", "X", []Component{Define("X", "", func(unsupported) mx.Component { return nil })}, "int is not supported"},
		{"plain slice of components", "X", []Component{Define("X", "", func(plainSlice) mx.Component { return nil })}, "use mx.Components"},
		{"unknown data", "X", []Component{Define("X", "", func(unknownData) mx.Component { return nil })}, "not the props type"},
		{"ambiguous data", "X", []Component{Define("X", "", func(takesLeaf) mx.Component { return nil }), leaf, Define("Leaf2", "", renderLeaf)}, "several components"},
		{"list of actions", "X", []Component{Define("X", "", func(actionList) mx.Component { return nil })}, "a list cannot hold"},
		{"required field", "X", []Component{Define("X", "", func(requiredField) mx.Component { return nil })}, `"value,optional"`},
		{"field with another name", "X", []Component{Define("X", "", func(otherField) mx.Component { return nil })}, `"value,optional"`},
		{"rules with another name", "X", []Component{Define("X", "", func(otherRules) mx.Component { return nil })}, `"rules,optional"`},
		{"field without a name", "X", []Component{Define("X", "", func(namelessField) mx.Component { return nil })}, `the tag "name"`},
		{"field in data", "Leaf", []Component{leaf, DefineData[fieldData]("X", "")}, "without markup"},
		{"control without an input", "X", []Component{Define("X", "", func(takesControl) mx.Component { return nil })}, "no component of the library has a Field"},
		{"component for an action", "Leaf", []Component{leaf, DefineAction("X", "", func(*http.Request, Event, takesComponent) (mx.Component, error) { return nil, nil })}, "an argument of an action"},
		{"action as root", "X", []Component{DefineAction("X", "", func(*http.Request, Event, leafProps) (mx.Component, error) { return nil, nil })}, "root component"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewLibrary(tt.root, tt.components...)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %v, want one containing %q", err, tt.want)
			}
		})
	}
}
