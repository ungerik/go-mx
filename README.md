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
  `html`, `shadcn`, `shadcn/magicui` and `hx` tutorials and how-to guides, the
  public knowledge layer guide, every package README, the rendered component
  gallery and static snapshots of the example servers. Rendered by go-mx itself
  from the Markdown in [`docs/`](docs/) and the READMEs by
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
- **[API reference](https://pkg.go.dev/unger.software/go-mx)** on pkg.go.dev.
- **[CHANGELOG.md](CHANGELOG.md)** — what changed. Nothing is tagged yet, so
  everything is still under `Unreleased` and the API is free to change.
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
- **`shadcn`** — `Cn`, a faithful Go port of tailwind-merge v3, plus ported
  shadcn/ui components and `shadcn.FieldDecider` for Tailwind/shadcn form
  rendering. See [shadcn/README.md](shadcn/README.md).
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
  `logview.View` adds the filter (a server-side search with
  `Config.SearchParam`), pause and scroll-anchored viewport they stream into. Fed by `mx.SSEResponse`. See [logview/README.md](logview/README.md).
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
still-open HTTP response, rendering one component per event. go-mx otherwise
buffers a whole response before writing it, so that a deferred computation
failing mid-render becomes a clean 500 instead of a truncated page;
`SSEResponse` keeps that guarantee per *event* rather than per response, and
`SendError` carries a later failure in band, since after the first flush the 200
is committed and there is no 500 left to send; like the 500, it shows the client
a generic text and hands the error to `mx.ReportError` (see
[Reflected forms](#reflected-forms)).

A browser reconnects to a dropped stream on its own and does it silently, so
`SSEResponse.SendEvent` takes an `SSEEvent.ID` and `mx.LastEventID(request)`
reads back what the client acknowledged — without them a reconnect replays the
whole stream or skips what it missed. `SetRetry` tunes the reconnect delay and
`KeepaliveLoop` keeps an idle connection from being dropped at all. A stream
that never ends needs `http.Server.WriteTimeout` cleared, which would leave
writes unbounded, so `SetWriteTimeout` bounds a single frame instead: a client
that stops reading cannot pin the producer goroutine forever.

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

On success the handler 303-redirects to `cfg.Redirect` (or the request
path when nil). When the destination is only known after submitting — a
Stripe Checkout Session, a signed upload URL, an OAuth handoff — use
`mx.ReflectFormHandlerRedirecting`, whose `onSubmit` returns
`(redirect string, err error)`; the returned URL wins, and an empty
string falls back to `cfg.Redirect` then the request path.

An htmx submit can update the page around the form: `onSubmit` adds
out-of-band fragments with `mx.AddOutOfBand(ctx, comps...)`, each marked
`hx.SwapOOB` or `hx.SwapOOBTrue` with the id of what it replaces, and they are
rendered after the form when the request carries `HX-Request: true`. A
successful submit with fragments and no destination of its own is answered
with the form re-rendered from a fresh load instead of the redirect, whose
response could not carry them; a plain browser submit ignores them.

When `onSubmit` fails, the form re-renders with the submitted values. A
`mx.FieldErrors` puts each message under its field (a path no input shows, such
as a hidden field's, goes above the form like the next two); an error the user
can fix is shown above the form as its user message (see below). Any other error
is internal: the form shows `mx.FormTexts.Error` ("The form could not be
saved.") instead of its text, unless `mx.RevealInternalServerErrors` is set.
`mx.FormTexts` holds the texts the handler renders itself (this one, the
submit caption, a repeatable field's row buttons), taken from the request's
context, where `mx.ContextWithFormTexts` installs a translation. A
body that cannot be
parsed is answered with 400 (413 past the multipart limits, net/http's
10 MB for a urlencoded body or an `http.MaxBytesReader` limit) and never reaches
`onSubmit`, also when a middleware parsed it first and ignored the error; a
body that is no form, such as JSON or one without a content type, is answered
with 415. A
middleware that reads a multipart form, such as a method override calling
`r.FormValue`, must parse all of it (`r.ParseMultipartForm` or `r.FormValue`):
after `r.ParseForm` alone the handler cannot tell an unread multipart body from
a half-read one and answers 400.

An error the user can fix is one with a `UserMessage() string` method
(`mx.UserMessageError`), anywhere in its chain: returned as it is, wrapped with
`%w` or joined with other errors. The form shows its `UserMessage`, above the
form and at a field alike, never the `Error()` text around it, which may add
internal context. go-mx recognizes the
method, not a type, so a domain package marks its user-fixable errors without
importing go-mx:

```go
// In a domain package that does not import go-mx.
type InputError struct{ Field, Message string }

func (e InputError) Error() string       { return e.Field + ": " + e.Message }
func (e InputError) UserMessage() string { return e.Message }
```

`mx.FormMessage("…")` is the ready-made one for code that does use go-mx. The
same goes for a `form:"sensitive"` field: it shows the user message of a
validator's or parser's error, and "not a valid value" (for a date or time, the
format to enter) for any other error, whose text may quote the value the field
keeps off the page. A user message must therefore not quote the value it
rejects.

What go-mx hides from the client it hands to the application. `mx.ReportError`,
nil by default, gets every error go-mx answers with a generic text: an internal
`onSubmit` error, an error no input shows, a sensitive field's masked error, a
failing load function or context option list, and a render error answered
with a 500 (also outside forms, through `mx.RespondNonContextError`,
`SSEResponse.SendError` and `pdf.Document.ServeHTTP`, and the panics
`mx.ComponentHTTPHandler` and `mx.ComponentFuncHandler` recover). Set it once at start-up to log them:

```go
mx.ReportError = func(ctx context.Context, err error) {
    slog.ErrorContext(ctx, "error hidden from the client", "err", err)
}
```

A parse or validation error longer than `mx.MaxFieldErrorLen` (512 bytes by
default) reads "the text is not a valid value" (a sensitive field's: "not a
valid value"), as such an error usually quotes the posted text, so a forged
value cannot flood the page or the hook; so does a user message past the bound,
and each part of an error joined with one (`mx.BoundFieldError`). For posted
text past 64 times the bound the error's text is not even built, so a type that
rejects such large values with a message of its own returns it as a short user
message.

It gets each hidden error once, with the request's context (its values, not its
cancellation), whether or not `mx.RevealInternalServerErrors` is set, and a
recovered panic with its stack. It does not get an error the user sees, nor a
`context.Canceled` or `context.DeadlineExceeded` of a request whose context is
done: that client has disconnected. The same errors from a call with its own
timeout, while the client still waits, are reported, and answered with a 500.
A sensitive field's error may quote the value it guards, so a hook that logs
must keep it as secret as that value. A decider or handler of your own that
hides an error reports it through `mx.ReportHiddenError(ctx, err)`, which
applies the same rules; `mx.FormErrorText(ctx, err)` returns the text a form
shows for an error no input shows, and `mx.FieldErrorTexts(err)` the
messages a field shows for one of its errors. For a field's error the hook's
`mx.FieldPathFromContext(ctx)` returns the field's path, which a "required"
does not name.

A text, textarea or catch-all field takes `form:"minlength=…,maxlength=…"`,
which become the input's attributes and are checked on the server too
(`mx.CheckTextLength`, counted in UTF-16 code units as the browser counts), and
`form:"autocomplete=…"` and `form:"inputmode=…"`, which tell a browser or
password manager what to fill in and which keyboard to show.

A file field (`form:"widget=file"`, or any `*multipart.FileHeader` field)
binds a `string` to the file name, a `[]byte` to its content and a
`*multipart.FileHeader` to the upload itself, which `onSubmit` opens; its
temporary file is removed when the handler returns. A `[]string`, `[][]byte`
or `[]*multipart.FileHeader` field takes several files through a multiple
input (`mx.MultipleFiles`), and `form:"accept=image/*"` limits the picker. The
shadcn renderer previews the chosen files and shows the progress of an htmx
upload. A `database/sql` text such as a `sql.NullString` holding what an input
cannot show unchanged, a NUL, invalid UTF-8 or (in a one-line input) a line
break, shows as the input can hold it with a note saying so, and saving the
shown text unchanged keeps the stored text.

The `date`, `datetime` and `time` widgets render the matching input for a
`time.Time` and also for a field that holds its value as text: a `string`, a
`*string`, or a named string type such as a date type. A date struct with
`MarshalText`/`UnmarshalText` works too, and so does a type that wraps
`time.Time` (defined as it, a struct embedding it as its only field whose text
is RFC 3339, as it is without text methods of its own, or a nullable time such as
`null.Time` with its own RFC 3339 text methods), which renders and binds like a
`time.Time`; untagged, a struct embedding a time with text methods that write
another form, such as a date-only one,
is a text input through them (with a date widget it is a date struct). A type can declare its widget once
with `FormWidget() string` (`mx.FormWidgetHint`) instead of every field
carrying `form:"widget=date"`. The input shows the stored value: a
`Format(string) string` method is asked for it, and otherwise text in the
input's own form is shown. That form has no zone and carries seconds only when
they are not zero: `2006-01-02`, `2006-01-02T15:04[:05]` and `15:04[:05]`. On
POST the submitted value is stored in that same form, through `UnmarshalText`
when the type has it, and an empty value stores the zero value, which
`required` rejects. `form:"min=…,max=…"` is checked on the server for every
date and time field, as it is for numbers. A date type whose `UnmarshalText`
reads only its own spelling, such as `02.01.2006`, cannot take what a date
input sends: it renders as a text input of its own text with no format hint
(a `form:"placeholder=…"` names its format), and a `min` or `max` on it fails
the form when it is shown (`mx.DateTimeTagError`). A datetime or time input
keeps a fraction of up to three digits, so a `form:"step=…"` down to a
millisecond works. An input cannot show stored text in another spelling
(`06.07.2026`), an invalid value or a time with a zone, and a blank one would
clear it on the next save, so such text renders in a text input instead,
marked invalid, with the format to enter as placeholder and hint. Saving it
unchanged then fails with a field error, so nothing is saved until it is
corrected, and the form keeps showing the posted text, also in repeatable rows
after an add-row or remove-row click. SQL-style text such as
`2026-07-06 09:05:00` (a space instead of the `T`) is such another spelling: a
named string type whose `Format` writes the input's layout and whose
`UnmarshalText` stores its own spelling keeps such a column editable. A date
struct reads its own text back, so text of its own that the picker cannot show
renders in a text input that saves unchanged.

`form:"widget=datepicker"` is a date field that `shadcn.FieldDecider` renders
as upstream's DatePicker recipe instead of a date input: a popover trigger
showing the picked day and a select-mode `shadcn.Calendar` whose hidden input
submits what a date input submits, so it binds exactly like `widget=date`
(which is what the html renderer shows for it). A readonly field or stored
text the calendar cannot show stays a date or text input. A field whose path
is not a valid HTML id (a Go field name with non-ASCII letters) gets a
derived id for the picker, which its label points at.
`shadcn.ContextWithDatePickerOptions` hands the picker its `CalendarOptions`
per field, `MonthURL` among them for the other months, answered by
`shadcn.DatePickerCalendar`.

`form:"widget=combobox"` on an option field (an enum, a type with options, or
`form:"options=…"`) is a select that `shadcn.FieldDecider` renders as a
`shadcn.Combobox`: a trigger showing the picked label that opens a searchable
list, for option lists too long to scroll through. Its value is submitted and
parsed as the select's, so a value the options lack is rejected, and the
html renderer shows it as that select. As on the select, an optional field
offers "(none)" first, a stored value a per-request list lacks is shown as not
available rather than echoed, and a readonly field stays a disabled select.
A field whose path is not a valid HTML id gets a derived id for the
trigger, as the date picker does.

A `form:"sensitive"` date never
shows its value, like a sensitive text input; as with a password field, a
sensitive input left blank keeps its stored value (a select, which shows its
stored option, does not), and an optional one has a clear control to empty it,
ticked while it is empty. A `widget=password` field is sensitive by
itself. An unchanged date or time keeps the stored value as it is; a changed one
is read in the zone the input showed the stored time in. A registered single-value struct
that holds no time, such as a money type, is a plain text input through its
`MarshalText`/`UnmarshalText`.

Slice-of-struct fields tagged `form:"repeatable"` (`[]T` or `[]*T`)
render as a dynamic list of rows — one per element, with JavaScript-free
"Add row" / "Remove" buttons — and bind the submitted rows back into the
slice. Mark the record's identity in a row, such as its ID, `form:"key"`: a
key renders as a hidden input but is never written from the POST, and a
submitted row starts as a copy of the loaded row whose key it sends, through
add-row and remove-row clicks too. A `form:"readonly"` sub-field keeps its
loaded value, a rejected cell behaves as the same top-level field does (it
keeps the stored value, or shows the posted text where the field keeps that),
and a cell that was not sent stays as loaded. A row whose key names no loaded
row, such as an added one, starts at the zero value, key included, so
`onSubmit` can insert it and update the others by key: a tampered POST can
reorder or drop rows but cannot pair one record's readonly cells with
another's key, and the values follow the record when the stored rows changed
between the GET and the POST. Without a key, rows are matched by position
through client-controlled markers: a `form:"hidden"` row ID then comes from
the client like every hidden value, so `onSubmit` must check it and restore
server-controlled columns itself. Either way an `onSubmit` that fails must not
reorder or remove the rows. A repeatable field takes at most
`mx.DefaultMaxRows` rows (1000), or the `form:"maxrows=N"` of its tag: the
add-row button is gone at the cap, and a POST with more rows is rejected
before any row is bound. A readonly repeatable field with no rows shows
`mx.FormTexts.NoRows` ("None") instead of an empty box.
`form:"readonly"` on the repeatable field itself, or on a section, nested or
embedded struct, makes everything in it readonly, and `form:"-"` on an
embedded struct omits its fields.

Option-driven fields (selects, radio groups, checkbox sets) resolve their
option lists via `mx.CollectOptions`: `Enums()`/`EnumStrings()` methods, the
static `mx.OptionsProvider`/`mx.NamedOptionsProvider` interfaces, the
context-aware `mx.NamedOptionsContextProvider`, or a `form:"options=name"`
tag naming a provider registered with `mx.RegisterNamedOptions`. The last
two are resolved at render time with the request context, so a dropdown can
be per-request (a tenant-scoped partner list from the database) without the
field type carrying any UI state. A submitted value is checked against the
list on the server: a context list while the value is bound, a static one
when the type has no validation method (`Validate`, `Valid`, `Normalize`) of
its own, which is trusted to know its values:

```go
mx.RegisterNamedOptions("partners", func(ctx context.Context) ([]mx.NamedOption, error) {
    return queryPartnerOptions(ctx) // tenant + DB from the request context
})

type InvoiceDraft struct {
    PartnerID uuid.UUID `form:"options=partners,label=Partner,required"`
}
```

Common lists need no code of your own: after `stdoptions.Register()`, a field
takes `form:"options=iso4217"` (currencies), `"iso639-1"` (languages) or
`"iso3166-1"` (countries), named in English or German from Unicode CLDR per
`stdoptions.ContextWithLanguage` (see [`stdoptions`](stdoptions/README.md)).

The per-request option list is a trust boundary for values the browser
submits: on POST the handler re-resolves the list with the request context
and rejects submitted values outside it as a normal field validation error,
so a tenant-scoped dropdown cannot be bypassed by posting another tenant's
ID directly. On render, a select whose current value is no longer in that
list shows a generic disabled placeholder (the filtered-out value is not
echoed). A sensitive field uses that same generic placeholder: the value
stays out of the markup, and an unchanged submit does not fall through to
the first listed option. Because the placeholder is disabled, an unchanged submit sends no
value for the field: required fields fail validation until a value is picked
from the list, while non-required fields are cleared, which a note below an
optional, editable select says.

When the option list has no empty value, a select with no current value
gets a leading empty option so the browser does not submit the first real
option. Required fields use a disabled "Choose…" option, which also makes
the `required` attribute fire; optional fields use a selectable "(none)".
An optional select that already has a listed value also gets "(none)"
when the list has no empty value, so the choice can be cleared. A
context-dependent list that comes back empty still renders: a stored value
shows the same generic placeholder, and a blank required field shows
"Choose…". An empty answer is a real "nothing to offer", so it does not
fail the rest of the form. A provider that returns an error still does.

An enum-set checkbox group renders only the options in the current list.
Members already stored but absent from a context-dependent list are not
shown and not echoed, and a save does not keep them: the checked boxes are
the whole set that is stored, so a value the list stopped offering cannot
be written back, and unchecking a box that was on the page removes it even
if the list changes before the POST. The group says that some current
values are not available and are removed when you save, without naming
them (a readonly group, which is never saved, keeps them and says only that
they are not available). A static enum list is the
whole domain, so parse replaces the set from the submission. A blank
optional enum is no choice: the type's `Validate` does not reject it, and
a decider `Validate` still runs.

The rendered `<form>` carries an explicit `action` attribute. By default it
self-submits: the action is the request URI that served the form (path+query),
forced same-origin (a leading `//` is collapsed so the action can never become
a protocol-relative off-origin URL). This is what lets a form loaded as an HTMX
fragment (via `hx-get` into a GET-only page) post back to its own handler
rather than to the embedding document — without it a native submit would 405.
Set `ReflectFormConfig.Action func(*http.Request) string` to point the form
somewhere else; a non-nil `Action` is trusted and emitted as-is (escaped, but
not scheme/host allow-listed), so do not feed it untrusted input.

See [`cmd/example-form`](cmd/example-form/main.go) for a complete
worked example covering every supported field kind, section grouping,
the repeatable invoice-line editor, and the `FieldErrors` cross-field
error routing path.

## To Do

Deferred work, per package and with priorities and context, is in
[TODOS.md](TODOS.md); the shadcn/ui port has its own list in
[shadcn/TODOS.md](shadcn/TODOS.md).

## License

go-mx is licensed under the [MIT License](LICENSE), with one exception: the
[`shadcn/cva`](shadcn/cva/) subpackage is a port of
[class-variance-authority](https://github.com/joe-bell/cva) and is licensed
under the Apache License, Version 2.0 (see [`shadcn/cva/LICENSE`](shadcn/cva/LICENSE)).

Parts of the project port, adapt or inline other open-source work (shadcn/ui,
clsx, tailwind-merge, GitHub's primer syntax palette, the
[go-pdf/fpdf](https://codeberg.org/go-pdf/fpdf) engine inlined into `pdf`, and
the Unicode CLDR data generated into `stdoptions`); their license texts and
copyright notices are reproduced in
[THIRD-PARTY-LICENSES.md](THIRD-PARTY-LICENSES.md).
