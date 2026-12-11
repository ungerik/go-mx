---
title: Build your first page with html
---

# Build your first page with `html`

You'll build a small web page — a navigation bar, a heading, a dynamic list, and
a login link that changes with state — and serve it over HTTP. Everything is
written in Go with the [`html`](https://pkg.go.dev/unger.software/go-mx/html)
package: no template files, no template language. By the end you'll understand
how elements, attributes, iteration, and documents fit together.

## What you'll need

- **Go 1.27 or newer** (`go version` to check).
- A terminal and a browser.
- No prior go-mx knowledge.

## Step 1: Create a module

```sh
mkdir hello-mx && cd hello-mx
go mod init example.com/hello-mx
go get unger.software/go-mx
```

The last command adds go-mx to your `go.mod`.

## Step 2: Write a server that renders a page

Create `main.go`:

```go
package main

import (
    "log"
    "net/http"

    "unger.software/go-mx/html"
)

func main() {
    page := html.NewDocument("My First Page",
        html.H1("Hello, go-mx"),
        html.P("This page is built entirely in Go."),
    )

    http.Handle("/", page)
    log.Println("listening on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

`html.NewDocument(title, body...)` returns an `*html.Document` — a complete
`<!DOCTYPE html>` page. Its `ServeHTTP` method makes it an `http.Handler`, so it plugs
straight into the standard library.

## Step 3: Run it and see the HTML

```sh
go run .
```

Open <http://localhost:8080> (or `curl -s localhost:8080`). You'll see:

```html
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8"/>
  <title>My First Page</title>
</head>
<body>
  <h1>Hello, go-mx</h1>
  <p>This page is built entirely in Go.</p>
</body>
</html>
```

That's the whole loop: Go function calls in, escaped and indented HTML out. The
`<head>`, charset, and title were written for you. Stop the server with `Ctrl+C`
before the next step.

## Step 4: Add structure and a dynamic list

Real pages have nesting and repetition. Elements take other elements as children,
and `html.ForEach` turns a slice into a list of elements. Replace the body of
`main` with a builder function:

```go
package main

import (
    "log"
    "net/http"
    "strings"

    "unger.software/go-mx"
    "unger.software/go-mx/html"
)

func homePage() *html.Document {
    sections := []string{"Home", "About", "Contact"}

    return html.NewDocument("My First Page",
        html.Nav(
            html.UL(
                html.ForEach(sections, func(name string) *mx.Element {
                    return html.LI(
                        html.A(html.HRef("/"+strings.ToLower(name)), name),
                    )
                }),
            ),
        ),
        html.H1("Hello, go-mx"),
        html.P(html.Class("lead"), "This page is built entirely in Go."),
    )
}

func main() {
    http.Handle("/", homePage())
    log.Println("listening on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

Three new ideas:

- **Children nest.** `html.Nav(html.UL(...))` puts the `<ul>` inside the `<nav>`.
- **`html.ForEach(slice, fn)`** calls `fn` for each element and collects the
  results as children. Here each section name becomes an `<li><a>…</a></li>`.
- **`html.Class("lead")`** is an attribute. go-mx sorts arguments at
  construction time: `mx.Attrib` values become attributes and everything else
  becomes a child, so you can pass them in any order.

Run `go run .` again: the nav list now renders with three links.

## Step 5: Render different markup based on state

Pages change with data. `html.If(cond, ...).Else(...)` picks between two
branches when the element tree is constructed. Add a login control to the nav:

```go
func homePage(loggedIn bool) *html.Document {
    sections := []string{"Home", "About", "Contact"}

    loginLink := html.If(loggedIn,
        html.A(html.HRef("/logout"), "Log out"),
    ).Else(
        html.A(html.HRef("/login"), "Log in"),
    )

    return html.NewDocument("My First Page",
        html.Nav(
            html.UL(
                html.ForEach(sections, func(name string) *mx.Element {
                    return html.LI(html.A(html.HRef("/"+strings.ToLower(name)), name))
                }),
            ),
            loginLink,
        ),
        html.H1("Hello, go-mx"),
        html.P(html.Class("lead"), "This page is built entirely in Go."),
    )
}
```

Update `main` to pass a value:

```go
func main() {
    http.Handle("/", homePage(false))
    log.Println("listening on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

Flip `false` to `true` and the link changes to "Log out". Because the page is
plain Go, the condition can be anything — a session lookup, a feature flag, or a
database result.

## Step 6: Test the markup without a server

Since a page is just a value, you can render it to a string and assert on it —
no HTTP needed. Create `main_test.go`:

```go
package main

import (
    "context"
    "strings"
    "testing"

    "unger.software/go-mx"
)

func TestHomePageHasLoginLink(t *testing.T) {
    var b strings.Builder
    if err := homePage(false).Render(context.Background(), mx.NewCheckedWriter(&b)); err != nil {
        t.Fatal(err)
    }
    if !strings.Contains(b.String(), `href="/login"`) {
        t.Errorf("expected a login link, got:\n%s", b.String())
    }
}
```

```sh
go test .
```

`mx.NewCheckedWriter` escapes text and attribute values and validates structure
(for example, rejecting two attributes with the same name on one element).
`ServeHTTP` uses the same `CheckedWriter` with `.WithIndent("", "  ")` enabled,
so you are testing the same escaping and validation rules you serve.

## What you built

A server that renders a structured HTML page entirely from Go — nav, heading, a
list generated from a slice, and a branch that changes with a Go condition —
plus a test that checks the output directly. You used:

- `html.NewDocument` and `ServeHTTP` to assemble and serve a full page.
- Element constructors (`Nav`, `UL`, `LI`, `A`, `H1`, `P`) that nest.
- Attributes (`Class`, `HRef`) mixed freely with children.
- `html.ForEach` for iteration and `html.If(...).Else(...)` for conditionals.
- `mx.NewCheckedWriter` to render to a string for testing.

## Where to go next

- **[How-to guides](how-to.html)** — forms from structs, `data-*`/ARIA
  attributes, raw HTML, custom elements, pretty-printing, and more.
- **[Package reference (README)](https://github.com/ungerik/go-mx/blob/main/html/README.md)**
  — the complete element/attribute/helper catalog.
- **[`shadcn` package](../shadcn/)** — styled, ready-made components built on
  these same primitives.
