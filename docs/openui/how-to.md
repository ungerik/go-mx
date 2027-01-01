---
title: How to use openui
---

# How to use `openui`

Task-oriented guides for the `openui` package (`unger.software/go-mx/openui`).
They assume you have rendered an `openui` program before; if not, start with
the [tutorial](tutorial.html). For every exported symbol, prop type, and
component signature, see the [package reference](../../openui/README.md).

- [How to set up Tailwind v4 for production](#how-to-set-up-tailwind-v4-for-production)
- [How to stream a model's answer over SSE](#how-to-stream-a-models-answer-over-sse)
- [How to define custom and data components](#how-to-define-custom-and-data-components)
- [How to customize the Display library](#how-to-customize-the-display-library)
- [How to handle model mistakes and request a correction](#how-to-handle-model-mistakes-and-request-a-correction)
- [How to store and re-render a finished answer](#how-to-store-and-re-render-a-finished-answer)
- [How to make interfaces interactive](#how-to-make-interfaces-interactive)
- [How to render frames without SSE](#how-to-render-frames-without-sse)
- [How to tune the system prompt and frame rate](#how-to-tune-the-system-prompt-and-frame-rate)

---

## How to set up Tailwind v4 for production

Compile a single static CSS file that includes all utility classes emitted by
both `shadcn` and `openui`.

### Prerequisites

- Node.js (only to run `@tailwindcss/cli`; your app remains pure Go)
- The shadcn theme CSS file from the
  [shadcn production guide](../shadcn/how-to.html#set-up-tailwind-v4-for-production)

### Steps

1. Resolve the Go module cache paths for both `unger.software/go-mx` and
   `unger.software/go-mx/openui` and write `@source` directives so Tailwind
   scans both packages' Go source files:

   ```bash
   GOMX_DIR=$(go list -f '{{.Dir}}' unger.software/go-mx)
   OPENUI_DIR=$(go list -f '{{.Dir}}' unger.software/go-mx/openui)
   test -n "$GOMX_DIR" && printf '@source "%s";\n' "${GOMX_DIR//\\//}" > gomx-source.css
   test -n "$OPENUI_DIR" && printf '@source "%s";\n' "${OPENUI_DIR//\\//}" > openui-source.css
   ```

2. Import both generated files from your main Tailwind CSS input alongside your
   shadcn theme:

   ```css
   @import "tailwindcss";
   @import "./theme.css";
   @import "./gomx-source.css";
   @import "./openui-source.css";
   ```

3. Build the stylesheet with the Tailwind v4 CLI:

   ```bash
   npx @tailwindcss/cli -i input.css -o static/app.css --minify
   ```

### Verification

Inspect `static/app.css` for container-query classes emitted by `openui.Table`
and stack layout rules:

```bash
grep -o '@max-sm:hidden' static/app.css
```

You should see `@max-sm:hidden` in the compiled CSS.

### Troubleshooting

- **`Table` shows both the table and the `<dl>` list at the same time:**
  `openui-source.css` was not imported or points to an empty path. Re-run
  `go list -f '{{.Dir}}' unger.software/go-mx/openui` from the directory that
  contains your `go.mod`.
- **Charts or cards have no borders or colors:** `gomx-source.css` or
  `theme.css` is missing from `input.css`.

---

## How to stream a model's answer over SSE

Connect a streaming LLM client (`iter.Seq2[string, error]`) to an HTTP handler
using `mx.SSEResponse`, `Stream.SendSSE`, and htmx's SSE extension.

### Prerequisites

- A Go HTTP server using `unger.software/go-mx`, `unger.software/go-mx/hx`,
  and `unger.software/go-mx/openui`
- A function `askModel(ctx, systemPrompt, question) iter.Seq2[string, error]`
  wrapping your model provider's streaming SDK

### Steps

1. Include htmx and its SSE extension in your page `<head>`:

   ```go
   HeadCustom: mx.Components{
       hx.ScriptFromCDN,
       hx.ScriptSSEFromCDN,
   },
   ```

2. Render an SSE container on the page that swaps incoming `"ui"` frames and
   closes cleanly on `"done"`:

   ```go
   html.Div(
       hx.Ext("sse"),
       hx.SSEConnect("/answer?question="+url.QueryEscape(question)),
       hx.SSEClose("done"),
       html.Div(hx.SSESwap("ui")),
       html.Div(html.Role("alert"), hx.SSESwap(mx.SSEEventError)),
   )
   ```

3. In the `/answer` handler, open an `mx.SSEResponse`, stream frames with
   `SendSSE`, and always send the `"done"` event at the end:

   ```go
   func answerHandler(w http.ResponseWriter, r *http.Request) {
       lib := openui.Display()
       system := lib.SystemPrompt(openui.PromptOptions{})
       chunks := askModel(r.Context(), system, r.FormValue("question"))

       resp, err := mx.NewSSEResponse(w, nil)
       if err != nil {
           mx.RespondNonContextError(w, r, err)
           return
       }
       defer resp.Close()

       stream := lib.NewStream()
       if err := stream.SendSSE(r.Context(), resp, "ui", chunks); err != nil {
           _ = resp.SendError(r.Context(), err)
       }
       _ = resp.Send(r.Context(), "done", nil)
   }
   ```

### Verification

Open your browser's Network tab (filtered to EventStream) and load the page.
You should see `event: ui` frames arriving at most every 100 ms, followed by
`event: done`, after which the connection closes without reconnecting.

### Troubleshooting

- **The browser keeps reconnecting and asking the model again:** You omitted
  `hx.SSEClose("done")` or forgot to send `_ = resp.Send(ctx, "done", nil)`.
  Also note that if the user refreshes or the network drops mid-stream, the
  browser starts a new request — store finished answers by ID if you must not
  bill the model twice.
- **`mx.NewSSEResponse` returns an error:** Your `http.ResponseWriter` (or a
  middleware wrapping it) does not implement `http.Flusher`.

---

## How to define custom and data components

Add domain-specific components to a library with `Define` and structured data
arguments with `DefineData`.

### Prerequisites

- Familiarity with `mx.Component` and `shadcn` (or `html`) constructors

### Steps

1. Define a data component (optional) for structured arguments using
   `DefineData`:

   ```go
   type invoiceLineProps struct {
       Item   string  `openui:"item"`
       Amount float64 `openui:"amount"`
   }

   invoiceLine := openui.DefineData[invoiceLineProps](
       "InvoiceLine",
       "One line item on an invoice, amount in euro",
   )
   ```

2. Define your renderable component with `Define`. Put required fields first
   and `,optional` fields last. Use `mx.NewErrElement(mx.FormMessage(...))` to
   reject invalid combinations with a message the model can fix:

   ```go
   type invoiceProps struct {
       Customer string             `openui:"customer"`
       Lines    []invoiceLineProps `openui:"lines"`
       Note     string             `openui:"note,optional"`
   }

   invoice := openui.Define(
       "Invoice",
       "Customer invoice summary with line items in euro",
       func(p invoiceProps) mx.Component {
           if len(p.Lines) == 0 {
               return mx.NewErrElement(mx.FormMessage("an Invoice needs at least one InvoiceLine"))
           }
           var rows mx.Components
           for _, line := range p.Lines {
               rows = append(rows, html.LI(fmt.Sprintf("%s: €%.2f", line.Item, line.Amount)))
           }
           return shadcn.Card(
               shadcn.CardHeader(
                   shadcn.CardTitle(p.Customer),
                   mx.If(p.Note != "", shadcn.CardDescription(p.Note)),
               ),
               shadcn.CardContent(html.UL(rows)),
           )
       },
   )
   ```

3. Combine your components with `DisplayComponents()` in `NewLibrary`:

   ```go
   components := append(openui.DisplayComponents(), invoice, invoiceLine)
   lib, err := openui.NewLibrary("Stack", components...)
   if err != nil {
       log.Fatal(err)
   }
   ```

### Verification

Print `lib.SystemPrompt(openui.PromptOptions{})` and check that it contains:

```text
Invoice(customer: string, lines: InvoiceLine[], note?: string)
InvoiceLine(item: string, amount: number)
```

Render a test program with `lib.Render(ctx, ...)` and assert `len(problems) == 0`.

### Troubleshooting

- **`NewLibrary` returns `"type []mx.Component does not render as a child, use mx.Components"`:**
  Change the child slice field type from `[]mx.Component` to `mx.Components`.
- **`NewLibrary` returns `"is required but follows an optional one"`:** Move
  all `,optional` fields to the end of the props struct.
- **`NewLibrary` returns `"description of component … has more than one line"`:**
  Remove `\n` / `\r` from the description string; it must be a single line.
- **A custom component's props contain a URL or CSS value:** `openui` escapes
  HTML text and attribute values, but does not validate URLs or inline styles.
  Validate any URL against an explicit allowlist before putting it in `href` or
  `src`.

---

## How to customize the `Display` library

Remove components you do not want the model to use, or replace one with your
own implementation.

### Steps

1. Start from `openui.DisplayComponents()` and filter or replace entries by
   `c.Name()`:

   ```go
   var custom []openui.Component
   for _, c := range openui.DisplayComponents() {
       if c.Name() == "RadarChart" {
           continue // omit RadarChart from the library and prompt
       }
       custom = append(custom, c)
   }
   lib, err := openui.NewLibrary("Stack", custom...)
   if err != nil {
       log.Fatal(err)
   }
   ```

2. Reuse the resulting `*openui.Library` across requests — it is immutable and
   safe for concurrent use.

### Verification

Confirm `RadarChart` no longer appears in `lib.SystemPrompt(openui.PromptOptions{})`
and that calling `RadarChart(...)` in `lib.Render` produces an
`unknown-component` problem.

---

## How to handle model mistakes and request a correction

Inspect `Stream.Problems()` after a stream finishes, log or format them with
`FormatProblems`, and optionally ask the model for a corrected program.

### Steps

1. Configure `mx.ReportError` at startup so internal render errors and panics
   from your components are logged on the server (they are hidden from the
   model):

   ```go
   mx.ReportError = func(_ context.Context, err error) {
       log.Printf("openui internal render error: %v", err)
   }
   ```

2. After `SendSSE` returns `nil` (or after `stream.End()` and `stream.Frame(ctx)`),
   check `stream.Problems()`:

   ```go
   problems := stream.Problems()
   if len(problems) > 0 {
       feedback := openui.FormatProblems(problems)
       // Send feedback back to the model as a follow-up user turn,
       // bounded to 1-2 retries.
       log.Printf("model problems:\n%s", feedback)
   }
   ```

3. Check whether anything rendered at all by inspecting `Problem.Fatal` (or
   whether `frame == nil`):

   ```go
   var fatal bool
   for _, p := range problems {
       if p.Fatal {
           fatal = true
           break
       }
   }
   if fatal {
       // Nothing rendered (e.g. the model answered in plain prose).
       // stream.Text() holds the raw answer if you want to show a fallback.
   }
   ```

### Verification

Render a program with an intentional mistake, such as
`root = Stack([TextContent("ok"), UnknownWidget()])`. Verify that `"ok"`
renders, `problems` contains `unknown-component` with `Fatal: false`, and
`openui.FormatProblems(problems)` produces a single line naming the component.

### Troubleshooting

- **`stream.Problems()` returns `nil` even though the program had errors:**
  Either `stream.End()` has not been called yet, or `stream.Frame(ctx)` was not
  called after `stream.End()` (render-time problems come from the last `Frame`
  call).
- **Never render `Problem.Message` or `FormatProblems` as raw HTML:** Problem
  texts are written for the model and may quote raw program text. Always pass
  them through `mx.Text` or a standard `html.Pre` child if you display them for
  debugging.

---

## How to store and re-render a finished answer

Save the compact OpenUI Lang source rather than rendered HTML, then re-render
it on demand.

### Steps

1. After a stream completes, read `stream.Text()` and persist it (database,
   cache, session):

   ```go
   savedProgram := stream.Text()
   ```

2. When loading the saved answer later, render it in one call with
   `Library.Render`:

   ```go
   comp, problems := lib.Render(r.Context(), savedProgram)
   if comp == nil {
       // Handle fatal problem or fall back to savedProgram
   }
   ```

### Verification

Compare the HTML produced by the final `stream.Frame(ctx)` with
`lib.Render(ctx, stream.Text())` — they produce identical markup.

---

## How to make interfaces interactive

Let users click the buttons and fill in the forms a model writes, with the state
kept on your server.

### Prerequisites

- A working stream, see
  [How to stream a model's answer over SSE](#how-to-stream-a-models-answer-over-sse)
- An id for every answer of the model, such as the id of the chat message

### Steps

1. Create one handler at startup, from the `Interactive` library:

   ```go
   handler, err := openui.NewHandler(openui.HandlerOptions{
       Library:   openui.Interactive(),
       Store:     openui.NewMemoryStore(), // development only
       Path:      "/openui",
       Authorize: mayUseAnswer, // func(*http.Request, string) (bool, error)
       OnMessage: onMessage,    // func(*http.Request, openui.Message) (mx.Component, error)
   })
   if err != nil {
       log.Fatal(err)
   }
   http.Handle("POST /openui", handler)
   ```

   `mayUseAnswer` has to look up whom the answer belongs to: anybody can send any
   id.

2. Use `openui.Interactive().SystemPrompt(…)` for the model, and the handler's
   stream for the answer:

   ```go
   stream := handler.NewStream(answerID)
   err = stream.SendSSE(r.Context(), resp, "ui", chunks)
   ```

3. Load Idiomorph and the script of the package after htmx, and receive the frames
   with `openui.SwapFrames`:

   ```go
   HeadCustom: mx.Components{
       hx.ScriptFromCDN,
       hx.ScriptSSEFromCDN,
       hx.ScriptIdiomorphFromCDN,
       openui.Script(),
   },
   ```

   ```go
   html.Div(openui.SwapFrames("ui")), // instead of html.Div(hx.SSESwap("ui"))
   ```

4. Continue the conversation in `OnMessage`. What it returns is put elsewhere on the
   page by htmx:

   ```go
   func onMessage(r *http.Request, m openui.Message) (mx.Component, error) {
       answerID, err := addUserTurn(r.Context(), m.AnswerID, m.ForModel())
       if err != nil {
           return nil, err
       }
       return html.Div(hx.SwapOOB(hx.SwapBeforeEnd, "#chat"),
           html.P(m.Text),
           answerPlace(answerID), // the element that connects to the stream
       ), nil
   }
   ```

5. Implement `openui.Store` on your database. `SaveAnswer` is one statement:

   ```sql
   UPDATE answer SET program = $2, state = $3, version = $4
   WHERE id = $1 AND version = $5 -- replaces
   ```

   When it changes no row, return `openui.ErrAnswerChanged`. For a `replaces` of 0,
   insert the answer or overwrite the old one.

6. To show a conversation again, render each answer with
   `handler.Render(ctx, answerID)`, after checking that the user may see it.

### Verification

Run `go run ./openui/cmd/example-openui`, choose the team lunch and move a slider:
the total changes. Send the empty form: the first required input gets the focus.

### Troubleshooting

- **Buttons stay disabled after the answer is complete:** the stream came from
  `library.NewStream()` or the page from `library.Render`, which have no handler.
- **A click does nothing, and the console names `mx-openui` or `Idiomorph`:** a
  script is missing, or `openui.Script()` comes before htmx.
- **A button that opens a page is disabled:** no URL is allowed until you pass a
  function to `Library.WithURLs`. `Stream.Problems` has a `not-allowed` problem.
- **403 for every click:** the request counts as coming from another site, for
  instance because a proxy changes the `Host` header. Add your origin with
  `http.CrossOriginProtection.AddTrustedOrigin` in `HandlerOptions.CrossOrigin`.

---

## How to render frames without SSE

Drive `Stream` directly when integrating with WebSockets, CLI tools, or custom
transports.

### Steps

1. Create a stream with `lib.NewStream()` and push chunks as they arrive:

   ```go
   stream := openui.Display().NewStream()
   for chunk, err := range chunks {
       if err != nil {
           return err
       }
       stream.Push(chunk)
       if frame, changed := stream.Frame(ctx); changed && frame != nil {
           sendFrame(frame) // your transport
       }
   }
   stream.End()
   if frame, changed := stream.Frame(ctx); changed && frame != nil {
       sendFrame(frame)
   }
   problems := stream.Problems()
   ```

### Verification

Push a multi-line program one byte or line at a time and confirm `changed` is
`true` only when the rendered HTML actually changes.

---

## How to tune the system prompt and frame rate

Guide the model's output with `PromptOptions` and control render frequency with
`Stream.FrameInterval`.

### Steps

1. Pass domain rules and one or two complete example programs to
   `Library.SystemPrompt`:

   ```go
   system := lib.SystemPrompt(openui.PromptOptions{
       Rules: []string{
           "Show amounts of money in euro.",
           "Prefer tables for more than four items.",
       },
       Examples: []string{
           `root = Stack([Card([CardHeader("Summary"), TextContent("€42,000", "large-heavy")])])`,
       },
   })
   ```

   Avoid changing `PromptOptions` per user if you rely on provider prompt
   caching: identical library + options always produce byte-identical prompt
   text.

2. Adjust `Stream.FrameInterval` before calling `SendSSE`:

   ```go
   stream := lib.NewStream()
   stream.FrameInterval = 200 * time.Millisecond // slower updates, less server work
   // Use -1 to send a frame on every chunk that changes the markup.
   ```

### Verification

Run `go run ./openui/cmd/example-openui -prompt` from a checkout of go-mx to
inspect a complete generated system prompt with an example attached.
