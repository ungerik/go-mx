# openui

[![Go Reference](https://pkg.go.dev/badge/unger.software/go-mx/openui.svg)](https://pkg.go.dev/unger.software/go-mx/openui)

Lets a language model answer with a user interface. The model writes a small
program in [OpenUI Lang](https://www.openui.com), and this package renders it
with go-mx's [`shadcn`](../shadcn) components while the answer is still
arriving:

```text
root = Card([title, chart])
title = CardHeader("Monthly revenue")
chart = BarChart(["Jan", "Feb"], [Series("Revenue", [210, 223])])
```

The model can only call the components you give it. It never writes HTML.

> [!NOTE]
> This version shows things and does nothing else: forms, buttons and live data
> are planned in [`PLAN.md`](PLAN.md). It was tested on 120 answers from four
> hosted models; small and local models and long conversations are not tested
> yet.

It is a nested module, `unger.software/go-mx/openui`, so its one dependency, the
language implementation [openui-go](https://github.com/Aniket-508/openui-go),
only reaches programs that import it:

```bash
go get unger.software/go-mx/openui
```

See it work from a checkout of this repository, without a model or an API key:

```bash
go run ./openui/cmd/example-openui
```

Then open `http://localhost:8080`.

## Use it

Give the model the system prompt of the library, then hand the text it streams
to a `Stream`:

```go
func answer(w http.ResponseWriter, r *http.Request) {
	library := openui.Display()
	system := library.SystemPrompt(openui.PromptOptions{
		Rules: []string{"Show amounts of money in euro."},
	})
	// askModel is yours: it calls the model provider and yields the text of
	// the answer as it arrives, an iter.Seq2[string, error].
	chunks := askModel(r.Context(), system, r.FormValue("question"))

	response, err := mx.NewSSEResponse(w, nil)
	if err != nil {
		mx.RespondNonContextError(w, r, err)
		return
	}
	defer response.Close()

	stream := library.NewStream()
	err = stream.SendSSE(r.Context(), response, "ui", chunks)
	if err != nil {
		_ = response.SendError(r.Context(), err)
	}
	log.Print(openui.FormatProblems(stream.Problems()))
	// Store stream.Text() to show the answer again later.
	_ = response.Send(r.Context(), "done", nil)
}
```

On the page, one element receives the frames:

```go
html.Div(
	hx.Ext("sse"), hx.SSEConnect("/answer?question=…"), hx.SSEClose("done"),
	html.Div(hx.SSESwap("ui")),
	html.Div(html.Role("alert"), hx.SSESwap(mx.SSEEventError)),
)
```

Every frame is the whole interface and replaces the one before it, at most every
100 milliseconds (`Stream.FrameInterval`). A browser that reconnects makes a new
request, so a handler that must not ask the model twice stores the answer.

`library.Render(ctx, program)` renders a stored answer. Without SSE, call
`Stream.Push`, `Stream.Frame` and `Stream.End` yourself.

The components need the shadcn theme and Tailwind CSS v4. A production build has
to scan this module next to `shadcn`, with a second
[`@source` line](../docs/shadcn/how-to.md#set-up-tailwind-v4-for-production)
pointing at the directory from `go list -f '{{.Dir}}' unger.software/go-mx/openui`:

```bash
OPENUI_DIR=$(go list -f '{{.Dir}}' unger.software/go-mx/openui)
test -n "$OPENUI_DIR" && printf '@source "%s";\n' "${OPENUI_DIR//\\//}" > openui-source.css
```

## The display library

`openui.Display()` has these components. `openui.DisplayComponents()` returns
them as a slice, to add to, remove from or replace.

| Component | Shows |
|-----------|-------|
| `Stack(children, direction?, gap?, align?, justify?, wrap?)` | a column or row; the root the prompt asks for (any component can be `root`) |
| `Card(children, variant?)`, `CardHeader(title, subtitle?)` | a framed group and its title |
| `TextContent(text, size?)` | plain text, no Markdown |
| `Callout(variant, title, description?)` | a highlighted note |
| `TagBlock(tags)`, `Separator()` | short labels; a line |
| `Table(columns, rows)`, `Col(label, type?)` | a data table; `null` is an empty cell, and a table of two or more columns shows each row as a list where it has too little room |
| `BarChart`, `LineChart`, `AreaChart(labels, series, variant?)`, `RadarChart(labels, series)`, `Series(category, values)` | charts with a value per label (`RadarChart` needs at least 3 labels); `null` in a `Series` leaves a gap |
| `PieChart(slices, variant?)`, `Slice(category, value)` | parts of a whole |
| `RadialChart(slices, max?)` | percentages as rings; a full ring is 100 or `max` (a value above it fills the ring) |

The names follow OpenUI's own React library, but the arguments differ in places,
so programs written for one do not always fit the other.

## Your own components

`Define` turns a Go struct and a render function into a component. The fields
are the arguments, in order; the type checking and the line in the system prompt
come from the struct:

```go
type customerProps struct {
	Name    string  `openui:"name"`
	Revenue float64 `openui:"revenue"`
	Note    string  `openui:"note,optional"`
}

customer := openui.Define("Customer",
	"A customer with last year's revenue in euro",
	func(p customerProps) mx.Component {
		return shadcn.Card(shadcn.CardHeader(
			shadcn.CardTitle(p.Name),
			shadcn.CardDescription(fmt.Sprintf("€%.0f %s", p.Revenue, p.Note)),
		))
	})

library, err := openui.NewLibrary("Stack", append(openui.DisplayComponents(), customer)...)
```

Take children as `mx.Components`, a fixed choice as a go-enum type, and
structured data as the props struct of a component made with `DefineData`. The
documentation of `Define` lists all types.

Treat every prop as text a stranger wrote. go-mx escapes it as content and in
attributes, but a prop used as a URL, in a `style` attribute or in a script needs
a check of its own.

## When the model makes mistakes

A mistake removes the smallest part it affects, and the rest renders.
`Stream.Problems` lists what went wrong once the answer is complete, each
problem once and at most 100; `FormatProblems` writes the list for the model,
to ask for a correction:

```text
map: [unknown-component] Unknown component "WorldMap" …
visits: [render-error] series "Visits" has 3 values for 5 labels
```

Besides the codes of the OpenUI Lang specification (`unknown-component`,
`type-mismatch`, `render-error`, …) and openui-go's limit codes (`too-deep`,
and `too-large`, which this package also uses for its own limits), this package
adds `unresolved-reference` (a name no statement defines), `unused-statement`
(a statement shown nowhere) and `incomplete` (a program cut off mid-statement).

- When nothing renders at all, for example because the model answered in prose
  or the root component failed, `Stream.Frame` returns nil, `Stream.Text` has
  the answer, and exactly one problem has `Fatal` set.
- While the answer is arriving, a component whose data is incomplete keeps its
  last good markup, and `Stream.Problems` returns nil.
- A component that panics or returns an error is left out. The error goes to
  `mx.ReportError` (also while streaming, the first error of each component);
  the model only learns that the component failed, unless the error is an
  `mx.FormMessage`.

## Safety

- Text is escaped, and arguments are checked against the types of the library.
- The display library has no component that loads or links a URL. A model misled
  by text it has read could otherwise send data from the conversation to another
  server in the address of an image.
- A program is cut off at 1 MiB, and a frame at 4,096 components, 20,000
  data values (such as table cells or chart points), 4 MiB of text passed to
  components, and 4 MiB of markup (or less when deeply nested, within a 16 MiB
  per-frame write budget).
- Queries and mutations in a program never run.
