# svg

[![Go Reference](https://pkg.go.dev/badge/unger.software/go-mx/svg.svg)](https://pkg.go.dev/unger.software/go-mx/svg)

> [!IMPORTANT]
> **New import path: `unger.software/go-mx/svg`**.
> Earlier commits are `github.com/ungerik/go-mx/svg`. The code stays in this GitHub repository;
> replace the old path in your imports and `go.mod`.

Maps SVG elements and attributes to go-mx the same way the [`html`](../html)
package maps HTML: every element is a function returning a `*mx.Element`, and
every attribute is a function returning an `mx.Attrib` (or a constant
implementing it, such as `XMLNS` or `FillRuleEvenodd`).

```go
import "unger.software/go-mx/svg"

doc := svg.Root(
    svg.ViewBox(0, 0, 100, 100),
    svg.Circle(svg.CX(50), svg.CY(50), svg.R(40), svg.Fill("tomato")),
)
// <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="50" cy="50" r="40" fill="tomato"></circle></svg>
```

## Rendering to PDF

Besides rendering to markup, an `svg`-built element tree can be drawn into a
PDF as native vector graphics with the [`pdf`](../pdf) package's `pdf.SVG`
component (a best-effort renderer covering shapes, paths, transforms,
viewports and basic text — see [`pdf/README.md`](../pdf/README.md#svg-rendering)).

## Relationship to the `html` package

The [`html`](../html) package has no `<svg>` constructor of its own — it does not
provide the SVG element/attribute vocabulary, `xmlns` namespace handling, or
numeric attribute values. Build all SVG content with this `svg` package: use
`svg.Root` for a standalone document (it prepends the `xmlns` namespace) or
`svg.SVG` for an inline `<svg>` embedded in an HTML page.

Note one naming difference from `html`: **`svg.Text` is the `<text>` element
constructor**, not an alias for `mx.Text`. Pass plain `string` children (or
`svg.Textf` / `mx.Text`) for escaped text inside SVG elements.

## Conventions

- **No void elements.** SVG has none — every element may contain children such
  as `<title>`, `<desc>`, `<metadata>` or animation elements, so element
  constructors take `attribsChildren ...any` (the only exception is
  `StyleElem(css string)`). Childless elements render with an explicit close tag
  (`<rect ...></rect>`); use `VoidElement` for the compact self-closing form
  when needed.
- **camelCase preserved.** SVG element and attribute names are case-sensitive:
  `LinearGradient` → `linearGradient`, `ViewBox` → `viewBox`,
  `FeGaussianBlur` → `feGaussianBlur`.
- **Element vs. attribute name collisions** keep the clean name for the element
  and suffix the attribute with `Attr`: `Filter`/`FilterAttr`,
  `Mask`/`MaskAttr`, `ClipPath`/`ClipPathAttr`, `Path`/`PathAttr`.
- **`Root` vs. `SVG`.** `Root` prepends the `xmlns` namespace for standalone
  documents; `SVG` is the plain `<svg>` element for inline embedding in HTML.
- **`StyleElem(css)` vs. `Style(value)`.** `StyleElem(css)` renders a `<style>`
  element with raw (unescaped) CSS; `Style(value)` is the presentation
  attribute.

## Attributes

Each constructor is typed for what its SVG value can actually be:

- **Number or string** (generic over [`AttribValue`](attributes.go)) for
  `<length-percentage>`, keyword-or-number, and similar mixed values, so number
  literals and strings both work: `svg.CX(50)`, `svg.StrokeWidth(1.5)`,
  `svg.Width("100%")`, `svg.RX("auto")`, `svg.FontWeight("bold")`.
- **`float64`** for single plain numbers (`svg.StrokeMiterLimit(4)`,
  `svg.K1(0.5)`), **`int`** for integer-only attributes (`svg.NumOctaves(3)`,
  `svg.TargetX(1)`), and fixed `float64` tuples such as
  `svg.ViewBox(minX, minY, width, height float64)`.
- **`...float64`** for variable-length space-separated number lists:
  `svg.Points(0, 0, 10, 10)`, `svg.StdDeviation(2, 3)`,
  `svg.KernelMatrix(0, 1, 0, 1, -4, 1, 0, 1, 0)`.
- **`string`** for values that are never numeric: keywords, colors, URLs, path
  data, transforms, and animation timing (`svg.Fill("tomato")`, `svg.D("M0 0…")`,
  `svg.Transform("rotate(45)")`, `svg.Dur("2s")`).

A few number lists use semicolons rather than spaces: `svg.KeyTimes(0, 0.5, 1)`
and `svg.KeyPoints(...)` render `;`-separated, and `svg.KeySplines(...)` groups
its values four per spline (`x1 y1 x2 y2`). `KeySplines` returns an
`mx.ErrAttrib` when the count is not a non-empty multiple of four, so rendering
the enclosing element fails instead of emitting an invalid spline list. (`Class`
stays `...string` for multiple class names.) The generic `Attrib` constructor
is the escape hatch for any attribute without a dedicated function.

## Strict keyword enums

Attributes whose value is a closed set of keywords (`fill-rule`,
`stroke-linecap`, `text-anchor`, the `*Units` family, blend modes, `calcMode`,
…) are typed enums in [`enums.go`](enums.go) rather than `string` constructors.
Each is a `string` type implementing `mx.Attrib`, so the typed constants are
used directly as attributes:

```go
svg.Path(svg.D("M0 0…"), svg.FillRuleEvenodd, svg.StrokeLineCapRound)
```

A conversion such as `svg.TextAnchor("middle")` also works for dynamic values,
and the `Valid`/`ValidOr`/`Validate`/`Enums`/`EnumStrings`/`String` methods
(generated by
[`unger.software/go-enum`](https://pkg.go.dev/unger.software/go-enum)) report
whether a value is one of the defined keywords. An out-of-set value (such as
`svg.TextAnchor("bogus")`) is not silently emitted: the enum's `AttribValue`
returns its `Validate` error, so rendering the enclosing element fails — the
same deferred-error pattern as `KeySplines`. The generator is pinned in the
nested [`tools`](../tools) module (kept out of the shipped go-mx dependency
tree) and run with `go generate ./svg/...`.

## Online Sources

### SVG Elements

- [MDN Web Docs - SVG element reference](https://developer.mozilla.org/en-US/docs/Web/SVG/Element)
- [SVG 2 Specification - Element index](https://www.w3.org/TR/SVG2/eltindex.html)

### SVG Attributes

- [MDN Web Docs - SVG attribute reference](https://developer.mozilla.org/en-US/docs/Web/SVG/Attribute)
- [SVG 2 Specification - Attribute index](https://www.w3.org/TR/SVG2/attindex.html)
- [MDN Web Docs - SVG presentation attributes](https://developer.mozilla.org/en-US/docs/Web/SVG/Attribute/Presentation)
