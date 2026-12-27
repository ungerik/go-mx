---
title: go-mx
---

# go-mx

**Type-safe, component-based HTML generation for Go.** Every HTML element is a Go
function call, and calls compose into a tree of components that renders to
escaped, validated HTML. No templates and no separate template language: markup
is ordinary Go, so it composes and refactors with the rest of your code.

```go
html.Div(html.Class("card"),
    html.H2("Hello, go-mx"),
    html.P("Rendered in Go, escaped and validated."),
)
```

## Where to go next

- **[html package docs](html/)** — a tutorial, task-oriented how-to guides, and
  the full reference for the `html` package: the core HTML vocabulary everything
  else builds on.
- **[hx and streaming docs](hx/)** — a tutorial, how-to guides and the
  reference for the `hx` htmx attributes and for streaming components to a page
  over Server-Sent Events: `mx.SSEResponse`, `mx.KeyedID`, the `hx.SSE*`
  attributes, `shadcn.StickToBottom` and the `logview` log viewer.
- **[Component gallery](shadcn/gallery/)** — every ported shadcn/ui and Magic UI component, rendered
  server-side in Go and shown next to its source. A static copy of the live
  `cmd/shadcn-gallery` app, written when this site is built.
- **[Examples](examples/)** — static snapshots of the example servers (a
  reflected form, a streamed chat, a log viewer, an OpenUI interface, the
  syntax highlighter) and reference PDFs of the `pdf` packages.
- **[shadcn package docs](shadcn/)** — a tutorial, task-oriented how-to guides,
  and the full component reference for the `shadcn` package.
- **[Magic UI docs](shadcn/magicui/)** — a tutorial, how-to guides and the
  design rationale for `shadcn/magicui`, the port of Magic UI's animated
  components, animated by CSS alone.
- **[openui package docs](openui/)** — a tutorial, how-to guides, reference,
  and design explanation for `openui`: LLM-generated OpenUI Lang interfaces
  rendered on the server with `shadcn` components while streaming.
- **[The public knowledge layer](web/knowledge-layer.html)** — the same pages
  for crawlers and AI agents: hreflang alternates, Markdown versions of pages,
  `llms.txt`, schema.org JSON-LD, and MCP tools, all limited to the pages a
  search engine may see.
- **[Why go-mx?](why-go-mx.html)** — server-rendered HTML versus the SPA default:
  an honest advantages-and-disadvantages look at where this approach fits.
- **[API reference on pkg.go.dev](https://pkg.go.dev/unger.software/go-mx)**
- **[Source on GitHub](https://github.com/ungerik/go-mx)**

## Install

```sh
go get unger.software/go-mx
```

Requires Go 1.27 or newer.

## Hello, go-mx

A complete HTTP server that renders a page:

```go
package main

import (
    "log"
    "net/http"

    "unger.software/go-mx/html"
)

func main() {
    page := html.NewDocument("Hello",
        html.H1("Hello, go-mx"),
        html.P("Type-safe HTML, rendered in Go — no templates."),
    )
    http.Handle("/", page)
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

`html.NewDocument` returns an `*html.Document`, which is an `http.Handler`
through its `ServeHTTP` method. It renders the `<!DOCTYPE html>`, `<head>` and `<body>`
for you with an escaping, indenting writer.

## Core concepts

**Component.** The one interface everything implements:

```go
type Component interface {
    Render(ctx context.Context, w Writer) error
}
```

Anything that can write HTML is a `Component`. Elements, text, documents, and
your own types all satisfy it.

**Elements.** Regular elements take attributes and children as variadic `any`;
void elements take only attributes:

```go
html.Div(html.Class("container"), html.P("Hello"))     // <div class="container"><p>Hello</p></div>
html.Input(html.Name("q"), html.Placeholder("Search")) // void: no children
```

Where the HTML spec requires an attribute, the constructor takes it as the
first argument: `html.Img("/logo.png", html.Alt("Logo"))`, likewise
`Track(src, …)`, `OptGroup(label, …)`, `Data(value, …)`, `Map(name, …)` and
`BDo(dir, …)`. The argument is the only source of that attribute, and a value
the spec forbids, such as an empty `src`, makes `Render` return an error.

**Children conversion.** Children are converted when an element is
constructed (via the reassignable `mx.AsComponent` variable):

- `string` → escaped text
- `mx.Component` → passed through unchanged
- Supported render `func` (such as `func() mx.Component` or
  `func(context.Context, mx.Writer) error`) → wrapped as `mx.ComponentFunc`
- `nil` → renders nothing
- `error` or `fmt.Stringer` → rendered as escaped text
- `mx.Attrib` (if it reaches child conversion; element constructors sort
  attributes out first) → escaped text `name='value'`
- Anything else → escaped, single-line
  [go-pretty](https://github.com/domonda/go-pretty) representation (structs and
  pointers tagged with their type name; slices and maps kept literal)

You can mix strings and components freely, and stringified values can never
inject markup because escaping is performed by the writer (consistently across
HTML, XHTML, SVG, and XML). Because the fallback is silent, a value you *meant*
as markup that does not implement `Component` renders as escaped text — convert
such children to a `Component` explicitly.

**Attributes.** `html.Class`, `html.ID`, `html.HRef`, `html.Type`, and the rest
map one-to-one to HTML attributes with automatic escaping. To regular elements
(which accept `...any`), you can also pass a `[]mx.Attrib`,
`map[string]any`/`map[string]string`, or a struct with `attr` tags and let
go-mx expand it.

**Conditional rendering and iteration:**

```go
mx.If(loggedIn, logoutButton).Else(loginButton)

mx.ForEach(items, func(s string) mx.Component {
    return html.LI(s)
})
```

**Writer.** `mx.NewCheckedWriter(w)` wraps any `io.Writer`. It escapes text and
attribute values, validates structure (for example, it rejects two attributes
with the same name on one element), and can pretty-print with
`.WithIndent("", "  ")`.

## Packages

| Package | What it gives you |
|---------|-------------------|
| `html` | HTML5 elements (`Div`, `Span`, `Input`, …), attributes (`Class`, `ID`, …), typed keyword enums, and `html/entity` named character references ([docs](html/)) |
| `svg` | SVG elements and attributes with `xmlns` handling, typed numeric values, and keyword enums |
| `xml` | Generic XML (`Element`/`Attrib` for any tag or attribute name), plus `Comment`, `CDATA`, `ProcInst`, declarations, and `Document` |
| `hx` | Typed [htmx](https://htmx.org) attributes, `htmx:` event and `htmx-*` class constants, SSE extension attributes, and HTTP request/response header helpers ([docs](hx/)) |
| `shadcn` | Go port of [shadcn/ui](https://ui.shadcn.com) components, the `Cn` helper, and ports of `clsx`, `tailwind-merge` v3 (`twmerge`), and `cva` ([docs](shadcn/)) |
| `shadcn/magicui` | Go port of 41 animated [Magic UI](https://magicui.design) components on shadcn's tokens, driven by CSS alone ([docs](shadcn/magicui/)) |
| `highlight` | Dependency-free Go syntax highlighter that renders HTML components or go-mx source |
| `logview` | Readable streaming log viewer with JSON formatting, client or server-side search, pause, and scroll-to-bottom anchoring ([streaming docs](hx/)) |
| `web` | Site layer above `html`: sitemap, `robots.txt`, canonical/hreflang links, Markdown alternates, `llms.txt`, and `web/schemaorg` JSON-LD ([knowledge layer](web/knowledge-layer.html)) |
| `mcp` | Read-only [MCP](https://modelcontextprotocol.io) tools exposing a `web.Site`'s public pages on the official Go SDK (nested module) |
| `openui` | User interfaces written by a language model in [OpenUI Lang](https://www.openui.com) and rendered with `shadcn` components while streaming (nested module; [docs](openui/)) |
| `stdoptions` | ISO 4217 currencies, ISO 639-1 languages, and ISO 3166-1 countries as named form options (English and German CLDR names) |
| `pdf` | Native PDF rendering on the component model with an inlined fpdf engine, `pdf.SVG` vector rendering, and PDF/A-3 attachments/XMP metadata |
| `pdf/pdftable` | Data tables for `pdf`: measured columns, wrapped cells with a style cascade, repeated headers across page breaks, and custom-drawn cells |

The root `mx` package holds the core abstractions (`Component`, `Element`,
`Writer`, `If`/`ForEach`) that the others build on, plus
`mx.ReflectFormHandler` for reflection-driven forms and `mx.SSEResponse` for
streaming components over Server-Sent Events (see [streaming](hx/)). The `doc`
package is partially implemented.

## The shadcn port

The [`shadcn`](shadcn/) package reproduces shadcn/ui's `vega`-style markup and
Tailwind classes in Go and renders them server-side with no client framework.
Behavior React delegates to Base UI or Radix is re-expressed with web-platform
primitives — native `<dialog>`, the Popover API, CSS Anchor Positioning, native
form controls — so most components ship zero or near-zero JavaScript.
[`shadcn/magicui`](shadcn/magicui/) builds on the same tokens to add 41
CSS-animated Magic UI components and effects.

See the **[component gallery](shadcn/gallery/)** for every component rendered live next
to its Go source, and the **[shadcn docs](shadcn/)** to start building.

## Documentation map

This site follows the [Diátaxis](https://diataxis.fr) framework — four kinds of
documentation for four reader needs:

| Need | Where |
|------|-------|
| **Learn** (tutorial) | [Build your first page](html/tutorial.html) · [first shadcn page](shadcn/tutorial.html) · [first Magic UI page](shadcn/magicui/tutorial.html) · [live feed with hx and SSE](hx/tutorial.html) · [streaming OpenUI interface](openui/tutorial.html) |
| **Do a task** (how-to) | [html how-to](html/how-to.html) · [shadcn how-to](shadcn/how-to.html) · [Magic UI how-to](shadcn/magicui/how-to.html) · [hx and streaming how-to](hx/how-to.html) · [openui how-to](openui/how-to.html) · [public knowledge layer](web/knowledge-layer.html) |
| **Look up** (reference) | [html reference](html/#reference) · [shadcn reference](shadcn/#reference) · [Magic UI reference](shadcn/magicui/#reference) · [hx and streaming reference](hx/#reference) · [openui reference](openui/#reference) · [pkg.go.dev](https://pkg.go.dev/unger.software/go-mx) |
| **Understand** (explanation) | [Why go-mx](why-go-mx.html) · [html design notes](html/#explanation) · [shadcn design notes](shadcn/explanation.html) · [Magic UI design notes](shadcn/magicui/explanation.html) · [streaming design notes](hx/#explanation) · [openui design notes](openui/explanation.html) |
