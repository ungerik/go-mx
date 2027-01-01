package openui

import (
	"context"
	"errors"
	"fmt"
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
	err := comp.Render(t.Context(), mx.NewCheckedWriter(&b))
	if err != nil {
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
	const attack = /*html*/ `<img src=x onerror=alert(1)>\"'`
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
	after := func(line string) string {
		if strings.Contains(line, "\nb = ") {
			return line
		}
		return line + "\nb = TextContent(\"after\")\n"
	}
	for _, tt := range []struct {
		name, line, codes, message string
	}{
		{"unknown component", `x = Video("a.mp4")`, "unknown-component", ""},
		{"missing argument", `x = CardHeader()`, "missing-required", ""},
		{"wrong literal type", `x = TextContent([1])`, "type-mismatch", ""},
		{"computed type", `x = TextContent([1, 2].length > 1 ? [1] : 2)`, "render-error", `argument "text" has the wrong type`},
		{"values do not match labels", `x = BarChart(["a", "b"], [Series("s", [1])])`, "render-error", `series "s" has 1 values for 2 labels`},
		{"too many cells", `x = Table([Col("a")], [["1", "2"]])`, "render-error", "row 1 has 2 cells for 1 columns"},
		{"dropped cell", "x = Table([Col(\"a\"), Col(\"b\")], [[none, 20]])\nnone = null", "render-error", "row 1 has 1 cells for 2 columns"},
		{"computed child", `x = 1 > 0 ? [1] : null`, "render-error", "item 2 of a list of components"},
		{"undefined name", "", "unresolved-reference", "no statement defines it"},
		{"undefined name used twice", "x = Stack([y, y])", "unresolved-reference", "no statement defines it"},
		{"prose below", "x = Separator()\nb = TextContent(\"after\")\n\nThis shows what you're after.", "", ""},
		{"unused statement", "x = Separator()\ny = Separator()", "unused-statement", "not shown"},
		{"unused next to an extra argument", "x = Separator(1)\ny = Separator()", "excess-args unused-statement", ""},
		{"unused because of a dropped component", "x = Video(y)\ny = Separator()", "unknown-component", ""},
		{"cut off in a continuation", "x = Separator()\nb = 1 > 0\n? TextContent(\"after\")\n: TextContent(\"other", "incomplete", ""},
		{"cut off", "x = TextContent(\"end\")\nb = TextContent(\"after", "incomplete", "in the middle"},
		{"negative slice", `x = PieChart([Slice("a", -1)])`, "render-error", "negative"},
		{"empty chart", `x = RadialChart([])`, "render-error", "at least one slice"},
		{"negative maximum", `x = RadialChart([Slice("a", 1)], -5)`, "render-error", "negative"},
		{"no series", `x = LineChart(["a"], [])`, "render-error", "at least one"},
		{"few spokes", `x = RadarChart(["a"], [Series("s", [1])])`, "render-error", "at least 3 labels"},
		{"data component as child", `x = Card([Col("a")])`, "render-error", "only carries data"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			comp, problems := Display().Render(t.Context(), "root = Stack([a, x, b])\na = TextContent(\"before\")\n"+after(tt.line))
			got := markup(t, comp)
			if !strings.Contains(got, "before") || !strings.Contains(got, "after") {
				t.Errorf("the rest is missing in %s", got)
			}
			if codes(problems) != tt.codes {
				t.Fatalf("problems %+v, want %s", problems, tt.codes)
			}
			if len(problems) == 0 {
				return
			}
			if !strings.Contains(problems[0].Message, tt.message) {
				t.Errorf("message %q, want %q", problems[0].Message, tt.message)
			}
			if where := problems[0].Statement + problems[0].Component; where == "" && tt.codes != "incomplete" || problems[0].Fatal {
				t.Errorf("problem %+v", problems[0])
			}
		})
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

// TestRenderDropsAnInvalidOptionalArgumentOfData: the table stays when only the
// type of a column is wrong.
func TestRenderDropsAnInvalidOptionalArgumentOfData(t *testing.T) {
	comp, problems := Display().Render(t.Context(), `root = Stack([Table([Col("kept", 1 > 0 ? "numeric" : "number")], [["x"]])])`)
	if got := markup(t, comp); !strings.Contains(got, "kept") {
		t.Errorf("the table is missing in %q", got)
	}
	if codes(problems) != "type-mismatch" || problems[0].Component != "Col" || problems[0].Path != "/type" {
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
	t.Run("text", func(t *testing.T) {
		// 200 MB of text for the cells of a table, which would take seconds
		// to measure. The label shows whether the table was built.
		row := "[" + strings.TrimSuffix(strings.Repeat("r, ", 1000), ", ") + "]"
		comp, problems := Display().Render(t.Context(), "root = Stack([TextContent(\"before\"), Table([Col(\"a\"), Col(\"b\")], "+row+")])\nr = [x, x]\nx = \""+strings.Repeat("w", 100_000)+"\"\n")
		if codes(problems) != "too-large" {
			t.Errorf("problems %.300v", problems)
		}
		if got := markup(t, comp); !strings.Contains(got, "before") || strings.Contains(got, "<table") {
			t.Errorf("rendered %.300s", got)
		}
	})
	t.Run("nesting", func(t *testing.T) {
		// Every level writes the markup inside of it again.
		var program strings.Builder
		program.WriteString("root = Stack([TextContent(\"before\"), s0])\n")
		for i := range 50 {
			fmt.Fprintf(&program, "s%d = Stack([s%d])\n", i, i+1)
		}
		program.WriteString("s50 = TextContent(\"" + strings.Repeat("w", 900_000) + "\")\n")
		comp, problems := Display().Render(t.Context(), program.String())
		if codes(problems) != "too-large" {
			t.Errorf("problems %.300v", problems)
		}
		if got := markup(t, comp); !strings.Contains(got, "before") || len(got) > maxFrameWritten/50 {
			t.Errorf("%d bytes", len(got))
		}
	})
	t.Run("argument after", func(t *testing.T) {
		// The table uses up the text, but as it is left out, the texts of the
		// container around it and of what is open still count from before.
		row := "[" + strings.TrimSuffix(strings.Repeat("r, ", 100), ", ") + "]"
		comp, problems := Display().Render(t.Context(), "root = Stack([TextContent(\"before\"), Table([Col(\"a\")], "+row+"), 1 > 0 ? \"after\" : \"y\"])\nr = [x]\nx = \""+strings.Repeat("w", 100_000)+"\"\n")
		if got := markup(t, comp); !strings.Contains(got, "before") || !strings.Contains(got, "after") || strings.Contains(got, "<table") || codes(problems) != "too-large" {
			t.Errorf("rendered %.300s with problems %+v", got, problems)
		}
	})
	t.Run("component after", func(t *testing.T) {
		// Nothing new begins once something was too large, so that a program
		// cannot try again and again.
		text := strings.Repeat("w", 900_000)
		comp, _ := Display().Render(t.Context(), "root = Stack([x, x, TextContent(\"after\")])\nx = TextContent(\""+text+"\")\n")
		if !strings.Contains(markup(t, comp), "after") {
			t.Error("the text within the limit is missing")
		}
		comp, _ = Display().Render(t.Context(), "root = Stack([x, x, x, x, x, TextContent(\"after\")])\nx = TextContent(\""+text+"\")\n")
		if strings.Contains(markup(t, comp), "after") {
			t.Error("a component begins after one that was too large")
		}
	})
	t.Run("empty containers", func(t *testing.T) {
		text := strings.Repeat("x", 800_000)
		comp, problems := Display().Render(t.Context(), "root = Stack(["+strings.Repeat("a, ", 5)+strings.TrimSuffix(strings.Repeat("c, ", 2000), ", ")+"])\na = TextContent(\""+text+"\")\nc = Card([])\n")
		if n := len(markup(t, comp)); n > maxFrameBytes+maxContainerBytes || codes(problems) != "too-large" {
			t.Errorf("%d bytes with problems %+v", n, problems)
		}
	})
	t.Run("components in data", func(t *testing.T) {
		type tab struct {
			Title   string        `openui:"title"`
			Content mx.Components `openui:"content"`
		}
		type tabs struct {
			Tabs []tab `openui:"tabs"`
		}
		lib, err := NewLibrary("Tabs",
			DefineData[tab]("Tab", ""),
			Define("Tabs", "", func(p tabs) mx.Component {
				var panels mx.Components
				for _, tab := range p.Tabs {
					panels = append(panels, html.Div(tab.Title, tab.Content))
				}
				return html.Div(panels)
			}),
			Define("Text", "", func(p struct {
				Text string `openui:"text"`
			}) mx.Component {
				return mx.Text(p.Text)
			}),
		)
		if err != nil {
			t.Fatal(err)
		}
		// The texts fill the frame to the last byte, so that nothing is left
		// for the markup of the tabs themselves.
		size := maxFrameBytes / 16
		row := strings.TrimSuffix(strings.Repeat("big, ", 16), ", ")
		comp, _ := lib.Render(t.Context(), "root = Tabs([Tab(\"title\", ["+row+"])])\nbig = Text(\""+strings.Repeat("w", size)+"\")\n")
		if got := markup(t, comp); !strings.Contains(got, "title") {
			t.Errorf("the tabs are missing: %d bytes", len(got))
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

// TestNothingRenderedIsFatal: whoever checks for a fatal problem must not show an
// empty page.
func TestNothingRenderedIsFatal(t *testing.T) {
	for _, program := range []string{"root = Stack()", "root = Foo()", "root = Stack(5)", `root = Table([Col("a")], [[]])`, "root = 1", "root = x"} {
		comp, problems := Display().Render(t.Context(), program)
		fatal := 0
		for _, p := range problems {
			if p.Fatal {
				fatal++
			}
		}
		if comp != nil || fatal != 1 {
			t.Errorf("%s renders %s with problems %+v, want nothing and one fatal problem", program, markup(t, comp), problems)
		}
	}
}

// TestFatalProblemIsTheOneOfTheRoot: not that of an argument it could do without,
// and also when there are more problems than are returned.
func TestFatalProblemIsTheOneOfTheRoot(t *testing.T) {
	_, problems := Display().Render(t.Context(), `root = RadialChart([], 1 > 0 ? "invalid" : 100)`)
	if codes(problems) != "type-mismatch render-error" || problems[0].Fatal || !problems[1].Fatal {
		t.Errorf("problems %+v", problems)
	}
	for program, fatal := range map[string]string{
		`root = Stack(5, "diagonal")`:                                                              "type-mismatch /children",
		"root = bad\nbad = Stack(5)\nextra = Separator()":                                          "type-mismatch /children",
		"root = 1 > 0 ? a : b\na = PieChart([Slice(\"a\", -1)])\nb = Separator()\nx = Separator()": "render-error ",
	} {
		_, problems := Display().Render(t.Context(), program)
		for _, p := range problems {
			if got := p.Code + " " + p.Path; p.Fatal != (got == fatal) {
				t.Errorf("%s: want only %s to be fatal: %+v", program, fatal, problems)
			}
		}
	}
	program := "root = Card([" + strings.Repeat("x, ", 200) + "Separator()], 1 > 0 ? [1] : 2, 3)\n"
	for i := range 200 {
		program = strings.Replace(program, "x, ", fmt.Sprintf("u%d, ", i), 1)
	}
	lib, err := NewLibrary("Card", Define("Card", "", func(struct {
		Children mx.Components `openui:"children"`
	}) mx.Component {
		return invalid("no card")
	}), Define("Separator", "", func(struct{}) mx.Component { return html.HR() }))
	if err != nil {
		t.Fatal(err)
	}
	_, problems = lib.Render(t.Context(), program)
	if len(problems) != maxProblems || problems[maxProblems-1].Message != "no card" || !problems[maxProblems-1].Fatal {
		t.Errorf("%d problems, the last %+v", len(problems), problems[len(problems)-1])
	}
}

func TestRequiredArgumentMayBeNull(t *testing.T) {
	type props struct {
		Number *float64 `openui:"number"`
		Scalar any      `openui:"scalar"`
	}
	lib, err := NewLibrary("Reading", Define("Reading", "", func(p props) mx.Component {
		return html.Span(p.Number == nil, p.Scalar == nil)
	}))
	if err != nil {
		t.Fatal(err)
	}
	for program, want := range map[string]string{
		"root = Reading(null, null)": "<span>truetrue</span>",
		"root = Reading(1, 2)":       "<span>falsefalse</span>",
		"root = Reading()":           "<span>truetrue</span>",
	} {
		comp, problems := lib.Render(t.Context(), program)
		if got := markup(t, comp); got != want || len(problems) > 0 {
			t.Errorf("%s renders %s with problems %+v, want %s", program, got, problems, want)
		}
	}
}

func TestCheckURL(t *testing.T) {
	lib := Interactive().WithURLs(allowAll)
	for raw, want := range map[string]string{
		"https://a.example/x?y=1#z": "https://a.example/x?y=1#z",
		"HTTPS://a.example":         "https://a.example",
		"/help":                     "/help",
		"//a.example/x":             "",
		"/\\a.example":              "/%5Ca.example",
		"///a.example":              "",
		"help":                      "",
		"":                          "",
		"javascript:alert(1)":       "",
		"data:text/html,x":          "",
		"https:a.example":           "",
		"https:///a.example":        "",
		"https://user@a.example/":   "",
		"mailto:a@a.example":        "",
		"java\nscript:alert(1)":     "",
	} {
		got, ok := lib.checkURL(t.Context(), raw)
		if got != want || ok != (want != "") {
			t.Errorf("checkURL(%q) = %q, %t, want %q", raw, got, ok, want)
		}
	}
}
