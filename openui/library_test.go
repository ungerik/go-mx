package openui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// markup renders comp to a string.
func markup(t *testing.T, comp mx.Component) string {
	t.Helper()
	if comp == nil {
		return ""
	}
	var b strings.Builder
	if err := comp.Render(t.Context(), mx.NewCheckedWriter(&b)); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// codes returns the codes of problems, joined with spaces.
func codes(problems []Problem) string {
	var list []string
	for _, p := range problems {
		list = append(list, p.Code)
	}
	return strings.Join(list, " ")
}

func TestSystemPrompt(t *testing.T) {
	prompt := Display().SystemPrompt(PromptOptions{
		Examples: []string{`root = Stack([TextContent("Hi")])`},
		Rules:    []string{"Show amounts of money in euro."},
	})
	for _, want := range []string{
		"`root = Stack(...)`",
		`BarChart(labels: string[], series: Series[], variant?: "grouped" | "stacked") — Vertical bars`,
		"Table(columns: Col[], rows: (string | number | boolean | null)[][]) — Data table",
		`root = Stack([TextContent("Hi")])`,
		"- Show amounts of money in euro.",
		"- When the request needs something that no component above can do",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	// The prompt must not teach what this version does not run.
	for _, unwanted := range []string{"Query(", "Mutation(", "@Set", "@Run", "$binding", "Action("} {
		if strings.Contains(prompt, unwanted) {
			t.Errorf("prompt teaches %q", unwanted)
		}
	}
	if own := Display().SystemPrompt(PromptOptions{Preamble: "Answer in OpenUI Lang only."}); !strings.HasPrefix(own, "Answer in OpenUI Lang only.") {
		t.Error("the preamble is not used")
	}
}

func TestRenderEscapesModelText(t *testing.T) {
	const attack = `<img src=x onerror=alert(1)>\"'`
	comp, problems := Display().Render(t.Context(), `root = Stack([a, b, c, d, e, f])
a = Card([CardHeader("`+attack+`", "`+attack+`")])
b = TextContent("`+attack+`")
c = Callout("info", "`+attack+`", "`+attack+`")
d = TagBlock(["`+attack+`"])
e = Table([Col("`+attack+`")], [["`+attack+`"]])
f = BarChart(["`+attack+`"], [Series("`+attack+`", [1])])
`)
	if len(problems) > 0 {
		t.Errorf("problems %+v", problems)
	}
	got := markup(t, comp)
	if strings.Contains(got, "<img") {
		t.Errorf("unescaped model text in %s", got)
	}
	if n := strings.Count(got, "&lt;img"); n < 8 {
		t.Errorf("%d escaped texts, want one for every prop", n)
	}
}

func TestRenderKeepsTheRestOfAFaultyProgram(t *testing.T) {
	for _, tt := range []struct {
		name, line, codes, message string
	}{
		{"unknown component", `x = Video("a.mp4")`, "unknown-component", ""},
		{"missing argument", `x = CardHeader()`, "missing-required", ""},
		{"wrong literal type", `x = TextContent([1])`, "type-mismatch", ""},
		{"computed type", `x = TextContent([1, 2].length > 1 ? [1] : 2)`, "render-error", `argument "text" has the wrong type`},
		{"values do not match labels", `x = BarChart(["a", "b"], [Series("s", [1])])`, "render-error", `series "s" has 1 values for 2 labels`},
		{"too many cells", `x = Table([Col("a")], [["1", "2"]])`, "render-error", "row 1 has 2 cells for 1 columns"},
		{"negative slice", `x = PieChart([Slice("a", -1)])`, "render-error", "negative"},
		{"empty chart", `x = RadialChart([])`, "render-error", "at least one slice"},
		{"negative maximum", `x = RadialChart([Slice("a", 1)], -5)`, "render-error", "negative"},
		{"no series", `x = LineChart(["a"], [])`, "render-error", "at least one"},
		{"few spokes", `x = RadarChart(["a"], [Series("s", [1])])`, "render-error", "at least 3 labels"},
		{"data component as child", `x = Card([Col("a")])`, "render-error", "only carries data"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			comp, problems := Display().Render(t.Context(), "root = Stack([a, x, b])\na = TextContent(\"before\")\n"+tt.line+"\nb = TextContent(\"after\")\n")
			got := markup(t, comp)
			if !strings.Contains(got, "before") || !strings.Contains(got, "after") {
				t.Errorf("the rest is missing in %s", got)
			}
			if codes(problems) != tt.codes {
				t.Fatalf("problems %+v, want %s", problems, tt.codes)
			}
			if !strings.Contains(problems[0].Message, tt.message) {
				t.Errorf("message %q, want %q", problems[0].Message, tt.message)
			}
			if problems[0].Statement+problems[0].Component == "" || problems[0].Fatal {
				t.Errorf("problem %+v", problems[0])
			}
		})
	}
}

// TestRadialChartShowsPercentages: 50 is half a ring, not a full one for being
// the largest value.
func TestRadialChartShowsPercentages(t *testing.T) {
	for args, half := range map[string]bool{
		`[Slice("a", 50)]`:      true,
		`[Slice("a", 50)], 50`:  false,
		`[Slice("a", 10)], 20`:  true,
		`[Slice("a", 500)]`:     false,
		`[Slice("a", 50)], 200`: false,
	} {
		comp, problems := Display().Render(t.Context(), "root = Stack([RadialChart("+args+")])")
		if len(problems) > 0 {
			t.Errorf("RadialChart(%s) has problems %+v", args, problems)
		}
		// The arc of half a ring ends below the center, at x = 150.
		if got := markup(t, comp); strings.Contains(got, " 0 0 1 150,") != half {
			t.Errorf("RadialChart(%s): want half a ring %v: %s", args, half, got)
		}
	}
}

func TestDisplayKeepsTextReadable(t *testing.T) {
	comp, _ := Display().Render(t.Context(), `root = Stack([TextContent("if x {\n\treturn\n}"), Table([Col("Why"), Col("Net", "number")], [["a sentence of some length", 1], ["16 Jul 1969", 2]])])`)
	got := markup(t, comp)
	for want, count := range map[string]int{
		"whitespace-pre-wrap": 1, // keeps the indentation of code
		"{\n\treturn":         1,
		"whitespace-normal":   1, // the sentence wraps
		"whitespace-nowrap":   5, // the heads, the date and the numbers do not
	} {
		if n := strings.Count(got, want); n != count {
			t.Errorf("%q occurs %d times, want %d: %s", want, n, count, got)
		}
	}
}

// TestMissingChartValueIsAGap: null keeps its label and is not drawn as 0.
func TestMissingChartValueIsAGap(t *testing.T) {
	for _, chart := range []string{"BarChart", "LineChart", "AreaChart", "RadarChart"} {
		comp, problems := Display().Render(t.Context(), `root = Stack([`+chart+`(["Mon", "Tue", "Wed", "Thu"], [Series("Temperature", [21, null, 23, 24])])])`)
		if len(problems) > 0 {
			t.Errorf("%s has problems %+v", chart, problems)
			continue
		}
		got := markup(t, comp)
		if !strings.Contains(got, ">Tue<") || strings.Contains(got, "NaN") {
			t.Errorf("%s: want the label of the missing value and no NaN: %s", chart, got)
		}
		// The data table for screen readers has an empty cell for it.
		if strings.Contains(got, "<td>0</td>") || !strings.Contains(got, "<td></td>") {
			t.Errorf("%s: want an empty cell, not 0: %s", chart, got)
		}
	}
}

// TestTableTurnsIntoListsWhereItIsTooNarrow checks which forms of a table are
// in the markup and from which width of its container on the table is shown.
func TestTableTurnsIntoListsWhereItIsTooNarrow(t *testing.T) {
	for _, test := range []struct{ name, columns, row, wantTable, wantList string }{
		{"two columns stay a table", `[Col("Name"), Col("Net")]`, `["Acme", 1]`, "", ""},
		{"no rows", `[Col("A"), Col("B"), Col("C")]`, ``, "", ""},
		{"short cells", `[Col("A"), Col("B"), Col("C")]`, `["x", "y", "z"]`, "@max-3xs:hidden", "@3xs:hidden"},
		{"long text wraps", `[Col("A"), Col("B"), Col("C")]`, `["x", "a sentence that is much longer than a cell", "z"]`, "@max-3xs:hidden", "@3xs:hidden"},
		{"a long word does not", `[Col("A"), Col("B"), Col("C")]`, `["x", "https://example.com/a/long/path/to/a/page", "z"]`, "@max-sm:hidden", "@sm:hidden"},
		{"wider than every step", `[Col("A"), Col("B"), Col("C")]`, `["x", "` + strings.Repeat("w", 200) + `", "z"]`, "@max-2xl:hidden", "@2xl:hidden"},
	} {
		comp, problems := Display().Render(t.Context(), `root = Stack([Table(`+test.columns+`, [`+test.row+`])])`)
		if len(problems) > 0 {
			t.Errorf("%s: problems %+v", test.name, problems)
		}
		got := markup(t, comp)
		if test.wantTable == "" {
			if strings.Contains(got, "<ul") || !strings.Contains(got, `data-slot="narrow-table"`) {
				t.Errorf("%s: want only a table: %s", test.name, got)
			}
			continue
		}
		for _, want := range []string{
			`data-slot="wide-table"`, `<div class="` + test.wantTable + `">`, " " + test.wantList + `">`,
			`>A</dt>`, `>x</dd>`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %s in %s", test.name, want, got)
			}
		}
	}
}

func TestRenderDropsAnInvalidOptionalArgument(t *testing.T) {
	comp, problems := Display().Render(t.Context(), `root = Stack([TextContent("kept", 1 > 0 ? "huge" : "small")])`)
	if got := markup(t, comp); !strings.Contains(got, "kept") {
		t.Errorf("the component is missing in %q", got)
	}
	if codes(problems) != "type-mismatch" || problems[0].Path != "/size" {
		t.Errorf("problems %+v", problems)
	}
}

func TestRenderOfNoProgramIsNil(t *testing.T) {
	for _, answer := range []string{"", "I am sorry, I cannot help with that.", "x = 1"} {
		comp, problems := Display().Render(t.Context(), answer)
		if comp != nil {
			t.Errorf("%q renders %s", answer, markup(t, comp))
		}
		if len(problems) != 1 || !problems[0].Fatal {
			t.Errorf("%q has problems %+v, want a fatal one", answer, problems)
		}
	}
}

func TestFailingRootIsFatal(t *testing.T) {
	lib, err := NewLibrary("Box", Define("Box", "", func(struct{}) mx.Component { return invalid("no box") }))
	if err != nil {
		t.Fatal(err)
	}
	comp, problems := lib.Render(t.Context(), "root = Box()")
	if comp != nil || len(problems) != 1 || !problems[0].Fatal || problems[0].Message != "no box" {
		t.Errorf("rendered %v with problems %+v", comp, problems)
	}
}

func TestQueriesAndMutationsNeverRun(t *testing.T) {
	comp, problems := Display().Render(t.Context(), `root = Stack([TextContent("Open: " + @Count(q.rows))])
q = Query("listTickets", {}, {rows: [1, 2]}, 1)
m = Mutation("deleteTickets", {})
`)
	if got := markup(t, comp); !strings.Contains(got, "Open: 2") {
		t.Errorf("the query's defaults are missing in %s", got)
	}
	if codes(problems) != "tool-not-found" {
		t.Errorf("problems %+v", problems)
	}
}

func TestErrorsOfAComponentStayOnTheServer(t *testing.T) {
	var reported []error
	defer func(old func(context.Context, error)) { mx.ReportError = old }(mx.ReportError)
	mx.ReportError = func(_ context.Context, err error) { reported = append(reported, err) }

	lib, err := NewLibrary("Box",
		Define("Box", "", func(p struct {
			Children mx.Components `openui:"children"`
		}) mx.Component {
			return html.Div(p.Children)
		}),
		Define("Fails", "", func(struct{}) mx.Component {
			return mx.NewErrElement(errors.New("password=secret"))
		}),
		Define("Panics", "", func(struct{}) mx.Component { panic("password=secret") }),
		Define("Nothing", "", func(struct{}) mx.Component { return nil }),
	)
	if err != nil {
		t.Fatal(err)
	}
	comp, problems := lib.Render(t.Context(), "root = Box([Fails(), Panics(), Nothing(), \"text\", Box([])])")
	if got := markup(t, comp); !strings.HasPrefix(got, "<div>") || strings.Contains(got, "secret") {
		t.Errorf("rendered %q", got)
	}
	if len(reported) != 2 {
		t.Errorf("%d errors reported, want 2: %v", len(reported), reported)
	}
	if text := FormatProblems(problems); strings.Contains(text, "secret") || strings.Count(text, "render-error") != 2 {
		t.Errorf("problems for the model:\n%s", text)
	}
}

func TestFrameLimits(t *testing.T) {
	t.Run("components", func(t *testing.T) {
		// Four levels of ten references each: 10,000 texts in five lines.
		row := func(name string) string { return "[" + strings.TrimSuffix(strings.Repeat(name+", ", 10), ", ") + "]" }
		_, problems := Display().Render(t.Context(), "root = Stack("+row("a")+")\na = Stack("+row("b")+")\nb = Stack("+row("c")+")\nc = Stack("+row("d")+")\nd = TextContent(\"x\")\n")
		if codes(problems) != "too-large" {
			t.Errorf("problems %.300v", problems)
		}
	})
	t.Run("bytes", func(t *testing.T) {
		text := strings.Repeat("x", 500_000)
		row := "[" + strings.TrimSuffix(strings.Repeat("a, ", 50), ", ") + "]"
		comp, problems := Display().Render(t.Context(), "root = Stack("+row+")\na = TextContent(\""+text+"\")\n")
		if codes(problems) != "too-large" {
			t.Errorf("problems %.300v", problems)
		}
		if n := len(markup(t, comp)); n > maxFrameBytes {
			t.Errorf("%d bytes", n)
		}
	})
	t.Run("program", func(t *testing.T) {
		stream := Display().NewStream()
		stream.Push("root = Stack([TextContent(\"ok\")])\n")
		stream.Push("x = \"" + strings.Repeat("ü", maxProgramBytes) + "\"")
		stream.Push("more")
		stream.End()
		frame, _ := stream.Frame(t.Context())
		if !strings.Contains(markup(t, frame), "ok") || len(stream.Text()) > maxProgramBytes {
			t.Error("the part within the limit does not render")
		}
		if !strings.Contains(codes(stream.Problems()), "too-large") {
			t.Errorf("problems %v", codes(stream.Problems()))
		}
	})
}
