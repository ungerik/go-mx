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

New to `openui`? Start with the **[tutorial](../docs/openui/tutorial.md)**,
browse task-oriented **[how-to guides](../docs/openui/how-to.md)**, or read
the **[design explanation](../docs/openui/explanation.md)**. This README is
the package reference.

> [!NOTE]
> A program cannot load or change data of your application by itself yet; that is
> planned in [`PLAN.md`](PLAN.md). The display components were tested on 120
> answers from four hosted models. Forms and buttons were tested with programs
> written by hand, not with models yet, and small and local models and long
> conversations not at all.

It is a nested module, `unger.software/go-mx/openui`, so its one dependency, the
language implementation [openui-go](https://github.com/Aniket-508/openui-go),
only reaches programs that import it:

```bash
go get unger.software/go-mx unger.software/go-mx/openui
```

See it work from a checkout of this repository, without a model or an API key:

```bash
go run ./openui/cmd/example-openui
```

Then open `http://localhost:8080`. Pass `-prompt` to print the generated system
prompt and exit.

## Quick start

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
100 milliseconds (`DefaultFrameInterval`, tunable via `Stream.FrameInterval`).
A browser that reconnects makes a new request, so a handler that must not ask
the model twice stores the answer.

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

## Forms, buttons and state

`openui.Interactive()` is the display library with buttons, forms and inputs. Its
programs need a `Handler`, which keeps the state on your server:

```go
library := openui.Interactive()
handler, err := openui.NewHandler(openui.HandlerOptions{
	Library: library,
	Store:   store, // yours; openui.NewMemoryStore() for development
	Path:    "/openui",
	Authorize: func(r *http.Request, answerID string) (bool, error) {
		return userMaySee(r, answerID)
	},
	OnMessage: func(r *http.Request, m openui.Message) (mx.Component, error) {
		// A button sent something to the model: add m.ForModel() to the
		// conversation as the user's turn, and return the elements that
		// show m.Text and stream the next answer, with hx-swap-oob.
		return nextTurn(r, m.Text, m.ForModel())
	},
})
http.Handle("POST /openui", handler)
```

In the quick start above, three things change. The stream comes from
`handler.NewStream(answerID)`, where the id is yours and names the answer in the
store. The page loads two more scripts:

```go
hx.ScriptFromCDN, hx.ScriptSSEFromCDN, hx.ScriptIdiomorphFromCDN, openui.Script(),
```

And the element for the frames is `html.Div(openui.SwapFrames("ui"))`. To show a
stored answer again, the way the user left it, call
`handler.Render(ctx, answerID)`.

What happens then:

- Buttons and inputs are disabled until the answer is complete and stored.
- `@Set` and `@Reset` change variables of the interface, without asking the model.
  `@ToAssistant`, and a button without an action, call `OnMessage`.
- In a `Form`, a primary button checks the rules of the inputs first. Errors appear
  at the inputs, and the first wrong one gets the focus.
- An input bound to a variable, such as `Input("q", "Search", "text", null, $q)`,
  updates the rest of the interface while the user types. Its value is not among
  the values of its form; the program puts it into the message.
- What the user is typing, the focus and the cursor survive every update.

| Symbol | Behavior |
|--------|----------|
| `Interactive`, `InteractiveComponents` | The library and its components, like `Display` and `DisplayComponents`. |
| `NewHandler(HandlerOptions)` | An `http.Handler` for all interfaces. Everything but `CrossOrigin` is required. |
| `(*Handler).NewStream(answerID)` | A `Stream` whose `SendSSE` stores the program before the last frame. |
| `(*Handler).SaveProgram(ctx, answerID, program)` | Stores a program yourself, when you do not use `SendSSE`. Call it before sending the last frame. |
| `(*Handler).Render(ctx, answerID)` | The stored answer with its state. Check first that the user may see it. |
| `Store`, `Answer` | Two methods to implement. `SaveAnswer` replaces one exact `Version`, so that two events at once do not overwrite each other. |
| `Message`, `Event` | What a click sends. `Message.ForModel` writes the user's turn for the model, with the form values. |
| `DefineAction` | An action of yours that a button can run, `@AddToCart("sku-1", 2)`. |
| `(*Library).WithURLs(allow)` | A copy of the library whose programs may open the URLs `allow` accepts. Without it, none. |
| `Labels`, `ContextWithLabels` | Translations of the texts the package shows itself, and of the validation messages. |
| `Script`, `SwapFrames` | The script, and the attributes of the element that receives the frames. |

| Component | Signature |
|-----------|-----------|
| `Button` | `Button(label, action?, variant?, type?, size?)`. `variant`: `"primary"` (default) \| `"secondary"` \| `"tertiary"`. `type`: `"normal"` \| `"destructive"`. |
| `Buttons` | `Buttons(buttons, direction?)` |
| `Form` | `Form(name, buttons, fields?)` |
| `FormControl` | `FormControl(label, input, hint?)` |
| `Input` | `Input(name, placeholder?, type?, rules?, value?)`. `type`: `"text"` \| `"email"` \| `"number"` \| `"url"`. There is no password, on purpose. |
| `TextArea` | `TextArea(name, placeholder?, rows?, rules?, value?)` |
| `Select` | `Select(name, items, placeholder?, rules?, value?)` of `SelectItem(value, label)` |
| `RadioGroup` | `RadioGroup(name, items, rules?, value?)` of `RadioItem(label, description, value)` |
| `CheckBoxGroup` | `CheckBoxGroup(name, items, rules?, value?)` of `CheckBoxItem(label, description, name)` |
| `SwitchGroup` | `SwitchGroup(name, items, value?)` of `SwitchItem(label, description, name)` |
| `Slider` | `Slider(name, min, max, step?, rules?, value?)` |
| `DatePicker` | `DatePicker(name, rules?, value?)`, a date like `2026-03-31` |

The rules are `required`, `email`, `url`, `numeric`, `min`, `max`, `minLength`,
`maxLength` and `pattern`.

## API reference

### Library and prompts

| Symbol | Signature / type | Behavior |
|--------|------------------|----------|
| `Display` | `var Display func() *Library` | Returns the built-in display library (initialized once via `sync.OnceValue`). Root is `"Stack"`. Safe for concurrent use. |
| `DisplayComponents` | `func DisplayComponents() []Component` | Returns a fresh slice of the 17 components in `Display`, to add to, filter, or replace before calling `NewLibrary`. |
| `NewLibrary` | `func NewLibrary(root string, components ...Component) (*Library, error)` | Builds an immutable, concurrency-safe `*Library` in the order components are passed (which sets their order in the system prompt). `root` must name a renderable component in `components` (not a `DefineData` component). Any component can still be `root` at render time. |
| `PromptOptions` | `type PromptOptions struct { Preamble string; Examples []string; Rules []string }` | Customizes `Library.SystemPrompt`. `Preamble` replaces the opening paragraph (a replacement must still instruct the model to answer with a program only). `Examples` are complete sample programs. `Rules` are additional single-sentence rules appended after the built-in missing-component rule. |
| `(*Library).SystemPrompt` | `func (l *Library) SystemPrompt(opts PromptOptions) string` | Returns the deterministic system prompt (language rules, component signatures and descriptions, the missing-component rule, and `opts`). Identical inputs always produce identical text for provider prompt caching. |
| `(*Library).Render` | `func (l *Library) Render(ctx context.Context, program string) (mx.Component, []Problem)` | Renders a complete program (such as a stored answer) and returns its problems. Returns `nil` when nothing can render, with one problem having `Fatal: true`. |
| `(*Library).NewStream` | `func (l *Library) NewStream() *Stream` | Creates a `Stream` for one model answer. A `Stream` is not safe for concurrent use. |

### Components

| Symbol | Signature / type | Behavior |
|--------|------------------|----------|
| `Component` | `type Component struct` | Value representing a component a program can call. Created with `Define` or `DefineData` and passed to `NewLibrary`. |
| `(Component).Name` | `func (c Component) Name() string` | Returns the name programs call the component by. |
| `Define` | `func Define[P any](name, description string, render func(props P) mx.Component) Component` | Defines a renderable component whose positional arguments are the tagged exported fields of struct `P`, in declaration order. |
| `DefineData` | `func DefineData[P any](name, description string) Component` | Defines a data-only component (no markup of its own) used as a typed field in another component's props struct (e.g. `Col`, `Series`, `Slice`). Calling it as a renderable child produces a `render-error`. |

#### `Define` / `DefineData` validation rules

`NewLibrary` rejects a component with an error when any of these rules is
violated:

- Constructed without `Define`, `DefineData` or `DefineAction` (zero value).
- `name` does not match `^[A-Z][A-Za-z0-9_]*$`, is a duplicate, or is reserved in
  OpenUI Lang (such as `Query` or `Mutation`).
- `description` contains `\r` or `\n` (must be a single line).
- `P` is not a struct.
- An exported field has no `openui` tag (unless excluded with `openui:"-"`), or
  an unexported field has an `openui` tag.
- A tag name does not match `^[A-Za-z_][A-Za-z0-9_]*$`, repeats another field's
  tag name, or has a tag option other than `,optional`.
- A required field appears after an `,optional` field.
- A field has an unsupported Go type (see table below), uses `[]mx.Component`
  instead of `mx.Components`, uses an enum type with zero values, or uses a
  struct type that belongs to zero or more than one component in the library.

#### Supported prop field types

| Go field type | OpenUI Lang signature | JSON Schema | Notes |
|---------------|-----------------------|-------------|-------|
| `string` | `string` | `{"type":"string"}` | Scalar numbers/booleans are also accepted when computed and formatted as text. |
| `bool` | `boolean` | `{"type":"boolean"}` | |
| `float64` | `number` | `{"type":"number"}` | Non-finite values (`NaN`, `±Inf`) are rejected at render time. |
| `*float64` | `number \| null` | `anyOf: [number, null]` | `nil` for `null` or when omitted. Non-finite numbers are rejected. |
| `string` type with `EnumStrings() []string` (e.g. `go-enum`) | `"a" \| "b" \| …` | `{"type":"string","enum":[…]}` | Only listed values are accepted. |
| `mx.Component` | `A \| B \| …` (all renderable components) | `anyOf` refs to renderable components | Already rendered to `mx.Raw` markup; scalar values become `mx.Text`. |
| `mx.Components` | `(A \| B \| …)[]` | `array` of renderable components | Failing items are omitted without dropping sibling items. Use `mx.Components`, never `[]mx.Component`. |
| Props struct `Q` of another component in the library | `CompName` | `$ref` to `#/$defs/CompName` | `render` receives decoded `Q` directly instead of markup. |
| `any` | `string \| number \| boolean \| null` | `anyOf: [string, number, boolean, null]` | `string`, `float64`, `bool`, or `nil`. |
| `openui.Action` | `ActionExpression` | `$ref` | What a click does. Put `Attribs()` on a `<button>`, or use `Link()`. Not in a list. |
| `openui.Field[T]`, `T` one of `string`, `float64`, `bool`, `map[string]bool` | `$binding<…>` | type of `T` | The value of an input. The tag has to be `"value,optional"`, and the component needs a `string` with the tag `"name"`. |
| `openui.Rules` | `{required?: boolean, …}` | `object` | The validation rules. The tag has to be `"rules,optional"`. |
| `openui.Control` | `Input \| …` (all components with a `Field`) | `anyOf` refs | An input for a component that labels it. |
| `[]T` (including nested slices like `[][]any`) | `T[]` | `{"type":"array","items":…}` | Element `T` can be any supported type above. |

To reject semantically invalid prop combinations (such as mismatched series and
label counts), return `mx.NewErrElement(mx.FormMessage("…"))` from `render`.
Its text becomes the `Problem.Message` shown to the model. Any other error — or
a panic — is reported via `mx.ReportError` (at most once per component name
while streaming) and replaced with the generic message
`"the component could not be rendered"`.

### Streaming

| Symbol | Signature / type | Behavior |
|--------|------------------|----------|
| `DefaultFrameInterval` | `const DefaultFrameInterval = 100 * time.Millisecond` | Default minimum interval between frames in `Stream.SendSSE` when `Stream.FrameInterval == 0`. |
| `Stream.FrameInterval` | `time.Duration` | Minimum interval between frames in `SendSSE`. `0` uses `DefaultFrameInterval`; a negative value sends a frame for every chunk that changes the rendered output. |
| `(*Stream).Push` | `func (s *Stream) Push(chunk string)` | Appends the next chunk of program text (split at any byte boundary). No-op after `End()` or once the 1 MiB program cap is reached (trims to a valid UTF-8 rune boundary). |
| `(*Stream).End` | `func (s *Stream) End()` | Marks the program complete, clears streaming `lastGood` cache, and resolves any declared `Query` effects with `tool-not-found` (preserving their default values). Idempotent. |
| `(*Stream).Text` | `func (s *Stream) Text() string` | Returns the accumulated program text (up to the 1 MiB cap), suitable for storing and re-rendering with `Library.Render`. |
| `(*Stream).Frame` | `func (s *Stream) Frame(ctx context.Context) (frame mx.Component, changed bool)` | Renders the current program state and reports whether the resulting markup differs from the previous call. Returns `nil` while nothing can render or when the finished answer contains no renderable program. The returned `mx.Component` is finished `mx.Raw` markup that can be rendered multiple times. |
| `(*Stream).Problems` | `func (s *Stream) Problems() []Problem` | Returns deduplicated problems (at most 100) after `End()`, or `nil` while streaming. Call `Frame` before `Problems` so render-time problems are included. |
| `(*Stream).SendSSE` | `func (s *Stream) SendSSE(ctx context.Context, response *mx.SSEResponse, event string, chunks iter.Seq2[string, error]) error` | Consumes `chunks`, batches arrivals between `FrameInterval` ticks (flushing early above 64 KiB), and sends each changed frame on `event`. Returns on `chunks` error, `ctx.Err()`, or `response.Send` error (leaving prior frames on the page without calling `End()`). On a nil return, `End()` and the final frame have been sent and `Problems()` is ready. |

### Problems

| Symbol | Signature / type | Behavior |
|--------|------------------|----------|
| `Problem` | `type Problem struct` | Describes one mistake in a program. Fields: `Code`, `Statement`, `Component`, `Path`, `Message`, `Hint` (`string`), `Fatal` (`bool`), `Warning` (`bool`). Texts are for the model and may quote program source — never treat them as trusted HTML or end-user prose. |
| `FormatProblems` | `func FormatProblems(problems []Problem) string` | Formats problems one per line in the OpenUI Lang specification format (`statementOrComponent: [code] message …`), ready to send back to the model for correction. |

## The display library

`openui.Display()` registers these 17 components (14 renderable, 3 data) with
root `"Stack"`. `openui.DisplayComponents()` returns them as a slice to extend,
filter, or replace.

| Component | Signature | Defaults & notes |
|-----------|-----------|------------------|
| `Stack` | `Stack(children, direction?, gap?, align?, justify?, wrap?)` | `direction`: `"column"` (default) \| `"row"`. `gap`: `"none"` \| `"xs"` \| `"s"` \| `"m"` (default) \| `"l"` \| `"xl"`. `align`: `"start"` \| `"center"` \| `"end"` \| `"stretch"` \| `"baseline"`. `justify`: `"start"` \| `"center"` \| `"end"` \| `"between"`. `wrap`: `boolean`. Rows auto-wrap on small screens and when holding cards, charts, or tables. |
| `Card` | `Card(children, variant?)` | `variant`: `"card"` (default, framed) \| `"sunk"` (recessed `bg-muted`) \| `"clear"` (borderless, no padding). |
| `CardHeader` | `CardHeader(title, subtitle?)` | Title and optional muted subtitle inside a card or section. |
| `TextContent` | `TextContent(text, size?)` | Plain text only (no Markdown); preserves whitespace and indentation (`whitespace-pre-wrap`). `size`: `"small"` \| `"default"` (default) \| `"large"` \| `"small-heavy"` \| `"large-heavy"`. |
| `Callout` | `Callout(variant, title, description?)` | `variant` (required): `"info"` \| `"success"` \| `"warning"` \| `"error"` \| `"neutral"`. Uses `role="note"` (not `role="alert"`) so screen readers do not re-announce it on every streaming frame. |
| `TagBlock` | `TagBlock(tags)` | `tags: string[]` rendered as a wrapping row of secondary `shadcn.Badge` elements. |
| `Separator` | `Separator()` | Horizontal `shadcn.Separator`. |
| `Table` | `Table(columns, rows)` | `columns: Col[]`, `rows: (string \| number \| boolean \| null)[][]`. Every row must have exactly `len(columns)` cells (`null` renders empty). Tables with ≥2 columns and ≥1 row emit both a `<table>` and a `<dl>` record list switched by CSS `@container` queries so narrow containers never clip columns. Cells >16 runes wrap; shorter cells stay `nowrap`. |
| `Col` *(data)* | `Col(label, type?)` | Column definition for `Table`. `type`: `"string"` (default) \| `"number"` (right-aligned with `tabular-nums`). |
| `BarChart` | `BarChart(labels, series, variant?)` | `labels: string[]`, `series: Series[]`, `variant`: `"grouped"` (default) \| `"stacked"`. Requires ≥1 label, ≥1 series, and `len(series.values) == len(labels)`. |
| `LineChart` | `LineChart(labels, series, variant?)` | `variant`: `"linear"` \| `"natural"` \| `"step"`. Draws data dots and tooltips. Same length requirements as `BarChart`. |
| `AreaChart` | `AreaChart(labels, series, variant?)` | `variant`: `"linear"` \| `"natural"` \| `"step"`. Same length requirements as `BarChart`. |
| `RadarChart` | `RadarChart(labels, series)` | Requires ≥3 labels and ≥1 series with `len(series.values) == len(labels)`. |
| `Series` *(data)* | `Series(category, values)` | `values: (number \| null)[]`. `null` becomes `math.NaN()` and renders as a gap while keeping its label. |
| `PieChart` | `PieChart(slices, variant?)` | `slices: Slice[]`, `variant`: `"pie"` (default) \| `"donut"` (inner cutout 0.6). Requires ≥1 slice; negative values are rejected. |
| `RadialChart` | `RadialChart(slices, max?)` | `slices: Slice[]`, `max: number` (default `100`; negative rejected). Values above `max` fill the ring. |
| `Slice` *(data)* | `Slice(category, value)` | Named non-negative value for `PieChart` or `RadialChart`. |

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

Treat every prop as text a stranger wrote. go-mx escapes it as content and in
attributes, but a prop used as a URL, in a `style` attribute or in a script needs
a check of its own.

A button of your own takes an `openui.Action`, and an input an `openui.Field`:

```go
type ratingProps struct {
	Name  string                `openui:"name"`
	Value openui.Field[float64] `openui:"value,optional"`
}

rating := openui.Define("Rating", "Rating from 1 to 5", func(p ratingProps) mx.Component {
	return shadcn.Input(append(p.Value.Attribs(),
		html.Type("number"), html.Min(1), html.Max(5), html.Value(p.Value.Value()),
	)...)
})
```

And `DefineAction` lets a button run something in your application:

```go
type cartProps struct {
	Article string  `openui:"article"`
	Count   float64 `openui:"count"`
}

addToCart := openui.DefineAction("AddToCart", "Puts an article into the cart",
	func(r *http.Request, event openui.Event, p cartProps) (mx.Component, error) {
		// The model wrote the arguments and the label of the button, so check
		// both the article and the user.
		return nil, cart.Add(r.Context(), p.Article, int(p.Count))
	})
```

## When the model makes mistakes

A mistake removes the smallest part it affects, and the rest renders.
`Stream.Problems` lists what went wrong once the answer is complete, each
problem once and at most 100; `FormatProblems` writes the list for the model,
to ask for a correction:

```text
map: [unknown-component] Unknown component "WorldMap" …
visits: [render-error] series "Visits" has 3 values for 5 labels
```

### Problem codes

In addition to the OpenUI Lang specification codes (`unknown-component`,
`missing-required`, `null-required`, `type-mismatch`, `excess-args`,
`render-error`, `parse-failed`, `tool-not-found`) and `openui-go`'s limit codes
(`too-deep`, `too-large`), this package emits:

| Code | Meaning |
|------|---------|
| `unresolved-reference` | A statement name is referenced but never defined, or references itself. |
| `unused-statement` | A defined statement is unreachable from `root` (suppressed if an earlier error dropped a component before its arguments were checked). |
| `not-allowed` | An `@OpenUrl` has a URL that `Library.WithURLs` refuses; its button is disabled. |
| `incomplete` | The finished program ends mid-statement (trailing prose after a complete program is tolerated). |
| `too-large` | Either the input exceeded 1 MiB (`programTooLarge`) or the rendered frame exceeded a per-frame budget (`frameTooLarge`). |

- When nothing renders at all (for example because the model answered in prose
  or the root component failed), `Stream.Frame` returns `nil`, `Stream.Text`
  holds the raw answer, and exactly one problem has `Fatal: true` (never
  dropped by the 100-problem cap).
- While the answer is arriving, a component whose data is incomplete keeps its
  last good markup, and `Stream.Problems` returns `nil`.
- A component that panics or returns an error is left out. The error goes to
  `mx.ReportError` (also while streaming, the first error of each component
  name); the model only learns `"the component could not be rendered"`, unless
  the error is an `mx.FormMessage`.

## Safety and limits

- **Escaping and type checking:** all text is escaped by go-mx's writer, and
  arguments are checked against the library schema and decoded into typed Go
  props.
- **No URL without your consent:** no component loads a URL, and `@OpenUrl` opens
  only what `Library.WithURLs` accepts. A model misled by text it has read could
  otherwise exfiltrate conversation data in a URL.
- **Actions stay on the server:** the browser gets a token for each button, and
  the handler looks up in the stored program what it does. Requests from other
  sites are refused, and `Authorize` decides whose answer it is.
- **Form values are the user's:** a user can send any value, whatever the inputs
  offer, and an input can ask for anything the model thinks of. Treat
  `Event.FormState` like any other request data.
- **Queries and mutations never run:** a `Query` keeps its default values and
  emits `tool-not-found`; a `Mutation` does nothing.
- **Hard bounds:**

| Limit | Value |
|-------|-------|
| Program input text | 1 MiB (cut off on a UTF-8 rune boundary) |
| Rendered components per frame | 4,096 |
| Data list values per frame (table cells, chart points, …) | 20,000 |
| Total text passed to component props per frame | 4 MiB |
| Total rendered markup per frame | 4 MiB |
| Total bytes written across nesting levels per frame | 16 MiB |
| Container wrapper allowance when inner budget is full | 4,096 bytes |
| Request of a click or an input | 256 KiB |
| Stored state per answer | 1 MiB |
| Steps of one click that send or open something | 10 |
| Time per frame to work out what its buttons do | 1 second |
| Deduplicated problems returned by `Stream.Problems` | 100 (fatal problem always retained) |

## Related documentation

- **[openui docs index](../docs/openui/index.md)** — overview of all `openui`
  documentation.
- **[Tutorial: Build a streaming OpenUI interface](../docs/openui/tutorial.md)**
  — step-by-step from an empty Go module to a live streaming UI.
- **[How-to guides](../docs/openui/how-to.md)** — production Tailwind setup,
  custom components, SSE streaming, error correction, and stored answers.
- **[Explanation: Why `openui` renders on the server](../docs/openui/explanation.md)**
  — architecture, security boundaries, fault isolation, and trade-offs.
- **[Roadmap (`PLAN.md`)](PLAN.md)** — planned steps toward full OpenUI Lang
  support (images/Markdown, multi-turn conversations, live
  queries/mutations).
