---
title: html for go-mx
---

# The `html` package

The core HTML vocabulary for go-mx. Every HTML5 element is a Go function
returning a `*mx.Element` (`Div`, `Span`, `Img`, …) and every attribute is a
function returning an `mx.Attrib` (or a constant implementing it, like
`Disabled` or `DirRTL`). Calls compose into a tree that renders to escaped,
validated HTML — no templates, no separate template language.

```go
import "unger.software/go-mx/html"

html.Div(html.Class("card"),
    html.H2("Hello, go-mx"),
    html.P("Rendered in Go, escaped and validated."),
)
```

It is the foundation the other packages build on:
[`svg`](https://github.com/ungerik/go-mx/blob/main/svg/README.md) mirrors it for
SVG, [`xml`](https://github.com/ungerik/go-mx/blob/main/xml/README.md) shares
the same component model for generic XML, [`hx`](../hx/) adds htmx attributes
and streaming, and [`shadcn`](../shadcn/) ports styled components on top.

This documentation follows the [Diátaxis](https://diataxis.fr) framework.

## Tutorial

New to the package? Start here.

- **[Build your first page](tutorial.html)** — from an empty module to a served
  page with a nav, a list generated from a slice, a conditional login link, and
  a test that asserts on the rendered HTML.

## How-to guides

Task-oriented recipes for things you'll actually need.

- **[html how-to guides](how-to.html)** — rendering and serving documents,
  adding CSS/JS, boolean/enum/`data-*`/ARIA attributes, trusted raw HTML, lists
  and conditionals, reflected forms, custom elements, and pretty-printing.

## Reference

The complete reference lives in the package README, kept next to the code so it
can't drift:

- **[html package reference](https://github.com/ungerik/go-mx/blob/main/html/README.md)**
  — elements, attributes (free values, booleans, keyword enums, events,
  `data-*`), text and escaping, conditionals, documents and serving, forms, and
  the `Attr`/`Elem` naming conventions.
- **[Full API on pkg.go.dev](https://pkg.go.dev/unger.software/go-mx/html)**

## Explanation

Why the package works the way it does:

- **[Strict keyword enums](https://github.com/ungerik/go-mx/blob/main/html/README.md#strict-keyword-enums)**
  — why closed-set attributes (`dir`, `loading`, `method`, …) are typed enums
  instead of loose strings, and how invalid values are caught.
- **[The deferred-error pattern](https://github.com/ungerik/go-mx/blob/main/html/README.md#the-deferred-error-pattern)**
  — how constructors stay chainable yet still report invalid input, at render
  time.
- **[Why server-rendered HTML at all](../why-go-mx.html)** — the approach in
  context, with its trade-offs.
