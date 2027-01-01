# go-mx

[![Go Reference](https://pkg.go.dev/badge/unger.software/go-mx.svg)](https://pkg.go.dev/unger.software/go-mx)
[![Go Report Card](https://goreportcard.com/badge/unger.software/go-mx)](https://goreportcard.com/report/unger.software/go-mx)
[![Go version](https://img.shields.io/github/go-mod/go-version/ungerik/go-mx)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

> [!IMPORTANT]
> **New import path: `unger.software/go-mx`**.
> Earlier commits are `github.com/ungerik/go-mx`. The code stays in this GitHub repository;
> replace the old path in your imports and `go.mod`.

go-mx builds HTML in Go. Every HTML element is a Go function call, and calls
compose into a tree of components. Rendering walks the tree and writes HTML,
escaping text and attribute values and checking structural validity as it goes.

No templates and no separate template language: markup is ordinary Go, so it
composes and refactors with the rest of your code.

For the *why* — server-rendered HTML versus the SPA default, an honest
advantages-vs-disadvantages overview, and the use cases go-mx is built for —
see [docs/why-go-mx.md](docs/why-go-mx.md).

## Documentation

- **[Documentation site](https://ungerik.github.io/go-mx/)** — overview, the
  `html`, `shadcn`, `shadcn/magicui`, `hx` and `openui` tutorials and how-to
  guides, the public knowledge layer guide, every package README, the rendered
  component gallery and static snapshots of the example servers. Rendered by
  go-mx itself from the Markdown in [`docs/`](docs/) and the READMEs by
  [`tools/gen-docs-site`](tools/gen-docs-site/main.go), and deployed to GitHub
  Pages from CI.
- **[Component gallery](https://ungerik.github.io/go-mx/shadcn/gallery/)** — every
  ported shadcn/ui and Magic UI component shown next to its Go source. Built by
  [`cmd/shadcn-gallery`](cmd/shadcn-gallery/README.md), which also serves it
  locally.
- **[`html` package](html/README.md)** — the core HTML vocabulary: elements,
  attributes, typed keyword enums, and the `html/entity` character set.
- **[`shadcn` package](shadcn/README.md)** — the shadcn/ui port: full component
  reference and design notes.
- **[`shadcn/magicui` package](shadcn/magicui/README.md)** — the Magic UI port:
  animated components and effects on shadcn's tokens, driven by CSS alone.
- **[`openui` package](docs/openui/index.md)** — LLM-generated OpenUI Lang
  interfaces rendered on the server with `shadcn` components while streaming
  (tutorial, how-to guides, explanation, and
  [package reference](openui/README.md)).
- **[API reference](https://pkg.go.dev/unger.software/go-mx)** on pkg.go.dev.
- **[CHANGELOG.md](CHANGELOG.md)** — what changed in each release. go-mx is
  at v0 (the first release is v0.1.0), so the API may still change.
- **[TODOS.md](TODOS.md)** — deferred work by area and priority (the
  shadcn/ui port build order is in [shadcn/TODOS.md](shadcn/TODOS.md)).
- **[V1-AUDIT.md](V1-AUDIT.md)** — what changes before go-mx tags v1.0.0
  and freezes its API.

## Install

```sh
go get unger.software/go-mx
```

Requires Go 1.27 or newer.

## Example

```go
package main

import (
	"fmt"

	. "unger.software/go-mx/html"
)

func main() {
	page := Div(Class("greeting"),
		H1("Hello, world"),
		P("Built with go-mx."),
	)
	fmt.Println(page) // *mx.Element implements fmt.Stringer
}
```

For streaming output or serving over HTTP, render a `Component` into an
`mx.Writer` with `Component.Render(ctx, writer)`, or use
`mx.ComponentHTTPHandler`.

## Packages

- **`mx`** (root) — core abstractions: `Component` (anything that renders),
  `Element`, `Attrib`, `Writer`, and `CheckedWriter` (escaping, structural
  validation, optional indentation). Plus conditional rendering (`If`,
  `ForEach`), struct-reflection helpers, and `ReflectFormHandler` (see
  below).
- **`html`** — HTML5 element and attribute constructors: `html.Div`,
  `html.Span`, `html.Class`, `html.ID`, and the rest of the HTML5 surface,
  with typed keyword enums that validate at render time and numeric
  attribute constructors that format Go values for you. Provides
  `html.FieldDecider` for plain-HTML form rendering. The
  [`html/entity`](html/entity) subpackage adds named character references
  (`entity.Copyright`, `entity.Heart`, …).
- **`svg`** — SVG element and attribute constructors, mapped the same way as
  `html`: `xmlns` namespace handling, spec-typed numeric attribute values, and
  typed keyword enums. Use `svg.Root` for a standalone document or `svg.SVG`
  for inline `<svg>`. See [svg/README.md](svg/README.md).
- **`xml`** — generic XML markup: `xml.Element`/`xml.EmptyElement` and
  `xml.Attrib` take any name (XML has no fixed vocabulary), with `…NS`
  namespace-prefix shortcuts, plus the XML-specific constructs `xml.Comment`,
  `xml.CDATA`, `xml.ProcInst`, `xml.Declaration`/`xml.Decl` and `xml.Doctype`,
  and an `xml.Document` for full documents. See [xml/README.md](xml/README.md).
- **`hx`** — HTMX integration: request attributes (`hx.Get`, `hx.Post`,
  `hx.Trigger`, …), with typed values where htmx constrains them — a
  `hx.SwapStyle` enum for `hx.Swap`, `bool` arguments for `hx.Boost`/
  `hx.History`/`hx.Validate`, and boolean attributes like `hx.Disable`/
  `hx.Preserve`. Adds `htmx:` event and `htmx-*` CSS class name constants, the
  `sse` extension's attributes (`hx.SSEConnect`, `hx.SSESwap`, `hx.SSEClose`)
  for consuming an `mx.SSEResponse`, plus a server side for HTTP handlers:
  `hx.IsRequest`/`hx.IsBoosted` request readers and
  `hx.SetRedirect`/`hx.SetTrigger`/… response-header setters.
  Provides `hx.FieldDecider` that wraps `html.FieldDecider` and adds
  `hx-trigger="change"` to live inputs. See [hx/README.md](hx/README.md).
- **`shadcn`** — a Go port of shadcn/ui components, the `Cn` class-merging
  helper, ports of `clsx`, `tailwind-merge` v3 (`twmerge`) and `cva`, plus
  `shadcn.FieldDecider` for Tailwind/shadcn form rendering. See
  [shadcn/README.md](shadcn/README.md).
- **`shadcn/magicui`** — Magic UI's animated components and effects (Marquee,
  BorderBeam, TextAnimate, the SVG patterns, device mockups, …) built on
  `shadcn`, animated by CSS alone through `magicui.CSS`. See
  [shadcn/magicui/README.md](shadcn/magicui/README.md).
- **`highlight`** — Go syntax highlighter: tokenizes Go source and renders it as
  highlighted HTML components, or as the go-mx source that builds that markup,
  plus a `Theme` that emits CSS. Depends only on `mx` and `html`. See
  [highlight/README.md](highlight/README.md).
- **`logview`** — streamed log lines rendered as a readable surface: a JSON
  record becomes promoted time and level plus `key=value` pairs colored by JSON
  type, a non-JSON line becomes plain text with its level word colored, and
  `logview.View` adds client-side filtering (or server-side search via
  `Config.SearchParam`), pause, and a scroll-anchored viewport fed by
  `mx.SSEResponse`. See [logview/README.md](logview/README.md).
- **`pdf`** — native PDF rendering mirroring the `html` component model, with
  the [`codeberg.org/go-pdf/fpdf`](https://codeberg.org/go-pdf/fpdf) engine
  inlined so there is no external PDF dependency: `pdf.Document`,
  text/vector/image primitives, typed enums, a best-effort `pdf.SVG` that
  draws `svg`-package element trees as native vector graphics, and embedded
  files plus XMP metadata (PDF/A-3 associated files for ZUGFeRD/Factur-X
  e-invoices). See [pdf/README.md](pdf/README.md).
- **`pdf/pdftable`** — data tables for `pdf`: measured fixed/weighted/auto
  columns, wrapped and aligned cell text with a style cascade, header rows
  repeated across automatic page breaks, grid rules, and custom-drawn cells
  (e.g. SVG icons). See [pdf/pdftable/README.md](pdf/pdftable/README.md).
- **`web`** — a site above `html`: pages from a `PageSource`, rendered by a
  `PageRenderer`, and a `Site` that derives what crawlers and agents read from
  its public pages: sitemap and robots.txt, canonical and hreflang links (in
  the HTML head and as `Link` headers from one list), Markdown alternates of
  pages, and an `llms.txt` index. The
  [`web/schemaorg`](web/schemaorg) subpackage is a typed schema.org subset for
  structured data, embedded with `html.JSONLD`. See
  [docs/web/knowledge-layer.md](docs/web/knowledge-layer.md).
- **`mcp`** — the public pages of a `web.Site` as read-only
  [Model Context Protocol](https://modelcontextprotocol.io) tools for AI
  agents, added to a server of the official Go SDK, plus a guard for the HTTP
  endpoint. Its own nested module, so the SDK stays out of core. See
  [mcp/README.md](mcp/README.md).
- **`openui`** — user interfaces written by a language model in
  [OpenUI Lang](https://www.openui.com) and rendered with `shadcn` components
  while the answer arrives. Use `Display()` for text, tables and charts or
  [`Interactive()`](docs/openui/how-to.md#how-to-make-interfaces-interactive)
  for forms and buttons with server-side state. Both libraries generate the
  model prompt and can be extended with components defined by Go structs.
  Its own nested module. See
  [docs/openui/](docs/openui/index.md) and [openui/README.md](openui/README.md).
- **`stdoptions`** — ISO 4217 currencies, ISO 639-1 languages and ISO 3166-1
  countries as named option lists for reflected form fields, English and
  German names generated from Unicode CLDR. See
  [stdoptions/README.md](stdoptions/README.md).
- **`doc`** — higher-level abstractions, partially implemented.

Two former nested modules live in their own repositories:

- **[`go-mx-wordpress`](https://github.com/ungerik/go-mx-wordpress)** —
  imports a WordPress WXR export into a typed Go model and renders it as a
  static shadcn site plus an import-diagnostics report.
- **[`go-mx-fpdf`](https://github.com/ungerik/go-mx-fpdf)** — the previous
  wrapper around the external fpdf module, kept as the byte-for-byte parity
  baseline of `pdf` apart from a few [documented intentional
  divergences](pdf/README.md#divergences-from-the-legacy-engine).

## Streaming

`mx.SSEResponse` streams components to a client as Server-Sent Events over a
still-open HTTP response, rendering one component per event. Normally go-mx
buffers an entire response before writing it, so a deferred computation that
fails mid-render becomes a clean 500 instead of a truncated page. `SSEResponse`
keeps that guarantee per *event* instead. Because `mx.NewSSEResponse` commits
and flushes HTTP 200 immediately (failing before writing headers only if the
writer cannot flush), any later failure cannot return a 500; `SendError` sends
it in band with a generic message and hands the underlying error to
`mx.ReportError` (see [Error handling and `ReportError`](#error-handling-and-reporterror)).

Browsers reconnect silently to dropped streams. `SSEResponse.SendEvent` takes
an `SSEEvent.ID` and `mx.LastEventID(request)` reads back what the client
acknowledged, so a handler can resume instead of replaying or skipping events.
`SetRetry` tunes the reconnect delay, and `KeepaliveLoop` keeps idle
connections from being dropped by proxies. `NewSSEResponse` clears the server's
response-wide write deadline automatically and bounds each frame write to
`mx.DefaultSSEWriteTimeout` (10s) — adjustable with `SetWriteTimeout` — so a
stalled client cannot pin the producer goroutine forever.

Around it: `mx.KeyedID` derives an element id that is stable across renders and
processes (which `mx.UniqueID`'s counter cannot), so a later event can address
an element an earlier one rendered; `hx.SSEConnect` / `hx.SSESwap` /
`hx.SSEClose` are the htmx SSE-extension attributes; and
`shadcn.StickToBottom` makes a `ScrollArea` follow growing content unless the
user has scrolled up.

See [`cmd/example-sse`](cmd/example-sse/main.go) for a worked example that
streams a chat transcript and appends tokens to one message out of band by its
`KeyedID`. Its `-drop` flag cuts the first connection mid-reply so the browser
reconnects and the handler resumes, and `-fail` reports an error in band.
[`cmd/example-logstream`](cmd/example-logstream/main.go) streams a simulated
production log through the `logview` package, resumable from a bounded history.

## Reflected forms

`mx.ReflectFormHandler[T]` builds a full http.Handler for a struct
type — rendering, parsing, validation, and load-then-apply against
your record store, in one call:

```go
import (
    "net/http"
    "unger.software/go-mx"
    "unger.software/go-mx/shadcn"
)

mux := http.NewServeMux()
mux.Handle("/admin/profile", mx.ReflectFormHandler(loadProfile, saveProfile))
http.ListenAndServe(":8080", mx.Middleware(shadcn.FieldDecider)(mux))
```

The decider lives in request context. A custom `FieldDecider` can be
installed via `mx.Middleware(...)` once per route subtree, or passed
as an optional variadic to a single handler. Validation runs a
richest-first chain (`Normalize() []error` → `Normalize() error` →
`Validate() error` → `Valid() bool`), per-field tags drive widget
choice, and POST parses only the fields the form actually rendered —
mass-assignment-safe by construction.

### Redirects and HTMX out-of-band updates

On success the handler 303-redirects to the request path, or to
`ReflectFormConfig.Redirect` when configured via
`mx.ReflectFormHandlerWith(cfg, load, onSubmit, decider...)`. When the
destination is only known after submitting — a Stripe Checkout Session, a
signed upload URL, an OAuth handoff — use `mx.ReflectFormHandlerRedirecting`,
whose `onSubmit` returns `(redirect string, err error)`: the returned URL wins,
and an empty string falls back to `cfg.Redirect` and then the request path.
Because `ReflectFormConfig.Redirect` and the URL returned by `onSubmit` are
passed directly to `http.Redirect` without scheme/host validation, never pass
untrusted input (such as a raw `next` query parameter) without validating it is
same-origin or allowlisted.

`ReflectFormHandler` does not implement CSRF protection itself. Wrap
authenticated POST routes with Go's standard `http.NewCrossOriginProtection()`
(or your own CSRF middleware).

An htmx submit can update the page around the form. `onSubmit` attaches
out-of-band fragments with `mx.AddOutOfBand(ctx, comps...)` — each marked
`hx.SwapOOB` or `hx.SwapOOBTrue` with the target element's id — and they are
rendered after the form when the request carries `HX-Request: true` (and not
`HX-Boosted: true`, whose response replaces the full body). A successful submit
with fragments and no redirect destination re-renders the form from a fresh
load instead of redirecting (a redirect could not carry the fragments). Plain
browser and boosted submits ignore out-of-band fragments and keep the redirect.

### Error handling and `ReportError`

When `onSubmit` fails, the form re-renders with the submitted values:

- A `mx.FieldErrors` places each message under its field (paths with no visible
  input, such as hidden fields, appear above the form).
- An error the user can fix is shown above the form using its user message (see
  below).
- Any other error is treated as internal: the form shows `mx.FormTexts.Error`
  (`"The form could not be saved."`) instead of the raw error text, unless
  `mx.RevealInternalServerErrors` is set.

`mx.FormTexts` holds the UI copy the handler renders itself (the generic error
message, submit caption, and repeatable-row buttons). It is read from the
request context, where `mx.ContextWithFormTexts` installs a translation.

Malformed request bodies never reach `onSubmit`:

- Unparseable bodies return `400` (`413` past multipart limits, `net/http`'s
  10 MB urlencoded limit, or an `http.MaxBytesReader` limit), including when a
  middleware parsed the body earlier and ignored the error.
- Non-form content types (such as JSON or a missing `Content-Type`) return
  `415`.
- A middleware that reads a multipart form (for example, a method override
  calling `r.FormValue`) must parse the whole multipart body via
  `r.ParseMultipartForm` or `r.FormValue`; after `r.ParseForm` alone the
  handler cannot tell an unread multipart body from a half-read one and returns
  `400`.

An error the user can fix is one with a `UserMessage() string` method
(`mx.UserMessageError`), anywhere in its error chain — returned directly,
wrapped with `%w`, or joined with other errors. Both above the form and at a
field, go-mx shows `UserMessage()`, never the surrounding `Error()` text (which
may contain internal context). Because go-mx checks for the method rather than
a concrete type, domain packages can mark user-fixable errors without importing
go-mx:

```go
// In a domain package that does not import go-mx.
type InputError struct{ Field, Message string }

func (e InputError) Error() string       { return e.Field + ": " + e.Message }
func (e InputError) UserMessage() string { return e.Message }
```

`mx.FormMessage("…")` is the ready-made helper for code that does import go-mx.
The same rule applies to `form:"sensitive"` fields: they show a validator or
parser error's `UserMessage()`, and `"not a valid value"` (or, for a date/time
field, the expected format) for any other error whose text might quote the
secret value. A `UserMessage()` must therefore never quote the rejected value.

Everything go-mx hides from the client is handed to the application via
`mx.ReportError` (nil by default): internal `onSubmit` errors, errors with no
visible input, masked errors on sensitive fields, failing load functions or
context option providers, render errors answered with a 500 (also outside forms
via `mx.RespondNonContextError`, `SSEResponse.SendError`, and
`pdf.Document.ServeHTTP`), and panics recovered by `mx.ComponentHTTPHandler`
and `mx.ComponentFuncHandler`. Set it once at startup to log them:

```go
mx.ReportError = func(ctx context.Context, err error) {
    slog.ErrorContext(ctx, "error hidden from the client", "err", err)
}
```

`mx.ReportError` receives each hidden error once, with the request's context
values (detached from cancellation), regardless of
`mx.RevealInternalServerErrors`, and receives recovered panics with their stack
trace. It skips errors already shown to the user, as well as `context.Canceled`
and `context.DeadlineExceeded` when the request context itself is done (meaning
the client disconnected). The same errors from a downstream call with its own
timeout — while the client is still waiting — are reported and answered with
500.

Because a sensitive field's error may quote the guarded value, any logging hook
must treat it as sensitive. Inside `mx.ReportError`,
`mx.FieldPathFromContext(ctx)` returns the failing field's path — useful when
the error text (such as `"required"`) does not name the field. Custom deciders
or handlers that hide an error should report it with
`mx.ReportHiddenError(ctx, err)`, which enforces these rules.
`mx.FormErrorText(ctx, err)` returns the form-level message for an error, and
`mx.FieldErrorTexts(err)` returns the messages a field displays.

A parse or validation error longer than `mx.MaxFieldErrorLen` (512 bytes by
default) is replaced by `"the text is not a valid value"` (or `"not a valid
value"` on a sensitive field), because long parse errors typically quote the
posted input and could otherwise flood the page or logs. User messages and
joined error parts past the bound are bounded the same way
(`mx.BoundFieldError`). For posted text past 64 times the bound, the error text
is not built at all — a type that wants a custom message for oversized inputs
should return a short `UserMessage()`.

### Text, files, and SQL null types

A text, textarea, or catch-all field supports `form:"minlength=…,maxlength=…"`
— emitted as HTML attributes and enforced on the server by `mx.CheckTextLength`
(counted in UTF-16 code units, matching browsers) — as well as
`form:"autocomplete=…"` and `form:"inputmode=…"` to guide browsers, password
managers, and virtual keyboards.

A `database/sql` text type such as `sql.NullString` may hold characters an HTML
input cannot represent unchanged: a NUL byte, invalid UTF-8, or (in a one-line
input) a line break. The form renders a displayable version with a note
explaining the difference, and submitting that text unchanged preserves the
original stored value.

A file field (`form:"widget=file"`, or any `*multipart.FileHeader` /
`[]*multipart.FileHeader` field) binds a `string` to the filename, a `[]byte`
to its bytes, and a `*multipart.FileHeader` to the upload itself for `onSubmit`
to open (its temporary file is cleaned up when the handler returns). Slice
types (`[]string`, `[][]byte`, `[]*multipart.FileHeader`) render a multi-file
picker (`mx.MultipleFiles`), and `form:"accept=image/*"` filters accepted file
types. `shadcn.FieldDecider` previews chosen files and displays htmx upload
progress.

### Dates, times, datepicker, and combobox

The `date`, `datetime`, and `time` widgets render the corresponding HTML inputs
for `time.Time` as well as string-backed fields (`string`, `*string`, or named
string types) and date structs implementing `MarshalText`/`UnmarshalText`.
Types that wrap `time.Time` — defined types, single-field structs embedding
`time.Time` with RFC 3339 text, or nullable times like `null.Time` with RFC
3339 text methods — render and bind just like `time.Time`. (An untagged struct
embedding `time.Time` whose text methods emit another format, such as a
date-only string, renders as a text input unless tagged with a date widget.) A
type can declare its default widget once via `FormWidget() string`
(`mx.FormWidgetHint`) instead of repeating `form:"widget=date"` on every field.

Values are formatted via `Format(string) string` when available, or otherwise
in the HTML input's own zone-less layout (with seconds only when non-zero, and
up to millisecond precision for `datetime`/`time` so `form:"step=…"` down to
1 ms works): `2006-01-02`, `2006-01-02T15:04[:05]`, and `15:04[:05]`. On POST,
the submitted value is stored in that layout (via `UnmarshalText` if present),
an empty submission stores the zero value (rejected by `required`), and
`form:"min=…,max=…"` is enforced on the server just like numeric bounds.

When stored text uses another format (such as `06.07.2026`, an invalid value, a
timestamp with a zone, or SQL-style `2026-07-06 09:05:00` with a space instead
of `T`), an HTML date/time input cannot display it and would silently blank it
on save. Instead:

- **String-backed fields** render as an invalid text input with the expected
  format as placeholder and hint; submitting it unchanged fails validation so
  nothing is overwritten until corrected, and the posted text is preserved
  across re-renders (including repeatable rows after add/remove clicks). A
  named string type whose `Format` outputs the input layout and whose
  `UnmarshalText` stores the database spelling keeps SQL-style columns editable.
- **Custom-format date structs** whose `UnmarshalText` only accepts their own
  spelling (such as `02.01.2006`) render as a plain text input (use
  `form:"placeholder=…"` to hint the format) and save unchanged. Putting `min`
  or `max` on such a field fails at render time (`mx.DateTimeTagError`).

`form:"widget=datepicker"` renders a date field in `shadcn.FieldDecider` as a
popover trigger paired with a select-mode `shadcn.Calendar` (while
`html.FieldDecider` falls back to a standard date input). Its hidden input
submits the same format as `widget=date`. Readonly fields and unrepresentable
stored text stay date or text inputs, and field paths that are not valid HTML
ids (such as Go names with non-ASCII letters) receive a derived id linked from
the label. Use `shadcn.ContextWithDatePickerOptions` to supply per-field
`CalendarOptions` (including `MonthURL`, served by `shadcn.DatePickerCalendar`).

`form:"widget=combobox"` renders an option field (an enum, a type with options,
or `form:"options=…"`) in `shadcn.FieldDecider` as a searchable
`shadcn.Combobox` (falling back to a `<select>` in `html.FieldDecider`). It
submits and validates identically to a `<select>`: unknown values are rejected,
optional fields lead with `"(none)"`, unavailable stored values are not echoed,
readonly fields stay disabled selects, and invalid HTML id paths receive a
derived id.

### Sensitive fields and single-value structs

A `form:"sensitive"` input (and `widget=password`, which is sensitive by
default) never echoes its stored value on the page. Leaving a sensitive input
blank preserves the stored value (selects, which display their chosen option,
do not), and an optional sensitive field includes a clear control (pre-checked
while empty) to explicitly clear it. An unchanged date or time preserves the
stored value as-is; a changed one is parsed in the time zone used to display
the stored time.

A registered single-value struct that holds no time (via `mx.SingleValueTypes`,
such as a money type) renders as a plain text input through its
`MarshalText`/`UnmarshalText` methods.

### Repeatable rows

Slice-of-struct fields tagged `form:"repeatable"` (`[]T` or `[]*T`) render as a
dynamic list of rows with JavaScript-free "Add row" / "Remove" buttons and bind
submitted rows back into the slice.

Mark each row's record identifier (such as its ID) with `form:"key"`:

- Key fields render as hidden inputs but are never overwritten from POST.
- Each submitted row starts as a copy of the loaded row matching its key
  (surviving add-row and remove-row clicks), so `form:"readonly"` sub-fields
  and unsent cells keep their loaded values, and rejected cells behave like
  top-level fields.
- A row whose key matches no loaded row (such as a newly added row) starts at
  the zero value — key included — so `onSubmit` can insert new rows and update
  existing ones by key. A tampered POST can reorder or drop rows, but cannot
  attach one record's readonly columns to another record's key, and values
  follow the right record even if stored rows changed between GET and POST.

Without a `form:"key"` field, rows are matched by position using
client-controlled markers: any `form:"hidden"` row ID comes from the client, so
`onSubmit` must validate it and restore server-controlled columns itself. In
either mode, a failing `onSubmit` must not reorder or remove rows.

Repeatable fields accept at most `mx.DefaultMaxRows` rows (1000) or the tag's
`form:"maxrows=N"`: the add-row button disappears at the cap, and a POST
exceeding it is rejected before binding. A readonly repeatable field with no
rows shows `mx.FormTexts.NoRows` (`"None"`). Putting `form:"readonly"` on a
repeatable field, section, nested struct, or embedded struct makes all of its
fields readonly; `form:"-"` on an embedded struct omits its fields.

### Option lists and trust boundaries

Option-driven fields (selects, radio groups, checkbox sets) resolve their
options via `mx.CollectOptions`, in order of capability: `Enums()` /
`EnumStrings()` methods, static `mx.OptionsProvider` / `mx.NamedOptionsProvider`
interfaces, context-aware `mx.NamedOptionsContextProvider`, or a
`form:"options=name"` tag pointing to a provider registered with
`mx.RegisterNamedOptions`. The context-aware providers run at render time with
the request context, keeping per-request lists (such as tenant-scoped database
rows) out of your domain types:

```go
mx.RegisterNamedOptions("partners", func(ctx context.Context) ([]mx.NamedOption, error) {
    return queryPartnerOptions(ctx) // tenant + DB from the request context
})

type InvoiceDraft struct {
    PartnerID uuid.UUID `form:"options=partners,label=Partner,required"`
}
```

For standard lists, call `stdoptions.Register()` once and use
`form:"options=iso4217"` (currencies), `"iso639-1"` (languages), or
`"iso3166-1"` (countries), with English or German CLDR names selected via
`stdoptions.ContextWithLanguage` (see [`stdoptions`](stdoptions/README.md)).

Submitted values are validated against the option list on the server — always
for context-dependent lists, and for static lists whenever the field type has
no `Validate`, `Valid`, or `Normalize` method of its own:

- **Trust boundary:** On POST, the handler re-resolves context-dependent lists
  and rejects submitted values outside them as a normal field validation error,
  so a tenant-scoped dropdown cannot be bypassed by forging another tenant's
  ID.
- **Unavailable stored values (selects):** If a select's current value is no
  longer in a context-dependent list (or the field is sensitive), it renders a
  generic disabled placeholder without echoing the stored value. An unchanged
  submit sends no value: required fields fail validation until a listed option
  is chosen, while optional fields clear the value (noted below optional
  editable selects).
- **Leading empty options:** When an option list has no empty value, an unset
  required select gets a disabled `"Choose…"` placeholder (so HTML `required`
  fires), and an optional select gets a selectable `"(none)"` option (even when
  a value is already set, so it can be cleared). An empty context-dependent
  list renders normally with those placeholders rather than failing the form,
  while a provider error still fails it.
- **Enum-set checkbox groups:** Only options in the current list are rendered;
  stored members absent from a context-dependent list are never echoed, and
  saving replaces the set with the checked boxes (a note warns that unavailable
  values will be removed on save; readonly groups keep them and omit the
  removal warning). Static enum lists represent the whole domain, so POST
  replaces the set directly. A blank optional enum is treated as no choice: the
  type's `Validate` does not reject it, though a decider's `Validate` still
  runs.

### Form `action`

The rendered `<form>` always carries an explicit `action` attribute. By default
it self-submits to the request URI that served the form (path + query), forced
same-origin (leading `//` is collapsed so it cannot become a protocol-relative
off-origin URL). That allows a form loaded as an HTMX fragment (via `hx-get`
into a GET-only page) to post back to its own handler rather than 405-ing
against the embedding page. Set `ReflectFormConfig.Action func(*http.Request)
string` to override the target; a non-nil `Action` is trusted and emitted as-is
(HTML-escaped, not scheme/host allowlisted), so never feed it untrusted input.

See [`cmd/example-form`](cmd/example-form/main.go) for a complete worked
example covering most field kinds (text, email, textarea, numbers, booleans,
enums, enum sets, dates, passwords, and named options), section grouping, the
repeatable invoice-line editor, and cross-field error routing with
`FieldErrors`.

## To Do

Deferred work, per package and with priorities and context, is in
[TODOS.md](TODOS.md); the shadcn/ui port has its own list in
[shadcn/TODOS.md](shadcn/TODOS.md).

## License

go-mx is licensed under the [MIT License](LICENSE), with one exception: the
[`shadcn/cva`](shadcn/cva/) subpackage is a port of
[class-variance-authority](https://github.com/joe-bell/cva) and is licensed
under the Apache License, Version 2.0 (see [`shadcn/cva/LICENSE`](shadcn/cva/LICENSE)).

Parts of the project port, adapt, or inline other open-source work — including
shadcn/ui, Magic UI, clsx, tailwind-merge, GitHub's Primer syntax palette and
Primer Octicons, One Monokai, the [go-pdf/fpdf](https://codeberg.org/go-pdf/fpdf)
engine inlined into `pdf`, and the Unicode CLDR data generated into
`stdoptions`. Their license texts and copyright notices are reproduced in
[THIRD-PARTY-LICENSES.md](THIRD-PARTY-LICENSES.md).
