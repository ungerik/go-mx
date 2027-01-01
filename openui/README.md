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
> Live queries and mutations are planned in [`PLAN.md`](PLAN.md). Today a
> button can call an action you register with `DefineAction`.
> The display components were tested on 120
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

Then open `http://localhost:8080` and choose **Help me plan a team lunch** to try
the sliders and form. Pass `-prompt` to print the `Interactive` system prompt
with a sample answer and exit.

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

`openui.Interactive()` adds buttons, forms and inputs to the display library.
Create one `Handler` to keep the state of all answers on your server.
Supply your own `store`, permission check and function to start the next turn.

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
if err != nil {
	log.Fatal(err)
}
http.Handle("POST /openui", handler)
```

Make four changes to the quick start above.

1. Use the handler's `library` for `library.SystemPrompt`. The prompt from
   `openui.Display()` leaves out the inputs, buttons and bindings.
2. Use `handler.NewStream(answerID)` with a unique ID for each answer.
3. Add Idiomorph and `openui.Script()` to the page head.
4. Put `openui.SwapFrames("ui")` on a child of the element with the SSE
   connection. Each needs its own `hx-ext` attribute.

```go
scripts := mx.Components{
	hx.ScriptFromCDN, hx.ScriptSSEFromCDN, hx.ScriptIdiomorphFromCDN, openui.Script(),
}
frames := html.Div(
	hx.Ext("sse"), hx.SSEConnect("/answer?question=…"), hx.SSEClose("done"),
	html.Div(openui.SwapFrames("ui")),
	html.Div(html.Role("alert"), hx.SSESwap(mx.SSEEventError)),
)
```

Use `scripts` in `html.Document.HeadCustom` and `frames` in the body. To restore
an answer, check that the user may see it, then call `handler.Render(ctx, answerID)`.

- The handler enables controls after saving the complete answer. A button
  whose only action opens an allowed URL becomes a plain link when the
  answer is complete, even without a handler.
- `@Set` and `@Reset` change variables of the interface, without asking the model.
  `@ToAssistant` calls `OnMessage`. A button without an action sends its label.
- Rules run only inside a `Form`. A primary button checks them before sending
  a message or calling an application action. A button that only changes state
  or opens a URL skips validation, as do secondary and tertiary buttons.
  Errors appear at the inputs and the first invalid input gets focus.
- An input bound to a variable, such as `Input("q", "Search", "text", null, $q)`,
  updates the interface as the user types. Its form sends the value it showed
  at the time of the click, even if the action resets the variable.
- If an input cannot show the program's value, the form uses what it shows
  for validation and submission. An unknown choice, an invalid date or number,
  and a cleared number count as empty. A slider uses the nearest available step.
  One known exception affects validation. For a shared variable or a bound
  `CheckBoxGroup`, `required` can pass with no visible choice. The form still
  sends what each input shows.
- The script sends one request at a time per interface. A queued click keeps
  the values from that click. A double click sends a message once but can
  increment a counter twice. Updates leave inputs with unsent edits alone.

### Handler, storage and messages

| Symbol | Behavior |
|--------|----------|
| `Interactive() *Library`, `InteractiveComponents() []Component` | The display library plus 12 renderable components and four data components, or a fresh slice of all 33 components. |
| `NewHandler(opts HandlerOptions) (*Handler, error)` | Requires `Library`, `Store`, `Path` beginning with a slash, `Authorize` and `OnMessage`. Optional `CrossOrigin` configures Go's `http.CrossOriginProtection`. |
| `(*Handler).ServeHTTP(w, r)` | Accepts POST requests. Checks the origin and calls `Authorize` before loading the answer. A denied or missing answer returns 404. |
| `(*Handler).NewStream(answerID string) *Stream` | `SendSSE` stores the program before the last frame. |
| `(*Handler).SaveProgram(ctx, answerID, program) error` | Replaces the program and clears any previous state for this ID. Without `SendSSE`, call it before sending the last frame. |
| `(*Handler).Render(ctx, answerID) (mx.Component, []Problem, error)` | Returns the restored interface (nil if nothing renders), program problems and any error loading or restoring the answer. The caller checks access. |
| `Store.LoadAnswer(ctx context.Context, answerID string) (Answer, error)` | Return an error wrapping `ErrAnswerNotFound` for an unknown ID. Both store methods must be safe for concurrent use. |
| `Store.SaveAnswer(ctx context.Context, answerID string, answer Answer, replaces int64) error` | If `replaces` is zero, insert or overwrite. Otherwise replace only that version atomically. If absent or changed, return an error wrapping `ErrAnswerChanged`. |
| `Answer` | `Program string` holds the source, `State json.RawMessage` is opaque and may be nil, and `Version int64` is nonzero and changes with each update. |
| `NewMemoryStore() Store` | Keeps every answer in memory without a limit for the life of the process. For development and tests. |
| `Event` | `AnswerID string`, `Form string` (empty outside a form) and `FormState json.RawMessage`. Inside a form the JSON contains only that form, including bound inputs, e.g. `{"order":{"drink":{"value":"tea","componentType":"input"}}}`. Outside a form it includes the answer's variables and fields. |
| `Message` | Embeds `Event`. `Text string` is the message or button label to display. `Context json.RawMessage` is optional extra data for the model. |
| `Message.ForModel() string` | Formats the user's turn with the text, form values and optional context. |
| `(*Library).WithURLs(allow func(context.Context, *url.URL) bool) *Library` | Returns a copy that allows `@OpenUrl` for URLs the callback accepts. The default allows none. |
| `Script() *mx.Element`, `SwapFrames(event string) []mx.Attrib` | The inline script for htmx 2 and Idiomorph, and the attributes of the child receiving the named SSE event. |

The handler saves changed state before calling `OnMessage` or an application
action. It retries version conflicts up to five attempts in total. An unresolved
conflict (409) or state over 1 MiB (413) also goes to `mx.ReportError`.

### Labels

`ContextWithLabels(ctx, labels)` sets request-specific text.
`LabelsFromContext(ctx)` fills missing fields from `DefaultLabels`, then uses
English. Set `DefaultLabels` at startup, before rendering.

| Field of `Labels` | When it is used |
|-------------------|-----------------|
| `Changed string` | The handler can no longer identify the clicked button. |
| `Failed string` | A request failed or the action failed without a message for the user. |
| `Partly string` | A click changed state, sent a message, ran an action or requested a URL before a later step failed, or the component returned by the application failed to render. Any user message from the error appears first. Repeating the click can repeat the effect. |
| `Choose string` | First option of a `Select` without a placeholder. |
| `Validation func(message string) string` | Translates validation messages. Nil after fallback leaves them unchanged. |

### Interactive components

| Component | Signature |
|-----------|-----------|
| `Button` | `Button(label, action?, variant?, type?, size?)`. `variant` is `"primary"` (default), `"secondary"` or `"tertiary"`. `type` is `"normal"` or `"destructive"`. `size` is `"extra-small"`, `"small"`, `"medium"` (default) or `"large"`. |
| `Buttons` | `Buttons(buttons, direction?)` with `"row"` (default) or `"column"`. |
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
| `NewLibrary` | `func NewLibrary(root string, components ...Component) (*Library, error)` | Builds an immutable, concurrency-safe library in prompt order. The suggested root must be a component made with `Define`. A program can use any renderable component as its root. Data components and actions have no markup of their own. |
| `PromptOptions` | `type PromptOptions struct { Preamble string; Examples []string; Rules []string }` | Customizes `Library.SystemPrompt`. `Preamble` replaces the opening paragraph (a replacement must still instruct the model to answer with a program only). `Examples` are complete sample programs. `Rules` are additional single-sentence rules appended after the built-in missing-component rule. |
| `(*Library).SystemPrompt` | `func (l *Library) SystemPrompt(opts PromptOptions) string` | Returns the deterministic system prompt (language rules, component signatures and descriptions, the missing-component rule, and `opts`). Identical inputs always produce identical text for provider prompt caching. |
| `(*Library).Render` | `func (l *Library) Render(ctx context.Context, program string) (mx.Component, []Problem)` | Renders a complete program (such as a stored answer) and returns its problems. Returns `nil` when nothing can render, with one problem having `Fatal: true`. |
| `(*Library).NewStream` | `func (l *Library) NewStream() *Stream` | Creates a `Stream` for one model answer. A `Stream` is not safe for concurrent use. |

### Components

| Symbol | Signature / type | Behavior |
|--------|------------------|----------|
| `Component` | `type Component struct` | A component a program can call. Pass the result of `Define`, `DefineData` or `DefineAction` to `NewLibrary`. |
| `(Component).Name` | `func (c Component) Name() string` | Returns the name programs call the component by. |
| `Define` | `func Define[P any](name, description string, render func(props P) mx.Component) Component` | Defines a renderable component whose positional arguments are the tagged exported fields of struct `P`, in declaration order. |
| `DefineData` | `func DefineData[P any](name, description string) Component` | Defines a data-only component (no markup of its own) used as a typed field in another component's props struct (e.g. `Col`, `Series`, `Slice`). Calling it as a renderable child produces a `render-error`. |
| `DefineAction` | `func DefineAction[P any](name, description string, run func(r *http.Request, event Event, params P) (mx.Component, error)) Component` | Defines an application action such as `@AddToCart("sku-1", 2)`. Like `OnMessage`, the callback can return nil or markup with `hx-swap-oob`. |

#### Component validation rules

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
- A component with a `Field` lacks a required string tagged `openui:"name"`.
  A `Control` needs at least one renderable input with a `Field` in the library.
- A `DefineData` component has a `Field`, `Rules` or `Control` field.
- A `DefineAction` argument is anything except plain data (the scalar types
  below, including enums, `*float64` and `any`, or slices of them).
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
| `[]T` (including nested slices like `[][]any`) | `T[]` | `{"type":"array","items":…}` | Slices cannot hold `Action`, `Field`, `Rules` or `Control` directly. |

To reject semantically invalid prop combinations (such as mismatched series and
label counts), return `mx.NewErrElement(mx.FormMessage("…"))` from `render`.
Its text becomes the `Problem.Message` shown to the model. An error without
an `mx.UserMessage` is reported via `mx.ReportError` (at most once per
component name while streaming) and replaced with the generic message
`"the component could not be rendered"`.

#### Rendering custom buttons and inputs

`Field[T]` takes a `FieldValue` type from the table above. A zero `Field` or
`Action` renders disabled. The [examples below](#your-own-components) show how
to use these methods.

| Member | Use |
|--------|-----|
| `Action.Link() (href string, ok bool)` | Render an anchor if the only step opens an allowed URL. This also works without a handler. |
| `Action.Attribs() []mx.Attrib` | Put these attributes on the button, including its type and either the action token or `disabled`. |
| `Field.Value() T`, `Field.IsSet() bool` | Read the entered or initial value. Check `IsSet` to distinguish a missing value from zero. |
| `Rules.Required bool`, `Field.Required() bool` | Whether the program requests a value. The handler checks the rules inside a form. |
| `Field.Attribs() []mx.Attrib` | Apply to a single input, textarea or select. Supply its value separately. |
| `Field.Choices(values ...string)` | Register the available values. Required for `Field[map[string]bool]` so unchecked options count as false. |
| `Field.GroupAttribs() []mx.Attrib`, `Field.Name() string` | Apply the attributes to a group of options and supply its role. `Name` is the generated name shared by the options. |
| `Field.OptionAttribs(value string) []mx.Attrib`, `Field.OptionID(value string) string` | Apply to each radio button or checkbox and use its ID for the label. |
| `Field.Error() string`, `Field.ErrorID() string` | Show a nonempty error in an element with this ID. Inside a `Control`, the wrapper gets the error instead. |
| `Control.Component`, `Control.ID`, `Control.Group`, `Control.Required` | Render the embedded `mx.Component`. Use `ID` for the label's `for` attribute unless `Group` is true. Mark required inputs. |
| `Control.LabelID() string`, `Control.HintID() string`, `Control.ErrorID() string` | Give these IDs to the label, optional hint and message from `Control.Error`. |

### Streaming

| Symbol | Signature / type | Behavior |
|--------|------------------|----------|
| `DefaultFrameInterval` | `const DefaultFrameInterval = 100 * time.Millisecond` | Default minimum interval between frames in `Stream.SendSSE` when `Stream.FrameInterval == 0`. |
| `Stream.FrameInterval` | `time.Duration` | Minimum interval between frames in `SendSSE`. `0` uses `DefaultFrameInterval`; a negative value sends a frame for every chunk that changes the rendered output. |
| `(*Stream).Push` | `func (s *Stream) Push(chunk string)` | Appends the next chunk of program text (split at any byte boundary). No-op after `End()` or once the 1 MiB program cap is reached (trims to a valid UTF-8 rune boundary). |
| `(*Stream).End` | `func (s *Stream) End()` | Marks the program complete, clears streaming `lastGood` cache, and resolves any declared `Query` effects with `tool-not-found` (preserving their default values). Idempotent. |
| `(*Stream).Text` | `func (s *Stream) Text() string` | Returns the accumulated program text (up to the 1 MiB cap), suitable for storing and re-rendering with `Library.Render`. |
| `(*Stream).Frame` | `func (s *Stream) Frame(ctx context.Context) (frame mx.Component, changed bool)` | Renders the current program state and reports whether the resulting markup differs from the previous call. Returns `nil` while nothing can render or when the finished answer contains no renderable program. A handler wraps the markup in an element for the script. |
| `(*Stream).Problems` | `func (s *Stream) Problems() []Problem` | Returns deduplicated problems (at most 100) after `End()`, or `nil` while streaming. Call `Frame` before `Problems` so render-time problems are included. |
| `(*Stream).SendSSE` | `func (s *Stream) SendSSE(ctx context.Context, response *mx.SSEResponse, event string, chunks iter.Seq2[string, error]) error` | Batches chunks and sends changed frames on `event`. Returns errors from the chunk source, context, response or `Handler.SaveProgram`. Saving happens after `End()`. If it fails, the interactive frame is never sent. On success `Problems()` is ready. |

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
if err != nil {
	log.Fatal(err)
}
```

Treat every prop as text a stranger wrote. go-mx escapes it as content and in
attributes, but a prop used as a URL, in a `style` attribute or in a script needs
a check of its own.

A custom button takes an `openui.Action`. Use a link when the only step opens
an allowed URL. A custom number input needs `IsSet` so it can start empty and
the user can clear it.

```go
type linkButtonProps struct {
	Label  string        `openui:"label"`
	Action openui.Action `openui:"action,optional"`
}

linkButton := openui.Define("LinkButton", "Button styled as a link", func(p linkButtonProps) mx.Component {
	if href, ok := p.Action.Link(); ok {
		return html.A(html.HRef(href), html.TargetBlank, html.Rel("noopener", "noreferrer"), p.Label)
	}
	return shadcn.Button(shadcn.ButtonLink, "", p.Action.Attribs(), p.Label)
})

type ratingProps struct {
	Name  string                `openui:"name"`
	Rules openui.Rules          `openui:"rules,optional"`
	Value openui.Field[float64] `openui:"value,optional"`
}

rating := openui.Define("Rating", "Rating from 1 to 5", func(p ratingProps) mx.Component {
	attrs := append(p.Value.Attribs(), html.Type("number"), html.Min(1), html.Max(5))
	if p.Value.IsSet() {
		attrs = append(attrs, html.Value(p.Value.Value()))
	}
	input := shadcn.Input(attrs...)
	if message := p.Value.Error(); message != "" {
		return html.Div(input, shadcn.FieldError(html.ID(p.Value.ErrorID()), message))
	}
	return input
})

components := append(openui.InteractiveComponents(), linkButton, rating)
library, err := openui.NewLibrary("Stack", components...)
if err != nil {
	log.Fatal(err)
}
```

`DefineAction` lets a button run application code. Here the application supplies
`add`, which checks access to the cart and the article before adding anything.

```go
type cartProps struct {
	Article string  `openui:"article"`
	Count   float64 `openui:"count"`
}

func cartAction(add func(*http.Request, string, int) error) openui.Component {
	return openui.DefineAction("AddToCart", "Puts 1 to 10 units of an article into the cart",
		func(r *http.Request, event openui.Event, p cartProps) (mx.Component, error) {
			if p.Count < 1 || p.Count > 10 || p.Count != float64(int(p.Count)) {
				return nil, mx.FormMessage("Choose a whole number from 1 to 10.")
			}
			return nil, add(r, p.Article, int(p.Count))
		})
}
```

Pass the returned component to `NewLibrary` alongside the interactive components.
See [How to register an application action](../docs/openui/how-to.md#how-to-register-an-application-action).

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
`render-error`, `runtime-error`, `parse-failed`, `tool-not-found`) and `openui-go`'s limit codes
(`too-deep`, `too-large`), this package emits:

| Code | Meaning |
|------|---------|
| `unresolved-reference` | A statement name is referenced but never defined, or references itself. |
| `unused-statement` | A defined statement is unreachable from `root` (suppressed if an earlier error dropped a component before its arguments were checked). |
| `not-allowed` | An `@OpenUrl` has a URL that `Library.WithURLs` refuses; its button is disabled. |
| `incomplete` | The finished program ends mid-statement (trailing prose after a complete program is tolerated). |
| `too-large` | The program exceeded 1 MiB, a frame exceeded a budget, or a button exceeded 10 messages, URLs and application actions combined. The last case disables that button. |

- When nothing renders at all (for example because the model answered in prose
  or the root component failed), `Stream.Frame` returns `nil`, `Stream.Text`
  holds the raw answer, and exactly one problem has `Fatal: true` (never
  dropped by the 100-problem cap).
- While the answer is arriving, a component whose data is incomplete keeps its
  last good markup, and `Stream.Problems` returns `nil`.
- A component that panics or returns an error is left out. The model receives
  the text from `mx.UserMessage` if available. Otherwise the model gets
  `"the component could not be rendered"` and the hidden error goes to
  `mx.ReportError`.

## Safety and limits

- **Escaping and type checking:** all text is escaped by go-mx's writer, and
  arguments are checked against the library schema and decoded into typed Go
  props.
- **No URL without your consent:** no component loads a URL, and `@OpenUrl` opens
  only what `Library.WithURLs` accepts. A model misled by text it has read could
  otherwise exfiltrate conversation data in a URL.
- **Actions stay on the server.** A button that only opens an allowed URL is
  a plain link. For other buttons the browser sends a token and the handler
  looks up the action in the stored program. The handler checks the origin
  and calls `Authorize` to decide who may use the answer.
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
  SSE streaming, stored answers, forms, custom actions, links and translations.
- **[Explanation: Why `openui` renders on the server](../docs/openui/explanation.md)**
  — architecture, security boundaries, fault isolation, and trade-offs.
- **[Roadmap (`PLAN.md`)](PLAN.md)** — planned steps toward full OpenUI Lang
  support (images/Markdown, multi-turn conversations, live
  queries/mutations).
