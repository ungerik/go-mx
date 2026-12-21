# html

[![Go Reference](https://pkg.go.dev/badge/unger.software/go-mx/html.svg)](https://pkg.go.dev/unger.software/go-mx/html)

> [!IMPORTANT]
> **New import path: `unger.software/go-mx/html`**.
> Earlier commits are `github.com/ungerik/go-mx/html`. The code stays in this GitHub repository;
> replace the old path in your imports and `go.mod`.

Maps HTML5 elements and attributes to go-mx: every element is a function
returning a `*mx.Element` (`Div`, `Span`, `Img`, …) and every attribute is a
function returning an `mx.Attrib` (or a constant implementing it, like
`Disabled` or `DirRTL`). Markup is ordinary Go, so it composes, refactors, and
type-checks with the rest of your code — no templates and no separate template
language.

```go
import "unger.software/go-mx/html"

html.Div(html.Class("card"),
    html.H2("Hello, go-mx"),
    html.P("Rendered in Go, escaped and validated."),
)
// <div class="card"><h2>Hello, go-mx</h2><p>Rendered in Go, escaped and validated.</p></div>
```

This README is the **reference** for the package. For a guided introduction and
task recipes see:

- **[Tutorial](../docs/html/tutorial.md)** — build and serve your first page.
- **[How-to guides](../docs/html/how-to.md)** — focused recipes for common tasks.
- **[Full API on pkg.go.dev](https://pkg.go.dev/unger.software/go-mx/html)**

## Contents

- [Relationship to the `mx` package](#relationship-to-the-mx-package)
- [Elements](#elements)
  - [Required attributes come first](#required-attributes-come-first)
- [Convenience constructors](#convenience-constructors)
- [Children](#children)
- [Attributes](#attributes)
  - [Free values](#free-values)
  - [Boolean attributes](#boolean-attributes)
  - [Fixed-value constants](#fixed-value-constants)
  - [Strict keyword enums](#strict-keyword-enums)
  - [Popover API and command buttons](#popover-api-and-command-buttons)
  - [Typed and numeric helpers](#typed-and-numeric-helpers)
  - [`data-*` attributes](#data--attributes)
  - [Event handlers](#event-handlers)
  - [Name collisions: the `Attr` / `Elem` suffixes](#name-collisions-the-attr--elem-suffixes)
- [Text, raw HTML, and escaping](#text-raw-html-and-escaping)
- [Conditional rendering and iteration](#conditional-rendering-and-iteration)
- [Documents and serving](#documents-and-serving)
- [Forms](#forms)
- [Templates and table views](#templates-and-table-views)
- [The deferred-error pattern](#the-deferred-error-pattern)
- [Online sources](#online-sources)

## Relationship to the `mx` package

`html` is a thin, HTML-flavored vocabulary over the root
[`mx`](https://pkg.go.dev/unger.software/go-mx) package. `mx` owns the core
abstractions; `html` names the HTML5 elements and attributes that build on them.

| `mx` abstraction | What it is                                |
|------------------|-------------------------------------------|
| `Component`      | The one interface: `Render(ctx, Writer) error` |
| `Element`        | An element: name, `[]Attrib`, children    |
| `Attrib`         | `AttribName()` + `AttribValue(ctx)` pair  |
| `Writer`         | Output sink with element lifecycle methods |
| `CheckedWriter`  | Escaping, validating, optionally indenting writer |

`html` re-exports the types you reach for most, so you rarely import `mx`
directly for everyday markup:

```go
type (
    Text     = mx.Text     // escaped text node
    Raw      = mx.Raw      // pre-trusted, unescaped HTML
    RawBytes = mx.RawBytes // pre-trusted, unescaped bytes
    Attribs  = mx.Attribs  // map of attribute name to value
)
```

## Elements

Every HTML5 element is a constructor function. **Regular elements** take
attributes and children together as variadic `any`; **void elements** (those
that cannot have children, like `<img>` or `<br>`) take only `mx.Attrib`:

```go
html.Div(html.Class("container"), html.P("Hello"))     // <div class="container"><p>Hello</p></div>
html.Input(html.Name("q"), html.Placeholder("Search")) // void: attributes only, self-closing
```

Constructors return `*mx.Element`. Arguments are sorted at build time: anything
that is an `mx.Attrib` (or a slice/map/struct of them) becomes an attribute,
everything else becomes a child. The order you write children in is preserved.

Helpers and escape hatches:

| Function                              | Use                              |
|---------------------------------------|----------------------------------|
| `Element(name, attribsChildren...)`   | Any element by name, incl. custom/web-component tags |
| `VoidElement(name, attribs...)`       | Any void element by name         |
| `Textf(format, args...)`              | `fmt`-formatted escaped text node |

`Input*` constructors prepend the matching `type` attribute, so you don't
repeat it: `html.InputEmail(html.Name("email"))` renders
`<input type="email" name="email"/>`. The full set covers every HTML input type
(`InputText`, `InputCheckbox`, `InputDate`, `InputFile`,
`InputNumber`, `InputPassword`, `InputSubmit`, …).

The same prepend-the-`type` pattern gives typed `<button>` and `<ol>`
constructors. `SubmitButton`, `ResetButton`, and `ButtonButton` set
`type="submit"`, `"reset"`, and `"button"` — handy because a bare `Button`
defaults to submitting its form, a common gotcha. `OLDecimal`, `OLLowerAlpha`,
`OLUpperAlpha`, `OLLowerRoman`, and `OLUpperRoman` set the ordered-list marker
via `type="1"`, `"a"`, `"A"`, `"i"`, and `"I"`.

Elements deprecated in HTML5 (`<center>`, `<font>`, `<marquee>`, …) are
intentionally left out; they remain as commented-out source so the omission is
explicit.

### Required attributes come first

Where the HTML spec requires one attribute on an element, its constructor
takes that attribute as a typed first argument before the variadic, so a call
can't forget it:

| Constructor              | Required attribute | Example                                          |
|--------------------------|--------------------|--------------------------------------------------|
| `Img(src, attribs...)`   | `src`              | `Img("/logo.png", Alt("Logo"))`                  |
| `Track(src, attribs...)` | `src`              | `Track("/en.vtt", KindSubtitles, SrcLang("en"))` |
| `OptGroup(label, …)`     | `label`            | `OptGroup("Fruits", Option("Apple"))`            |
| `Data(value, …)`         | `value`            | `Data("398", "Mini Ketchup")`                    |
| `Map(name, …)`           | `name`             | `Map("floors", Area(…))`, used by `Img(…, UseMap("#floors"))` |
| `BDo(dir, …)`            | `dir`              | `BDo(DirRTL, "Hello")`                           |

The argument is the element's only source of that attribute: the same
attribute passed again among the others makes `Render` fail with a duplicate
attribute error. A value the spec does not allow is a render error too: an
empty `src` of `Img` or `Track` (a `SrcSet` does not replace the `src` of an
`<img>`), a `Map` name that is empty or holds ASCII whitespace, and any `BDo`
direction but `DirLTR` and `DirRTL` (`<bdo>` overrides the direction, so
`DirAuto` and the empty `Dir` are invalid). `OptGroup` and `Data` render an
empty argument as an empty attribute, which the spec allows.

Elements whose attribute is optional or depends on the context keep the plain
variadic: `A` (an `<a>` without `href` is a placeholder link), `Script` and
`IFrame` (inline content or `srcdoc` instead of `src`), and `Source` (`src`
inside `<audio>`/`<video>`, `srcset` inside `<picture>`). `Meter`, `Object`
and `Link` require attributes but keep the variadic too: a `<meter>` value is
a number with no empty value to leave out, a `<link>` needs `rel` as well as
`href`, and `<object>` is rarely used. For `<a>` and the common `<link>` and
`<script>` forms, the convenience constructors below take the URL first.

## Convenience constructors

The `*Button`, `OL*`, and `Input*` families above bake a common attribute
into an element. Shortcut constructors extend that idea to the
element-and-attribute pairings you write in almost every document — `<meta>`,
`<script>`, and `<link>` — so one call replaces the boilerplate:

| Function                          | Renders                              |
|-----------------------------------|--------------------------------------|
| `MetaCharset(charset)`            | `<meta charset="…"/>`                |
| `MetaCharsetUTF8`                 | `<meta charset="UTF-8">` as a `Raw` constant |
| `MetaName(name, content)`         | `<meta name="…" content="…"/>`       |
| `MetaProperty(property, content)` | `<meta property="…" content="…"/>` (Open Graph) |
| `MetaViewport(content)`           | `<meta name="viewport" content="…"/>` |
| `ScriptSrc(url, …)`               | `<script src="…"></script>` external classic script |
| `ScriptJSOnce(source)`            | Trusted inline script emitted once at the end of the body per Document render. Standalone fragments include their own copy. |
| `ScriptJS(js…)`                   | `<script>…</script>` inline classic script |
| `ScriptModule(…)`                 | `<script type="module"></script>` ES module |
| `ScriptModuleJS(js…)`             | `<script type="module">…</script>` inline ES module |
| `JSONLD(v)`                       | `<script type="application/ld+json">…</script>` structured data, safe for untrusted values |
| `StyleSheet(href, …)`             | `<link rel="stylesheet" href="…"/>`  |
| `Icon(href, …)`                   | `<link rel="icon" href="…"/>` favicon |
| `LinkPreload(href, as, …)`        | `<link rel="preload" href="…" as="…"/>` |

`JSONLD` marshals `v` with `encoding/json`, whose HTML escaping turns `<`, `>`
and `&` inside strings into `\u003c`, `\u003e` and `\u0026`, so unlike
`ScriptJS` no value can end the script early. A marshal error, a nil `v` or a
`v` marshaling to `null` is deferred to render time (and visible in the
returned element's `Err`). The typed schema.org values of
[`web/schemaorg`](../web/schemaorg) are made for it.

`LinkPreload` takes the typed `As` destination enum (`AsScript`, `AsStyle`,
`AsFont`, …); it is named `LinkPreload` rather than `Preload` because `Preload`
is the media-element preload attribute enum.

A companion family bakes the single most common attribute into the element you
reach for most — an element plus its `class` or `id`, an `<a>` plus its `href`,
a `<label>` plus its `for` — so `DivClass("card", …)` replaces
`Div(Class("card"), …)`:

| Function                          | Renders                              |
|-----------------------------------|--------------------------------------|
| `DivClass(classes, …)`            | `<div class="…">`                    |
| `DivID(id, …)`                    | `<div id="…">`                       |
| `SpanClass(classes, …)`           | `<span class="…">`                   |
| `SpanID(id, …)`                   | `<span id="…">`                      |
| `PClass(classes, …)`              | `<p class="…">`                      |
| `H1Class(classes, …)` … `H6Class` | `<h1 class="…">` … `<h6 class="…">`  |
| `MainClass(classes, …)`           | `<main class="…">`                   |
| `HeaderClass(classes, …)`         | `<header class="…">`                 |
| `FooterClass(classes, …)`         | `<footer class="…">`                 |
| `NavClass(classes, …)`            | `<nav class="…">`                    |
| `SectionClass(classes, …)`        | `<section class="…">`                |
| `SectionID(id, …)`                | `<section id="…">`                   |
| `ArticleClass(classes, …)`        | `<article class="…">`                |
| `ArticleID(id, …)`                | `<article id="…">`                   |
| `AsideClass(classes, …)`          | `<aside class="…">`                  |
| `ULClass(classes, …)`             | `<ul class="…">`                     |
| `OLClass(classes, …)`             | `<ol class="…">`                     |
| `LIClass(classes, …)`             | `<li class="…">`                     |
| `PreClass(classes, …)`            | `<pre class="…">`                    |
| `CodeClass(classes, …)`           | `<code class="…">`                   |
| `FormClass(classes, …)`           | `<form class="…">`                   |
| `FormID(id, …)`                   | `<form id="…">`                      |
| `ButtonClass(classes, …)`         | `<button class="…">` (no type)       |
| `LabelClass(classes, …)`          | `<label class="…">`                  |
| `TableClass(classes, …)`          | `<table class="…">`                  |
| `TRClass`, `THClass`, `TDClass`   | `<tr class="…">`, `<th …>`, `<td …>` |
| `TBodyID(id, …)`                  | `<tbody id="…">`                     |
| `SelectID(id, …)`                 | `<select id="…">`                    |
| `TextAreaID(id, …)`               | `<textarea id="…">`                  |
| `DialogID(id, …)`                 | `<dialog id="…">`                    |
| `AHRef(url, …)`                   | `<a href="…">`                       |
| `LabelFor(id, …)`                 | `<label for="…">`                    |

The `…ID` shortcuts check their id as the required-first-argument constructors
do: an empty id, or one holding ASCII whitespace, makes `Render` return an
error rather than render an id the spec forbids, which a plain `#id` selector
or an id-list attribute such as `aria-describedby` cannot name.

## Children

Children are passed as `...any` and converted at construction time by `mx`'s
`AsComponent`:

| You pass                 | Renders as                                |
|--------------------------|-------------------------------------------|
| `nil`                    | nothing                                   |
| `string`                 | escaped `Text`                            |
| `mx.Component`           | itself (passes through)                   |
| attributes (`mx.Attrib`, `[]mx.Attrib`, `mx.Attribs`, …) | escaped text `name='value'`, space-separated |
| a supported render function (e.g. `func() mx.Component`, `func(context.Context, mx.Writer) error`) | wrapped as a `ComponentFunc` |
| `error` / `fmt.Stringer` | escaped text of `Error()` / `String()`    |
| anything else            | go-pretty representation, escaped as text |

Element constructors and `NewDocument` sort attributes out before converting
children, so attributes reach this conversion only where children are
converted directly, as by `mx.AsComponents` or `mx.ModifyOnRender`. Every shape
`mx.AsAttribs` accepts renders this way, formatted by `mx.AttribStringContext`
with name and value escaped and a nil `mx.Attrib` left out. Each value is
computed on render with the render context, as for an attribute of an element,
so a failing value makes `Render` return its error. A `Component` that also
converts to attributes stays a `Component`.

Non-`Component` values fall through to the last row: rendered with
[go-pretty](https://github.com/domonda/go-pretty) as a compact, single-line form
— structs and pointers tagged with their type name (e.g. `` Item{Name:`x`;Count:3} ``),
slices and maps kept literal — and then escaped, so they can never inject markup. Because that fallback is silent, a value passed by
mistake produces no compile error — it renders as text. Convert non-obvious
children to a `Component` explicitly. The conversion is the `mx.AsComponent`
variable and can be reassigned to change this behavior.

## Attributes

### Free values

Plain functions whose value is an arbitrary string: `Class(...string)`,
`HRef(string)`, `Alt(string)`, `ID(string)`, `Name(string)`, `Src(string)`, and
so on. Many have a `*f` printf variant:

```go
html.Class("btn", "btn-primary")          // class="btn btn-primary"
html.IDf("row-%d", i)                       // id="row-0"
```

Variadic constructors join their arguments the way the attribute expects:
`Class`/`Rel`/`ItemProp` join with spaces, `Accept`/`Sizes`/`SrcSet` with
commas, `Coords` formats `float64`s into a comma list.

### Boolean attributes

HTML boolean attributes are present-or-absent: include them to turn them on,
omit them to leave the attribute off. They are `BoolAttrib` constants, and each
renders as `name="name"` (which HTML treats as equivalent to the bare attribute):

```go
html.Input(html.Type("checkbox"), html.Checked, html.Disabled)
// <input type="checkbox" checked="checked" disabled="disabled"/>
```

All 25 boolean attributes: `Checked`, `Disabled`, `Required`, `Readonly`,
`Selected`, `Multiple`, `Hidden`, `Async`, `Defer`, `AutoFocus`, `AutoPlay`,
`Controls`, `Loop`, `Muted`, `Open`, `Reversed`, `Inert`, `IsMap`, `ItemScope`,
`NoValidate`, `FormNoValidate`, `PlaysInline`, `NoModule`, `Default`, and
`Alpha`.

`BoolAttrib` is exported so you can declare your own: `const MyFlag =
html.BoolAttrib("my-flag")`.

### Fixed-value constants

A few attributes have a small fixed set of values exposed as
`mx.ConstAttrib` constants (defined as `"name=value"`, rendering
`name="value"`):

```go
html.A(html.HRef("/"), html.TargetBlank)   // target="_blank"
html.Form(html.AutoCompleteOff)             // autocomplete="off"
```

Includes `TargetSelf` / `TargetBlank` / `TargetParent` / `TargetTop` /
`TargetUnfencedTop`, `AutoCompleteOn` / `AutoCompleteOff`, and
`HiddenUntilFound`. The invoker `command` attribute has a built-in set too:
`CommandTogglePopover` / `CommandShowPopover` / `CommandHidePopover` for popovers
and `CommandShowModal` / `CommandClose` / `CommandRequestClose` for `<dialog>`.

### Strict keyword enums

Attributes whose value is a closed set of keywords are typed enums in
[`enums.go`](enums.go) rather than `string` constructors or loose `name=value`
constants. Each is a `string` type implementing `mx.Attrib`, so the typed
constants are used directly as attributes:

```go
html.Div(html.DirRTL, html.SpellCheckFalse)
html.Img("/a.png", html.LoadingLazy, html.DecodingAsync)
html.Form(html.MethodPOST, html.EncTypeMultipartFormData)
```

A conversion such as `html.Dir("rtl")` also works for dynamic values, and the
`Valid`/`Validate`/`Enums`/`EnumStrings`/`String` methods (generated by
[`unger.software/go-enum`](https://pkg.go.dev/unger.software/go-enum)) report whether a value
is one of the defined keywords. An out-of-set value (such as `html.Dir("bogus")`)
is not silently emitted: the enum's `AttribValue` returns its `Validate` error,
so rendering the enclosing element fails with that error — the same deferred-error
pattern used by the [`svg`](../svg) package (see
[below](#the-deferred-error-pattern)). The generator is pinned in the nested
[`tools`](../tools) module (kept out of the shipped go-mx dependency tree) and
run with `go generate ./html/...`.

Covered attributes: `autocapitalize`, `autocorrect`, `contenteditable`,
`crossorigin`, `decoding`, `dir`, `enctype`, `enterkeyhint`, `fetchpriority`,
`formenctype`, `formmethod`, `http-equiv`, `inputmode`, `kind`, `loading`,
`method`, `popover`, `popovertargetaction`, `referrerpolicy`, `shape`, `as`,
`capture`, `preload`, `scope`, `spellcheck`, `translate` and `wrap`. Attributes whose value can be a keyword
*or* a free value (`target`, `autocomplete`) stay loose, as do space-separated
token lists (`rel`, `class`).

### Popover API and command buttons

Native popovers and invoker buttons wire up without JavaScript. Mark an element
as a popover with the `Popover` enum (`PopoverAuto`, `PopoverManual`,
`PopoverHint`), then point a control at it by id:

- `PopoverTarget(id)` — the `popovertarget` attribute of a `<button>` or
  `<input>`, naming the popover it toggles.
- The `PopoverTargetAction` enum (`PopoverTargetActionToggle`,
  `PopoverTargetActionShow`, `PopoverTargetActionHide`) picks the action; toggle
  is the default when omitted.

```go
html.Button(html.PopoverTarget("menu"), "Open menu")
html.DivID("menu", html.PopoverAuto, html.P("Popover contents"))
// <button popovertarget="menu">Open menu</button>
// <div id="menu" popover="auto"><p>Popover contents</p></div>
```

The newer invoker-commands API generalizes this to `<dialog>` as well:
`CommandFor(id)` names the target and a `command` attribute picks the action. For
a built-in action use a `Command*` constant directly (they are `mx.ConstAttrib`,
see [Fixed-value constants](#fixed-value-constants)); for an author-defined custom
command — which must start with two hyphens — use the `Command(value)`
constructor, e.g. `Command("--rotate")`:

```go
html.Button(html.CommandFor("dlg"), html.CommandShowModal, "Edit")
// <button commandfor="dlg" command="show-modal">Edit</button>
```

### Typed and numeric helpers

Where a value has a natural Go type, the constructor takes it and formats the
string for you:

| Constructor                  | Signature                | Renders            |
|------------------------------|--------------------------|--------------------|
| `Cols` / `Rows`              | `(int)`                  | `cols="40"`        |
| `ColSpan` / `RowSpan`        | `(int)`                  | `colspan="2"`      |
| `MaxLength` / `MinLength`    | `(int)`                  | `maxlength="255"`  |
| `High` / `Low` / `Optimum`   | `(float64)`              | `high="0.8"`       |
| `Coords`                     | `(...float64)`           | `coords="0,0,10"`  |
| `Draggable`                  | `(bool)`                 | `draggable="true"` |
| `WidthPx` / `HeightPx`       | `(float64)`              | `width="64px"`     |
| `WidthEm` / `HeightEm`       | `(float64)`              | `width="4em"`      |

`Width`, `Height`, `Min`, `Max`, `Step`, `Size`, `SpanAttr`, `Start`,
`TabIndex`, `Value`, and `Attrib` are generic over `AttribValue` (strings as
well as signed/unsigned integers and floats), so both `Width(100)` and
`Width("100%")` work. The `*Px`/`*Em` variants are convenience wrappers that
append the unit.

### `data-*` attributes

```go
html.Div(html.DataAttr("user-id", "42"))         // data-user-id="42"
html.Div(html.DataAttrf("count", "%d", n))        // data-count="3"
```

### Event handlers

Every standard HTML event handler attribute has an `On*` constructor taking the
script string to run: `OnClick`, `OnChange`, `OnInput`, `OnSubmit`, `OnLoad`,
`OnKeyDown`, `OnMouseOver`, … (and the window-level ones like `OnBeforeUnload`,
`OnPopState`). For interactivity without inline JavaScript, see the
[`hx`](../hx) package.

```go
html.Button(html.OnClick("save()"), "Save")
```

### Name collisions: the `Attr` / `Elem` suffixes

Some HTML element names and attribute names are identical (`<cite>` the element
vs the `cite` attribute), and `<template>` collides with the `html.Template`
struct. Where a collision exists, the element keeps the plain name and the
attribute gets an `Attr` suffix — or vice-versa where the attribute or type is
more common:

| HTML name  | Element constructor | Attribute constructor |
|------------|---------------------|-----------------------|
| `cite`     | `Cite`              | `CiteAttr`            |
| `content`  | — (obsolete)        | `ContentAttr`         |
| `data`     | `Data`              | `DataAttr` (`data-*`) |
| `form`     | `Form`              | `FormAttr`            |
| `label`    | `Label`             | `LabelAttr`           |
| `slot`     | `Slot`              | `SlotAttr`            |
| `span`     | `Span`              | `SpanAttr`            |
| `style`    | `StyleElem`         | `Style`               |
| `title`    | `TitleElem`         | `Title`               |
| `template` | `TemplateElem` (avoids `html.Template`) | — |

(`Lang` and `Language` are both attributes — they map to the distinct `lang` and
`language` HTML attributes.)

## Text, raw HTML, and escaping

| Value / function       | Behavior                                  |
|------------------------|-------------------------------------------|
| `Text("a < b")`        | escaped text node → `a &lt; b`            |
| `Textf("%d", n)`       | `fmt`-formatted, then escaped             |
| `Raw("<b>x</b>")`      | emitted verbatim — you vouch for it       |
| `RawBytes([]byte…)`    | same as `Raw` for a byte slice            |
| `Escape(s)`            | returns the escaped string                |
| `WriteEscaped(w, s)`   | writes escaped to an `io.Writer`          |
| `WriteRaw(w, s)`       | writes verbatim to an `io.Writer`         |

`Raw` is the trusted-HTML escape hatch: never pass user input to it. A bare
`string` child is always escaped, so the safe path is the default.

Named HTML character references live in the [`html/entity`](entity) subpackage
as `mx.Raw` constants, kept out of `html` so their short names don't collide
with element and attribute constructors. It covers markup characters, spaces,
currency signs, legal marks (`Copyright` ©, `Registered` ®, `Trademark` ™),
punctuation, quotation marks, math and comparison signs, arrows, and card suits:

```go
html.P("Total: ", entity.Euro, "9.99 ", entity.Copyright, " 2026")
```

## Conditional rendering and iteration

Re-exported from `mx` so you can keep one import:

```go
html.If(loggedIn, html.Span("Welcome")).Else(html.A(html.HRef("/login"), "Log in"))

html.UL(
    html.ForEach(items, func(s string) *mx.Element {
        return html.LI(s)
    }),
)
```

- `If(cond, comps...)` returns an `mx.IfElse` with `.Else(...)`.
- `Iff(condFunc, comps...)` is like `If` but takes the condition as a
  `func() bool`; the func is called immediately when the `IfElse` is built.
- `ForEach(slice, fn)` maps a slice to components; `ForEachIter(seq, fn)` does the
  same for an `iter.Seq`.

## Documents and serving

`Document` assembles a complete `<!DOCTYPE html>` page and is itself a
`Component`:

```go
type Document struct {
    Lang         string            // <html lang> tag; "" omits it
    HTMLAttribs  []mx.Attrib       // more <html> attributes, after lang

    Title        string            // <title> text; "" omits it
    Meta         map[string]string // name  -> content, sorted by name
    MetaProperty map[string]string // property -> content (Open Graph, …)
    Stylesheets  []string          // <link rel="stylesheet"> hrefs, in order
    Style        string            // inline <style> after the stylesheets, unescaped
    HeadCustom   mx.Component      // extra <head> content, last

    BodyAttribs  []mx.Attrib       // <body> attributes
    BodyChildren mx.Components     // children of <body>
}
```

`NewDocument(title, body...)` is the quick constructor. It sorts its variadic
arguments like an element constructor — attributes go to `BodyAttribs`
(`NewDocument("T", html.Class("dark"), content)` → `<body class="dark">`) and
everything else goes to `BodyChildren` (which stays nil if no children are
passed) — with two exceptions:

- A `mx.Component` is always treated as a child, even if it also provides
  attributes.
- A static `lang` attribute (`mx.Attribute` or `mx.ConstAttrib`, such as
  `html.Lang("de")`) sets `Document.Lang` on `<html>` instead of going to
  `<body>`: `NewDocument("Seite", html.Lang("de"), content)` →
  `<html lang="de">`. A non-static `lang` or a second `lang` returns an error
  from `Render`.

Nil arguments and nil `mx.Attrib` entries inside slices (including typed nils,
via `mx.IsNilAttrib`) are skipped. Rendering writes `<head>` with a UTF-8
`<meta>`, `<title>`, sorted `Meta` and `MetaProperty` tags, `Stylesheets`,
inline `Style`, and `HeadCustom`, followed by `<body>`.

`NewDocument` is for a page that needs only a title and a body (plus an
optional `lang`). As soon as other fields are set (meta tags, stylesheets, head
content), write a `&html.Document{…}` literal instead of mutating fields one by
one:

```go
doc := &html.Document{
    Lang:         "en",
    Title:        "Styled",
    Stylesheets:  []string{"/static/app.css"},
    HeadCustom:   html.ScriptSrc("/static/app.js"),
    BodyChildren: mx.Components{html.H1("Hi")},
}
```

Set `Lang` to emit `<html lang="…">` (`&html.Document{Lang: "de-AT"}` →
`<html lang="de-AT">`) — the WCAG 3.1.1 attribute every non-English page needs.
An empty string renders a bare `<html>` tag. Non-empty values must match the
BCP 47 character set (`[A-Za-z]{1,8}(-[A-Za-z0-9]{1,8})*`), or `Render` returns
an error. `ValidLangTag(tag)` exposes that check directly.

`HTMLAttribs` and `BodyAttribs` add further attributes to `<html>` and `<body>`
(for example, theme classes on `<body>` or `class="no-js"` on `<html>`):

```go
&html.Document{
    Lang:         "en",
    HTMLAttribs:  []mx.Attrib{html.Class("no-js")},
    BodyAttribs:  []mx.Attrib{html.Class("home page-template"), html.ID("top")},
    BodyChildren: mx.Components{content},
}
// <html lang="en" class="no-js"> … <body class="home page-template" id="top">
```

Validation and rendering rules for `HTMLAttribs` and `BodyAttribs`:

- Names are checked and values are escaped and quoted like any element (empty
  values render as `name=""`), with `HTMLAttribs` rendered after `lang` in
  order.
- `Render` returns an error for a `lang` attribute in `HTMLAttribs` (set
  `Document.Lang` instead), and in either slice for a nil entry, an invalid
  attribute name, or a duplicate name (matched case-insensitively).
- All `HTMLAttribs` errors and structural `BodyAttribs` checks fail `Render`
  before any bytes are written; a dynamic `BodyAttribs` value that fails on
  evaluation surfaces when `<body>` is written.
- `BodyChildren` are always rendered as children of `<body>` (values that also
  implement `mx.AttribProvider` are not promoted to `<body>` attributes).

Serving:

| Method / function                 | What it does                          |
|-----------------------------------|---------------------------------------|
| `(*Document).ServeHTTP`           | Makes `*Document` an `http.Handler`: renders the page with an indenting `CheckedWriter` |
| `(*Document).Serve(addr)`         | `ListenAndServe` serving just this document |
| `Serve(addr, component)`          | `ListenAndServe` for any `mx.Component` |
| `DOCTYPE`                         | The `<!DOCTYPE html>` `Raw` constant  |

Both serving paths set `Content-Type: text/html; charset=utf-8` and turn a
render error into a 500 via `mx.RespondNonContextError`, which never leaks the
error string to the client and passes the error to `mx.ReportError` instead.

```go
page := html.NewDocument("Hello",
    html.H1("Hello, go-mx"),
    html.P("Type-safe HTML, rendered in Go — no templates."),
)
http.Handle("/", page)
log.Fatal(http.ListenAndServe(":8080", nil))
```

## Forms

`html.FieldDecider` is the plain-HTML implementation of `mx.FieldDecider`. Paired
with `mx.ReflectFormHandler`, it renders, parses, and validates a form for a
struct type, picking an `<input>` / `<select>` / `<textarea>` per field from its
detected kind and `form:"…"` tag:

```go
type Signup struct {
    Email string `form:"required,placeholder=you@example.com"`
    Age   *int   `form:"min=13"` // a pointer, so it may stay empty
    Bio   string `form:"widget=textarea,help=Tell us about yourself"`
}

handler := mx.ReflectFormHandler(
    nil, // load: nil = submit-only form, seeded with new(Signup)
    func(ctx context.Context, s *Signup) error {
        // persist s; return an mx.FieldErrors to show per-field errors
        return nil
    },
    html.FieldDecider, // or install app-wide with mx.Middleware(html.FieldDecider)
)
http.Handle("/signup", handler)
```

The handler renders the `<form>` on GET, and on POST parses **only the fields it
rendered** (an allowlist that defends against mass-assignment), runs the
validation chain, and either re-renders with inline errors or 303-redirects on
success. `FieldDecider` handles the full `mx.FieldKind` dispatch — strings,
numbers, bools, dates, files, enums, enum sets — plus the `__clear` sentinel for
nullable fields and for optional `sensitive` text, number and date fields,
where it renders ticked while nothing is stored. The layered renderers in [`hx`](../hx) and
[`shadcn`](../shadcn) wrap this decider, customizing the kinds they care about
and delegating the rest.

Common tag keys (comma-separated inside `form:"…"`):

- **Visibility and editability:** `required`, `readonly`, `hidden`, `-` (skip),
  `sensitive` (never echoes the value; leaving a text, number, or date input
  blank preserves the stored value; implied by `widget=password`).
- **Labels and hints:** `label=…`, `placeholder=…`, `help=…`,
  `autocomplete=…`, `inputmode=…`, `accept=…` (file picker filter).
- **Constraints:** `pattern=…`, `min=…`, `max=…`, `step=…`, `minlength=…`,
  `maxlength=…` (enforced on the server too).
- **Structure and options:** `section=…`, `nested`, `repeatable`, `maxrows=…`,
  `key`, `options=…` (named option provider).
- **Widgets (`widget=…`):** `textarea`, `email`, `url`, `tel`, `password`,
  `date`, `datetime`, `time`, `datepicker` (date input here, calendar popover
  in `shadcn`), `radio`, `combobox` (`<select>` here, searchable
  `shadcn.Combobox` in `shadcn`), `file`, and more.

## Templates and table views

- `Template{File, Data, Funcs}` is a `Component` that parses a **`text/template`**
  glob on each render and executes it directly into the writer — an interop
  bridge for trusted template files. Because it uses `text/template` rather than
  `html/template`, it performs **no HTML escaping** on `Data`; never pass
  untrusted user input to it.
- `TableView` is an interface (`Title`, `Columns`, `NumRows`, `Cell`) for types
  that expose tabular data in a uniform way.

## The deferred-error pattern

Element and attribute constructors return a single value and never a separate
error, so the nested, variadic form composes cleanly. A constructor that detects
an invalid input does not panic or drop it — it returns a value that reports the
error at render time:

- An invalid keyword enum (`html.Dir("bogus")`) renders the enclosing element
  with that error: `(*mx.Element).String()` returns
  `mx.Element.String: invalid value "bogus" for type html.Dir`, and a real
  render returns the error from `Render`.
- `mx.NewErrElement(err)` builds an element whose `Render` returns `err`;
  `mx.ErrAttrib` does the same for an attribute.

A build-time problem is therefore never lost — it surfaces the first time the
affected subtree is rendered. See the
[`mx` package docs](https://pkg.go.dev/unger.software/go-mx#hdr-Deferred_errors)
for the full rationale.

## Online sources

### HTML Elements

- [MDN Web Docs - HTML elements reference](https://developer.mozilla.org/en-US/docs/Web/HTML/Element)
- [WHATWG HTML Living Standard - Elements](https://html.spec.whatwg.org/multipage/indices.html#elements-3)
- [W3Schools HTML Element Reference](https://www.w3schools.com/tags/)

### HTML Attributes

- [MDN Web Docs - HTML attribute reference](https://developer.mozilla.org/en-US/docs/Web/HTML/Attributes)
- [WHATWG HTML Living Standard - Attributes](https://html.spec.whatwg.org/multipage/indices.html#attributes-3)
- [W3Schools HTML Attribute Reference](https://www.w3schools.com/tags/ref_attributes.asp)

### Void Elements (Self-Closing)

- [MDN Web Docs - Void elements](https://developer.mozilla.org/en-US/docs/Glossary/Void_element)
- [WHATWG HTML Living Standard - Void elements](https://html.spec.whatwg.org/multipage/syntax.html#void-elements)

### Boolean Attributes

- [MDN Web Docs - Boolean attributes](https://developer.mozilla.org/en-US/docs/Glossary/Boolean/HTML)
- [WHATWG HTML Living Standard - Boolean attributes](https://html.spec.whatwg.org/multipage/common-microsyntaxes.html#boolean-attributes)

### Additional Resources

- [All HTML elements and attributes](https://github.com/nickytonline/all-html-elements-and-attributes) - Comprehensive list
- [Can I use](https://caniuse.com/) - Browser compatibility tables
- [Use HTML without JavaScript (HTMHell Advent Calendar 2025)](https://www.htmhell.dev/adventcalendar/2025/27/)
