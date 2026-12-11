# logview

> [!IMPORTANT]
> **New import path: `unger.software/go-mx/logview`**.
> Earlier commits are `github.com/ungerik/go-mx/logview`. The code stays in this GitHub repository;
> replace the old path in your imports and `go.mod`.

Streamed log lines rendered as a readable, searchable surface.

Logs are mostly structured JSON today, and raw JSON lines are unreadable at
stream speed. `logview` parses each line and renders it as fields — promoting
timestamp and level, and showing everything else as `key=value` colored by JSON
type. `logview.View` wraps those lines in an interactive surface with a filter
(optionally backed by server-side search), a pause toggle, and a scroll area
that follows the stream until you scroll up.

```
11:53:27.781  debug  request started   method=POST path=/api/invoices/42 request_id=c9e90fab
11:53:27.782  info   request finished  method=POST path=/api/invoices/42 status=201 cached=false
11:53:27.914  warn   acquired advisory lock  db={host=db2.internal port=5432 idle=6} last_error=null
[ERROR] failed to renew certificate: rate limited by ACME server
```

It sits above `mx`, `html`, `hx` and `shadcn`, and is fed by
[`mx.SSEResponse`](../sse.go). A worked end-to-end example — a simulated
production log, streamed indefinitely at irregular intervals — is in
[`cmd/example-logstream`](../cmd/example-logstream).

## Streaming a log

The page renders a `View` wired to the stream:

```go
html.Head(
    hx.ScriptFromCDN,
    hx.ScriptSSEFromCDN,
    logview.StyleElement(),
),
html.Body(
    logview.View(
        hx.Ext("sse"),
        hx.SSEConnect("/logs/stream"),
        hx.SSEClose("done"),
    ),
)
```

and the handler sends one `Line` per event:

```go
func stream(w http.ResponseWriter, r *http.Request) {
    sse, err := mx.NewSSEResponse(w, nil)
    if err != nil {
        mx.RespondNonContextError(w, r, err) // still a clean 500
        return
    }
    defer sse.Close()
    go sse.KeepaliveLoop(r.Context(), 20*time.Second)

    for line := range tail(r.Context(), mx.LastEventID(r)) {
        err := sse.SendEvent(r.Context(), mx.SSEEvent{
            Name: logview.Default.EventName(),
            ID:   line.Seq,
            Comp: logview.Line(line.Text),
        })
        if err != nil {
            return // the client went away
        }
    }
}
```

Two parts of that are not optional in practice:

- **`KeepaliveLoop`.** A log stream is idle most of the time, so it is the
  stream most likely to be dropped by whatever proxy sits in front of it. Pick
  an interval below the shortest idle timeout on the path.
- **`SSEEvent.ID` plus `mx.LastEventID`.** Lines are appended, so a reconnect
  that replays the backlog appends it a second time. An id the handler can
  answer "give me everything after this" for is what prevents that.

Send a burst as one event with `Lines(...)` rather than one event per line: htmx
inserts a fragment's element children individually, so a batch costs one flush
and one swap instead of forty.

`View` moves `sse-connect` and `sse-close` (and their `data-` spellings) from
the root to an inner element that holds the scroll area and the error sink but
not the toolbar; `hx-ext` stays on the root, where htmx inherits it. That is
the element a search replaces, below.

## Searching the whole log

By default the filter hides the lines in the view that do not match. It cannot
see the lines `MaxLines` already dropped or the backlog behind the stream, so a
reader who types `panic` and sees nothing has learned only that no panic is on
screen.

Set `SearchParam` on a shared `*logview.Config` and render the page with
`cfg.View(...)` (and `cfg.StyleElement()` if you customize theme or prefix):

```go
cfg := &logview.Config{SearchParam: "q"}

// On the page:
// cfg.View(hx.Ext("sse"), hx.SSEConnect("/logs/stream"), hx.SSEClose("done"))
```

When the reader stops typing (400 ms after the last keystroke) the view
reconnects with the filter as the `q` parameter of the stream URL
(`/logs/stream?q=panic`), and clearing the filter reconnects without it. The
handler answers a search the way it answers `mx.LastEventID` — the matching
lines of its history, then the matching live ones — using `cfg.Matches`,
`cfg.EventName()`, and `cfg.Line`:

```go
query := r.URL.Query().Get(cfg.SearchParam)
for line := range tail(r.Context(), mx.LastEventID(r)) {
    if !cfg.Matches(line.Text, query) {
        continue
    }
    err := sse.SendEvent(r.Context(), mx.SSEEvent{
        Name: cfg.EventName(),
        ID:   line.Seq,
        Comp: cfg.Line(line.Text),
    })
    if err != nil {
        return
    }
}
```

`Matches` compares the line *as rendered*, case-insensitively: the reader types
`status=200` because that is what the view shows for `"status":200`, and never
sees escape sequences or JSON quoting. It renders the line to find out, so a
handler searching a large store should narrow the candidates with its own index
first.

While the reconnect is pending the filter still hides the non-matching lines
already on screen, so typing gets feedback at once. A search resumes a paused
view, since it is a request to see its results. A reconnect of the search (a
dropped connection) keeps the parameter and sends `Last-Event-ID`, so the ids
must stay those of the underlying log, not of the search result.

The view reconnects by replacing the connecting element with an empty copy
through `htmx.swap`: htmx's cleanup of the old element is what makes the SSE
extension close its `EventSource`, and processing the new one opens the next. A
handler that ignores the parameter still works — it sends everything, and the
filter hides what does not match. A view without `sse-connect` (one fed by a
connection above it, or by ordinary swaps) keeps the client-side filter.

## How a line is rendered

A line is one JSON object or it is not. Only one JSON object renders as
fields; the record itself gets no surrounding braces.

ANSI escape sequences are removed first: SGR colors, other CSI sequences
(cursor movement, erase), OSC strings such as terminal hyperlinks, and short
ESC sequences. Stripping runs on both the raw line (so colorized JSON such as
`jq -C` output still parses) and the decoded strings inside a JSON record
(where Docker's `json-file` driver puts them as `\u001b[31m`). Because browsers
would show raw escapes as `[31m` garbage and `logview` already colors severity,
stripping is the default without losing text; set `KeepANSI` to keep sequences
as text.

| Whole line | Rendered as |
| ------------------------------ | ------------------------------------- |
| one JSON object | its fields, in source order, no braces around the record |
| anything else — a bare string, an array, unparseable text | a plain-text line |
| `WARN …`, `[WARN] …`, `<warn> …`, `warn: …` | the level word colored, the rest plain |

Within a record, each field renders by its key and its JSON type:

| Field | Rendered as |
| ------------------------------ | ------------------------------------- |
| `{"time":…}` as the first key | the value alone, no `time=` label |
| `{"time":…}` later in the record | `time=<value>`, still styled as a time |
| `{"level":"warn"}` | the value alone, colored by the theme |
| `{"msg":…}` with `MessageKey` set | the value alone |
| any other field | `key=value`, value colored by its JSON type |
| a string value | unquoted by default; `QuoteText` adds quotes, except to promoted values and multiline strings |
| an object value, `{"host":"db1","port":5432}` | `{host=db1 port=5432}`, formatted like a record but braced |
| an array value, `["a","b"]` | `[a, b]` |
| a string value containing newlines | a `<pre>` block, so a stack trace keeps its indentation |

Field order is preserved, including duplicate keys — two `err` fields in one
record is a bug worth seeing, not one to hide.

The level renders in a fixed-width column: `Theme.CSS` gives it a `min-width`
in `ch` (one monospace character) equal to the longest level the theme defines
(at least `logview.MinLevelWidth`, `5ch`), so severity aligns vertically for
scanning. `LevelUndefined` is excluded from that measurement because its key is
never displayed; unknown levels show their raw value and overflow the column
rather than being truncated.

### Carriage returns

By default a carriage return is a line break, like LF — which is also what
`mx.SSEResponse` makes of it on the wire — so a progress bar that redraws
itself with `\r` renders as one line per redraw. Nothing is lost that way. Set
`OverwriteCR` to read it the way a terminal does instead: within each line
segment (the text split at LF), only the text after the last carriage return
is kept, so `10%\r20%\r30%` renders as `30%`. A `\r` that nothing follows
before the next LF or the end of the line — the CR of a CRLF, or a progress
bar's last redraw before its newline — still ends the line rather than erasing
it. The overwrite is whole-segment, not character by character: a terminal
would show `downloading\rdone` as `doneloading`. For raw plain-text lines,
`OverwriteCR` runs before `MaxLineLen` so the cap counts what is shown; for
JSON records (where Docker's `json-file` driver encodes progress `\r` inside
JSON strings), `MaxLineLen` bounds the raw JSON line before parsing, and
`OverwriteCR` then runs on the decoded strings. It is opt-in because a log that
uses `\r` as a plain separator would lose everything before the last part.

### Expandable records

`Expandable` wraps each JSON record in a `<details>`: the `<summary>` is the
line exactly as it renders without it, and opening it shows the whole record
pretty-printed below — every field on a line of its own, nested objects and
arrays indented two spaces per level, in the same `key=value` syntax and with
the same classes, so the theme colors it and a filter for `status=200` matches
both forms:

```
time=2026-11-01T11:53:27.914Z
level=warn
msg=acquired advisory lock
db={
  host=db2.internal
  port=5432
  tags=[
    primary,
    eu-west
  ]
}
```

Nothing is promoted in the expanded form; it is the whole record, keys
included. A multiline string starts on the line after its key, indented one
level deeper, since a `<pre>` cannot nest in the expanded `<pre>`. The line
element keeps its `log-line` class and `data-mx-log-level`, so the script and
the level styles work unchanged; `log-details` and `log-pretty` style the
disclosure and its body. The expanded text is part of the line's text, so the
filter and `Matches` search it too, opened or not. Plain-text lines and empty
records are left as they are.

It is an opt-in because it roughly doubles the markup of every record, and
because a click on a summary toggles it, which gets in the way of selecting
text in the line. The expanded `<pre>` holds element children, which is only
byte-exact because a line renders through a non-indenting writer of its own.

## Configuration

Everything is a field of `Config`, whose zero value is usable and equals
`logview.Default`. A `Config` is read-only once it is serving; configure it
during program setup.

| Field | Purpose |
| ------------ | ---------------------------------------------------------- |
| `Prefix` | CSS class prefix (default `log-`) |
| `TimeKey`, `LevelKey`, `MessageKey` | the field names a record is read with |
| `Levels` | level vocabulary for plain-text lines |
| `KeepANSI` | keep terminal escape sequences as text instead of removing them |
| `OverwriteCR` | a carriage return overwrites its line, as in a terminal, instead of breaking it |
| `QuoteText` | quote JSON string values |
| `Expandable` | wrap each JSON record in a `<details>` that opens to the record pretty-printed |
| `MaxDepth`, `MaxLineLen`, `MaxLines` | the limits below |
| `Height` | scroll area height, a preference — see below |
| `Event` | SSE event name; read it back with `EventName()` |
| `SearchParam` | stream URL parameter that makes the filter a server-side search |
| `Theme` | colors, level styles, level icons |
| `Labels` | the strings the view renders on its own |

`Height` is what the scroll area *prefers*. The view is a flex column, so a page
that gives the view a height of its own — by making it a flex item, say — has
the scroll area fill whatever the toolbar and error sink leave:

```css
html, body { height: 100% }
body { margin: 0; display: flex; flex-direction: column }
.log-view { flex: 1; min-height: 0 }
```

Three limits exist because a log has no upper bound: `MaxLineLen` truncates one
runaway line, `MaxDepth` stops descending into nested JSON (unbounded recursion
on hostile nesting would overflow the goroutine stack, which is fatal and
unrecoverable), and `MaxLines` caps how many lines the browser keeps.

## Styling

The markup carries only classes, so the same lines can be styled by any theme.
`StyleElement()` emits the stylesheet; `DarkTheme` (the default) and
`LightTheme` are provided.

```go
cfg := &logview.Config{Theme: logview.LightTheme}
```

Every `Class` and every level takes a `Style` with foreground and background
color, bold, italic, underline and strikethrough. `ClassMatch` is the exception:
the filter's matches are a CSS custom highlight rather than a class, so it is
emitted as a `::highlight()` rule, where only color, background-color and
text-decoration apply. A level can additionally render an image in place of its text. Clone `Levels`
before modifying a built-in theme so you do not mutate the package-level map:

```go
theme := logview.DarkTheme
theme.Levels = maps.Clone(theme.Levels)
theme.Levels["fatal"] = logview.LevelStyle{
    Style: logview.Style{Color: "#fff", Background: "#8e1519", Bold: true},
    Image: "/icons/fatal.svg", // alt text is the level value
}
```

### The level class set is closed

A level value comes from whoever wrote the log line, so it is never used as a
class directly. `{"level":"foo hidden"}` would otherwise emit
`class="log-level log-level-foo hidden"` — the space ends the class token and
`hidden` is a Tailwind utility that makes the line disappear.

The rule is therefore not "validate the value" but **only ever emit a token the
theme defined**: `log-level-<v>` when the lowercased value is a key of
`Theme.Levels`, and `log-level-undefined` in every other case. `Theme.Levels`
keys are themselves restricted to `mx.ValidIDRune` characters and to 32 of
them, so a careless theme cannot open the hole either — a key that breaks
either rule is ignored, and values that would have matched it render as
`log-level-undefined`. The level *text* still shows the raw value,
escaped, so nothing is lost.

## The view's behavior

One inline script, defined once per page behind a guard, drives all of it
through fixed `data-mx-log-*` attributes. Because those attributes are
independent of `Prefix`, one script serves every view on the page while each
keeps its own filter, pause state, and line cap — pausing or filtering one view
never affects another, regardless of connection topology.

What connection topology decides is resumption, not pause. Give each view its
own `hx.Ext("sse")` and `hx.SSEConnect` and each gets its own connection,
backlog, and `Last-Event-ID`, so one can reconnect or close independently.
Putting a single `sse-connect` above them shares one connection: every view
sees the same events, and reconnects or `hx.SSEClose` apply to all of them.
The script watches DOM mutations rather than htmx events, so it works with SSE,
ordinary swaps, or any other script.

- **Pause** keeps arriving lines in the DOM and marks them `data-mx-log-pending`
  instead of detaching them, so order, `hx-swap-oob` targeting and htmx's settle
  step all keep working. Nothing is lost and the connection stays open. While
  paused, held lines get a `MaxLines` cap of their own (so a paused view stays
  bounded at up to twice `MaxLines`, without trimming the visible lines the
  reader is currently inspecting). The button swaps its caption to
  `Labels.Resume` and clears the marks in order when pressed again. The `N new`
  badge counts only the held lines the filter also shows, because resuming
  reveals nothing else.
- **Scrolling up pauses too**, and scrolling all the way back down resumes —
  scrolling back to read something and wanting the stream to hold still are one
  intent, not two. The view remembers which trigger caused the pause: a
  scroll-induced pause resumes automatically when you return to the bottom,
  whereas an explicit button pause stays paused until you press the button
  again. The pause threshold is `shadcn.StickToBottomDefaultThresholdPx` — while
  the scroll area's own effective threshold is at most that (scaling down for
  short containers) — so scrolling can only pause once the scroll area has
  already stopped following. Either way, a `role="status"` region announces
  `Labels.Paused` to screen readers (a caption change on an unfocused button
  announces nothing, and scrolling never touches the button). The button names
  the next action rather than using `aria-pressed` (which would read as
  "Resume, pressed"); stylesheets can target `data-mx-log-paused` on the root.
- **The filter highlights what it matched**, through the CSS custom highlight
  API rather than by wrapping matches in elements. A log line is a tree of spans
  that htmx swapped in and two MutationObservers (the view's and
  `StickToBottom`'s) are watching; rewriting it on every keystroke would disturb
  both. Ranges disturb nothing and can span across multiple elements
  (`status=200` is three spans). Style matches through `ClassMatch`, which
  `Theme.CSS` emits as a `::highlight()` rule. Browsers without the API still
  filter without highlighting.
- **Filter** hides non-matching lines with `data-mx-log-nomatch` — client-side
  only unless `SearchParam` enables server-side search (see above). Pausing and
  filtering use separate attributes so resuming never reveals lines excluded by
  the filter. Both are hidden by stylesheet rules rather than the HTML `hidden`
  attribute, whose UA-stylesheet rule any author `display` declaration would
  override.
- **The line cap** trims from the top, but only while the view is scrolled to
  the bottom. Trimming while the reader has scrolled up would drag the text
  they are reading upward by a line for every line that arrives. Scrolling up
  pauses, so that is mostly the paused case above; the scroll position is read
  again at trim time because a scroll event is dispatched after the fact and a
  line can arrive in between.

## Non-goals

- **ANSI colors are removed, not rendered.** Mapping the 16 terminal colors
  onto a `Theme` would need a decision about how they relate to the level
  styles, for a signal the view already shows.

## Requirements

Tailwind for `shadcn.ScrollArea`'s scrollbar styling — the view still scrolls
without it, because the height and overflow it needs are set inline. htmx plus
the SSE extension for the stream itself.
