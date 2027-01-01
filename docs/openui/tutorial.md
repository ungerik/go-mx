---
title: Build a streaming OpenUI interface
---

# Build a streaming OpenUI interface

You'll build a small Go web server that takes a streaming OpenUI Lang program
(the kind a language model writes), renders it into a styled `shadcn` dashboard
with cards and a bar chart while the text is still arriving, and streams each
frame to the browser over Server-Sent Events. Then you'll add your own custom
component and inspect how `openui` reports mistakes. No API key, no Node, and
no JavaScript build step are required.

## What you'll need

- Go 1.27 or newer (`go version`)
- A modern browser
- An internet connection (Step 3 loads htmx and Tailwind v4 from CDNs)

## Step 1: Create the module

Create a new directory and install `go-mx` and its nested `openui` module:

```bash
mkdir openui-demo && cd openui-demo
go mod init example.com/openui-demo
go get unger.software/go-mx unger.software/go-mx/openui
```

`openui` is a separate Go module (`unger.software/go-mx/openui`) so its parser
dependency only enters projects that use it.

## Step 2: Render an OpenUI program to your terminal

Create `main.go` to render a small OpenUI Lang program using the built-in
`openui.Display()` library:

```go
package main

import (
	"context"
	"fmt"
	"os"

	"unger.software/go-mx"
	"unger.software/go-mx/openui"
)

const sampleProgram = `root = Stack([head, chart])
head = CardHeader("Monthly revenue", "First quarter")
chart = BarChart(["Jan", "Feb", "Mar"], [Series("Revenue", [210, 223, 248])])
`

func main() {
	comp, problems := openui.Display().Render(context.Background(), sampleProgram)
	if len(problems) > 0 {
		fmt.Fprintln(os.Stderr, openui.FormatProblems(problems))
	}
	_ = comp.Render(context.Background(), mx.NewCheckedWriter(os.Stdout))
}
```

Run it:

```bash
go run .
```

You immediately get escaped, valid HTML on stdout — a `Stack` container, a
`CardHeader`, and an inline SVG `BarChart` with a legend and an accessible data
table.

## Step 3: Stream the interface live in a browser

Now turn `main.go` into an HTTP server that streams `sampleProgram` a few bytes
at a time (just like a language model's token stream) and pushes every rendered
frame over SSE with `Stream.SendSSE`.

Replace `main.go` with:

```go
package main

import (
	"context"
	"iter"
	"log"
	"net/http"
	"time"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/hx"
	"unger.software/go-mx/openui"
)

const sampleProgram = `root = Stack([head, row, chart], "column", "l")
head = CardHeader("Monthly revenue", "First quarter")
row = Stack([kpi1, kpi2], "row", "m", "stretch", "start", true)
kpi1 = Card([CardHeader("Total"), TextContent("€681k", "large-heavy")])
kpi2 = Card([CardHeader("Growth"), TextContent("+18%", "large-heavy")], "sunk")
chart = Card([CardHeader("By month"), BarChart(["Jan", "Feb", "Mar"], [Series("Revenue", [210, 223, 248])])])
`

// fakeModel yields answer in small chunks, mimicking a streaming LLM client.
func fakeModel(ctx context.Context, answer string) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		for answer != "" {
			select {
			case <-ctx.Done():
				yield("", ctx.Err())
				return
			case <-time.After(20 * time.Millisecond):
			}
			n := min(8, len(answer))
			if !yield(answer[:n], nil) {
				return
			}
			answer = answer[n:]
		}
	}
}

func streamHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := mx.NewSSEResponse(w, nil)
	if err != nil {
		mx.RespondNonContextError(w, r, err)
		return
	}
	defer resp.Close()

	stream := openui.Display().NewStream()
	if err := stream.SendSSE(r.Context(), resp, "ui", fakeModel(r.Context(), sampleProgram)); err != nil {
		_ = resp.SendError(r.Context(), err)
	}
	_ = resp.Send(r.Context(), "done", nil)
}

func pageHandler(w http.ResponseWriter, r *http.Request) {
	page := &html.Document{
		Lang:  "en",
		Title: "OpenUI streaming demo",
		HeadCustom: mx.Components{
			html.MetaName("viewport", "width=device-width, initial-scale=1"),
			hx.ScriptFromCDN,
			hx.ScriptSSEFromCDN,
			html.Script(html.Src("https://cdn.jsdelivr.net/npm/@tailwindcss/browser@4")),
			html.Element("style", html.Type("text/tailwindcss"), mx.Raw(`
				@theme inline {
					--color-background: oklch(1 0 0);
					--color-foreground: oklch(0.145 0 0);
					--color-card: oklch(1 0 0);
					--color-card-foreground: oklch(0.145 0 0);
					--color-muted: oklch(0.97 0 0);
					--color-muted-foreground: oklch(0.556 0 0);
					--color-border: oklch(0.922 0 0);
					--color-chart-1: oklch(0.646 0.222 41.116);
					--radius-xl: 0.75rem;
				}
			`)),
		},
		BodyAttribs: []mx.Attrib{html.Class("min-h-screen bg-background text-foreground p-6")},
		BodyChildren: mx.Components{
			html.Main(html.Class("mx-auto max-w-3xl"),
				html.Div(
					hx.Ext("sse"),
					hx.SSEConnect("/stream"),
					hx.SSEClose("done"),
					html.Div(hx.SSESwap("ui")),
					html.Div(html.Role("alert"), html.Class("mt-4 text-red-600"), hx.SSESwap(mx.SSEEventError)),
				),
			),
		},
	}
	mx.ComponentHTTPHandler(page, mx.DefaultWriterFactory,
		http.Header{"Content-Type": {mx.ContentTypeHTML}})(w, r)
}

func main() {
	http.HandleFunc("GET /stream", streamHandler)
	http.HandleFunc("GET /{$}", pageHandler)
	log.Println("open http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

Run the server:

```bash
go run .
```

Open `http://localhost:8080` in your browser. You'll watch the header, the two
KPI cards, and the bar chart appear progressively as the stream arrives. When
the final `"done"` event is sent, htmx closes the SSE connection automatically.

## Step 4: Add a custom component

`openui.Display()` covers common layout, text, table, and chart components. Now
add your own `Metric` component with `openui.Define` so the model can call it
directly.

Add this struct, library builder, and import `"unger.software/go-mx/shadcn"` to
`main.go`:

```go
type metricProps struct {
	Label string `openui:"label"`
	Value string `openui:"value"`
	Delta string `openui:"delta,optional"`
}

func newLibrary() *openui.Library {
	metric := openui.Define(
		"Metric",
		"A single KPI card with a label, large value, and optional change badge",
		func(p metricProps) mx.Component {
			return shadcn.Card(
				shadcn.CardHeader(
					shadcn.CardDescription(p.Label),
					shadcn.CardTitle(html.Class("text-2xl"), p.Value),
				),
				mx.If(p.Delta != "", shadcn.CardContent(
					shadcn.Badge(shadcn.BadgeSecondary, p.Delta),
				)),
			)
		},
	)
	lib, err := openui.NewLibrary("Stack", append(openui.DisplayComponents(), metric)...)
	if err != nil {
		log.Fatal(err)
	}
	return lib
}
```

Update `streamHandler` to use `newLibrary().NewStream()` (or build `lib` once
in `main` — a `*openui.Library` is safe for concurrent use), and replace `kpi1`
in `sampleProgram` with:

```text
kpi1 = Metric("Total", "€681k", "+18% YoY")
```

Restart `go run .` and reload `http://localhost:8080`. Your custom `Metric`
card renders right alongside the built-in components, and
`lib.SystemPrompt(openui.PromptOptions{})` automatically includes
`Metric(label: string, value: string, delta?: string)` so a real model knows
how to call it.

## Step 5: See how mistakes are isolated

Change one line in `sampleProgram` to call a component that does not exist:

```text
root = Stack([head, UnknownMap(), row, chart], "column", "l")
```

And log the problems right after `stream.SendSSE` in `streamHandler`:

```go
if problems := stream.Problems(); len(problems) > 0 {
	log.Printf("problems for the model:\n%s", openui.FormatProblems(problems))
}
```

Restart `go run .` and reload `http://localhost:8080`. The header, cards, and
chart still render without error, while your terminal logs:

```text
root: [unknown-component] Unknown component "UnknownMap" …
```

In a real application, you can send that formatted string back to the model to
ask for a corrected program.

## What you built

You built a server-rendered, streaming OpenUI application in pure Go:

- Rendered an OpenUI Lang program to escaped `shadcn` HTML with
  `openui.Display().Render`.
- Streamed progressive UI frames over SSE with `Stream.SendSSE` and
  `hx.SSESwap`.
- Extended the library with a typed custom component via `openui.Define` and
  `openui.NewLibrary`.
- Observed per-component fault isolation and formatted model feedback with
  `openui.FormatProblems`.

### Next steps

- Run `go run ./openui/cmd/example-openui` and choose **Help me plan a team
  lunch**. Move a slider to update the total, then try the form. See
  [How to make interfaces interactive](how-to.html#how-to-make-interfaces-interactive)
  to add buttons and inputs to your own server.
- Follow the **[how-to guides](how-to.html)** to set up Tailwind v4 for
  production, connect a real LLM SDK, or store and re-render answers.
- Browse the **[package reference](../../openui/README.md)** for all 17
  `Display` components, prop types, problem codes, and safety limits.
- Read the **[design explanation](explanation.html)** to understand the
  security boundaries and trade-offs behind server-side rendering.
