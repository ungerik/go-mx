# pdf

[![Go Reference](https://pkg.go.dev/badge/unger.software/go-mx/pdf.svg)](https://pkg.go.dev/unger.software/go-mx/pdf)

> [!IMPORTANT]
> **New import path: `unger.software/go-mx/pdf`**.
> Earlier commits are `github.com/ungerik/go-mx/pdf`. The code stays in this GitHub repository;
> replace the old path in your imports and `go.mod`.

Composable PDF rendering primitives structured like the go-mx
[`html`](../html) package, but rendering to PDF through a **natively included
engine** instead of an HTML markup writer — with **no external PDF
dependency**. The PDF engine is inlined from
[`codeberg.org/go-pdf/fpdf`](https://codeberg.org/go-pdf/fpdf) v0.12.0 (MIT, see
[`THIRD-PARTY-LICENSES.md`](../THIRD-PARTY-LICENSES.md)) and adapted to the
component model, so `pdf` is a normal package of the root module — no separate
`go.mod`.

```go
import "unger.software/go-mx/pdf"

doc := pdf.NewDocument("Invoice",
    pdf.Font(pdf.Helvetica, pdf.StyleBold, 24),
    pdf.Paragraph("Hello, PDF!"),
    pdf.MoveDown(4),
    pdf.Save( // scoped style — restored after these children
        pdf.TextColor(pdf.Gray50),
        pdf.Font(pdf.Helvetica, pdf.StyleRegular, 10),
        pdf.Paragraph("Generated with go-mx/pdf."),
    ),
)
err := doc.OutputFile(ctx, "hello.pdf")
```

> The previous wrapper around the *external* fpdf dependency lives on in its
> own repository, [`go-mx-fpdf`](https://github.com/ungerik/go-mx-fpdf), as the
> byte-for-byte parity baseline of this package. New code should import
> `unger.software/go-mx/pdf`.

## Relationship to the `html` package

The mapping to `html` is deliberate, so the two packages feel the same:

| `html` / `mx`                       | `pdf`                                  |
| ----------------------------------- | -------------------------------------- |
| `Component` (`Render(ctx, Writer)`) | `Component` (`Render(ctx, *Renderer)`) |
| markup `Writer`                     | `Renderer` (the inlined PDF engine)    |
| `Components`, `If`, `ForEach`       | `Components`, `If`, `ForEach`          |
| `html.Document`                     | `pdf.Document`                         |
| elements (`Div`, `P`, …)            | primitives (`Paragraph`, `Rect`, …)    |
| attributes (`Class`, `Style`, …)    | state components (`Font`, `TextColor`, …) |

The crucial difference is that **PDF has no element tree**. HTML is a retained
tree of nested elements with attributes; the PDF engine is an *imperative,
stateful* drawing API where the current page, cursor, font and colors persist
from call to call. So the pdf primitives are thin wrappers around that state
machine, not a tree, and "attributes" become **state components** (`Font`,
`TextColor`, …) that mutate the renderer until changed. Use
[`Save`](#scoping-state-with-save) to scope a state change to a group of
children.

## The `Renderer`

`Renderer` **is** the inlined PDF engine, so **every engine method is available
directly** and any primitive can be expressed in raw engine calls when the
typed helpers do not cover it:

```go
r := pdf.NewRendererA4Portrait()
r.AddPage()
r.SetDrawColor(255, 0, 0) // raw engine call
pdf.Line(10, 10, 100, 10).Render(ctx, r) // typed primitive
```

Component-model constructors build a renderer from typed values:
`NewRenderer(orientation, unit, size)`, `NewRendererA4Portrait`,
`NewRendererA4Landscape`, `NewRendererLetterPortrait`. The low-level engine
constructors `New(orientation Orientation, unit Unit, pageSize PageSize,
fontDirStr string)` and `NewCustom(*Init)` are also exported for full control. The renderer also
adds in-memory asset helpers (`LoadUTF8FontBytes`, `LoadUTF8FontReader`) — see
[In-memory assets](#in-memory-assets) — and page-measurement helpers
(`ContentWidth`, `ContentHeight`, `RemainingHeight`) for layout code that must
respect the margins and the page-break trigger.

## Primitives

- **Text** — `Text`, `Textf`, `Cell`, `CellFormat`, `MultiCell`, `Paragraph`,
  `TextAt`, `Ln`, `NewLine`. A bare `string` child becomes flowing `Text`.
- **Vector** — `Line`, `Rect`, `RoundedRect`, `Circle`, `Ellipse`, `Polygon`.
- **SVG** — `SVG` renders an element tree built with the go-mx
  [`svg`](../svg) package as native vector graphics (best effort, see
  [below](#svg-rendering)).
- **Images** — `Image` (file path), `ImageReader` / `ImageBytes` (in memory).
- **State** — `Font`, `FontSize`, `TextColor`, `FillColor`, `DrawColor`,
  `LineWidth`, `LineCap`, `LineJoin`, `X`, `Y`, `XY`, `MoveDown`, `MoveRight`.
- **Layout** — `Page`, `PageFormat`, `Document`.
- **Tables** — the separate [`pdf/pdftable`](pdftable) package builds
  data tables on these primitives: measured columns, wrapped cells, styled
  headers, grid rules and page-breaking rows.

The first drawing primitive (or the first `Page`) automatically opens page one,
so a one-page document does not need an explicit `Page`.

### Shortcuts and constants

Closed-set values are **typed enums** with generated `Valid` / `Validate` /
`Enums` / `EnumStrings` methods (via `go generate ./...`, the go-enum tool
pinned in the `tools` module), so the compiler guides you and values can be
validated:

- `Orientation` (`OrientationPortrait`, `OrientationLandscape`)
- `Unit` (`UnitPoint`, `UnitMillimeter`, `UnitCentimeter`, `UnitInch`)
- `PageSize` (`PageSizeA1`–`PageSizeA8`, `PageSizeLetter`, `PageSizeLegal`,
  `PageSizeTabloid`)
- `FontStyle` (`StyleRegular`, `StyleBold`, `StyleItalic`, `StyleUnderline`,
  `StyleStrikeOut`, and every combination, e.g. `StyleBoldItalic`) — named
  combos double as concatenations in canonical `B-I-U-S` order:
  `StyleBold + StyleItalic == StyleBoldItalic` (reverse order fails `Valid()`)
- `Border` (`BorderNone`, `BorderFull`, the four edges, and every combination,
  e.g. `BorderLeftTop`) — named combos double as concatenations in canonical
  `L-T-R-B` order: `BorderLeft + BorderTop == BorderLeftTop` (reverse order
  fails `Valid()`)
- `HAlign` (`AlignLeft`, `AlignCenter`, `AlignRight`, `AlignJustify`) and
  `VAlign` (`AlignTop`, `AlignMiddle`, `AlignBottom`, `AlignBaseline`) — two
  single-choice axes for cell text alignment
- `DrawOp` (`Stroke`, `FillShape`, `FillStroke`)
- `LnPos` (`LnRight`, `LnNewline`, `LnBelow`)
- `LineCapStyle` (`CapButt`, `CapRound`, `CapSquare`)
- `LineJoinStyle` (`JoinMiter`, `JoinRound`, `JoinBevel`)
- `BlendMode` (`BlendModeNormal`, `BlendModeMultiply`, …) for `Renderer.SetAlpha`
- `ImageType` (`ImagePNG`, `ImageJPEG`, `ImageGIF`) for in-memory images
- `AFRelationship` (`AFRelationshipAlternative`, `AFRelationshipData`, …) for
  attachments declared as PDF/A-3 associated files — see [Embedded files and
  XMP metadata](#embedded-files-and-xmp-metadata-zugferd--factur-x)

The only genuinely open value is the **font family** name, a plain `string`
because any registered font is valid: `Helvetica`, `Arial`, `Times`, `Courier`,
`Symbol`, `ZapfDingbats`, or any family added with `LoadUTF8Font…`.

Plus the RGB `Color` type with named colors (`Black`, `White`, `Red`, …), `RGB`,
`Gray`, and a CSS-style `Hex` / `MustHex` parser, and `Point` with the
`Pt(x, y)` helper.

The shortest path to a one-page document is `Paragraph`, which is a full-width,
auto-line-height, left-aligned `MultiCell` — the PDF analog of `<p>`.

### Scoping state with `Save`

```go
pdf.Save(
    pdf.TextColor(pdf.Red),
    pdf.Font(pdf.Times, pdf.StyleItalic, 14),
    pdf.Paragraph("only this text is red and italic"),
)
```

`Save` captures and restores the font (family, style and size), the
text/fill/draw colors, the line width, the line cap/join styles and the cursor
position, using the engine's getters — so it works whether the state was set
through this package or the raw renderer. The **dash pattern** and
**alpha/blend mode** are not captured or restored by `Save` (reset them
explicitly if you change them inside the scope; `SVG` saves and restores both
separately). The cursor restore assumes children stay on the same page — if
they trigger an automatic page break, the restored position lands on the new
page, so `Save` is for scoping style, not page flow.

## SVG rendering

`SVG` draws an SVG element tree from the go-mx [`svg`](../svg) package into a
box, as native PDF vector graphics — the vector counterpart of `Image`:

```go
icon := svg.SVG(
    svg.ViewBox(0, 0, 24, 24),
    svg.Circle(svg.CX(12), svg.CY(12), svg.R(10), svg.Fill("tomato")),
    svg.Path(svg.D("M6 12 L18 12"), svg.Stroke("white"), svg.StrokeWidth(2)),
)
pdf.SVG(icon, 20, 40, 30, 30) // x, y, w, h in document units
```

A zero `w` or `h` is derived from the SVG's aspect ratio; both zero uses its
intrinsic size. The rendering is a deliberate **best effort**, not a full SVG
engine:

- **Supported:** shapes (`rect`, `circle`, `ellipse`, `line`, `polyline`,
  `polygon`, and `path` with the full `d` syntax including arcs), containers
  (`svg` including nested viewports with `viewBox` and `preserveAspectRatio`,
  `g`, `a` without PDF links, and `switch` rendering its first supported child
  with no conditional processing), basic filled `text`/`tspan`, presentation
  attributes (`fill`, `fill-rule`, `fill-opacity`, `stroke`, width/opacity/cap/
  join/dasharray/dashoffset, `opacity`, `color`/`currentColor`, `transform`,
  `display`, `visibility`, font and `text-anchor`), inline `style="…"`, and
  hex/`rgb()`/`rgba()`/`hsl()`/`hsla()`/CSS keyword colors.
- **Skipped or approximated:** gradients, patterns, clip paths, masks, filters,
  markers, `use`/`symbol`, images, animation, CSS stylesheets, and
  `foreignObject` are skipped silently; group opacity is approximated by
  multiplying it into the children.
- **Errors, fonts, and state:** malformed values (colors, lengths, transforms,
  path data) return an error. Generic font families map to core fonts, and
  registered renderer fonts match by name. The graphics state (including dash
  pattern and alpha/blend mode) is restored afterwards.

The committed visual reference for the supported feature set is
`testdata/svg_reference.pdf`, rendered by `TestSVGGoldenPDF` (regenerate with
`go test ./pdf -run TestSVGGoldenPDF -update`).

## In-memory assets

No asset needs to live on disk. Images draw from memory with `ImageReader` /
`ImageBytes`:

```go
pdf.ImageBytes("logo", pdf.ImagePNG, pngBytes, 20, 40, 30, 30)
```

The `name` argument is the engine's image cache key — reuse it to draw the same
image without re-decoding, and give distinct images distinct names.

Fonts load from memory through the renderer. `LoadUTF8FontBytes` /
`LoadUTF8FontReader` register an embedded TrueType font and switch the
translator to identity so non-Latin text works without any `.ttf` file:

```go
r := doc.NewRenderer()
r.LoadUTF8FontBytes("DejaVu", pdf.StyleRegular, ttfBytes)
// then select it: pdf.Font("DejaVu", pdf.StyleRegular, 12)
```

The remaining assets are already in-memory-capable on the `Renderer`:
metrics-format fonts via `AddFontFromBytes` / `AddFontFromReader`, file
attachments via `SetAttachments` (the `Attachment` carries its bytes), and XMP
metadata via `SetXmpMetadata` — see the next section for the typed layer over
both.

## Embedded files and XMP metadata (ZUGFeRD / Factur-X)

Any file can be embedded in a document, and `XMPMetadata` builds the
document-level XMP packet — together the PDF-side building blocks of
PDF/A-3 hybrid formats like ZUGFeRD/Factur-X e-invoices. An `Attachment`
carries its bytes; a non-empty `Relationship` additionally declares it as a
PDF/A-3 **associated file** (listed in the catalog's `/AF` array with that
`/AFRelationship`), and `MIMEType` types the embedded stream:

```go
doc := pdf.NewDocument("Invoice R2024-001",
    pdf.Paragraph("Invoice R2024-001"),
)
doc.Author = "ACME GmbH"
doc.Attachments = []pdf.Attachment{{
    Content:      invoiceXML, // the Factur-X / ZUGFeRD invoice XML
    Filename:     "factur-x.xml",
    Description:  "Factur-X invoice",
    Relationship: pdf.AFRelationshipAlternative,
    MIMEType:     "text/xml",
}}
doc.XMP = &pdf.XMPMetadata{
    PDFAPart: 3, // PDF/A-3, conformance level defaults to "B"
    FacturX:  &pdf.FacturX{ConformanceLevel: pdf.FacturXEN16931},
}
```

`XMPMetadata` covers the Dublin Core, basic XMP, Adobe PDF and PDF/A
identification schemas; `FacturX` adds the Factur-X PDF/A extension schema
declaration and the `fx:` properties (document type, file name, version and
conformance level — the latter must be set explicitly to match the embedded
XML). The packet itself is generated with the go-mx [`xml`](../xml) package.

The document wiring keeps the pieces mutually consistent for PDF/A validators:

- Empty XMP fields fall back to the document metadata.
- The info dictionary receives the same producer and fully-specified
  creation/modification timestamps as the XMP packet.
- A Factur-X declaration whose `DocumentFileName` has no matching attachment
  (or whose attachment is missing `Relationship` or `MIMEType`) fails the
  render.
- The PDF/A-required file identifier is written to the trailer whenever XMP
  metadata is present.

On a raw `Renderer`, build the packet with `XMPMetadata.XML` and pass it to
`SetXmpMetadata`.

Two limitations to be aware of: XMP metadata cannot be combined with
`SetProtection` (the RC4 encryption would encrypt the metadata stream, which
PDF/A forbids — the combination is an error in either call order), and
attachments embedded via `AddAttachmentAnnotation` (page-annotation links)
are not listed in the catalog `/AF` array — only document-level attachments
(`Document.Attachments` / `SetAttachments`) become associated files.

Full PDF/A-3 conformance additionally requires every font to be embedded
(use a UTF-8 TrueType font — the standard core fonts are never embedded) and
an ICC output intent (`AddOutputIntent`). The engine does not validate
conformance; check the output with a validator like veraPDF.

## `Document`

`Document` carries metadata, page setup, a default font, optional per-page
`Header`/`Footer`, document-level `Attachments` and `XMP` metadata (see
[above](#embedded-files-and-xmp-metadata-zugferd--factur-x)), and the body.
It renders to a `Renderer`, an `io.Writer` (`Output`), a `[]byte` (`Bytes`),
a file (`OutputFile`), or an `http.ResponseWriter` (`ServeHTTP`, served as
`application/pdf` with a generic 500 on failure, reporting the underlying error
to `mx.ReportError`). All page-setup fields default
to A4 / portrait / millimeters with a Helvetica 12pt font.

## Raw-engine surface

Because the engine is inlined, its lower-level API is exported alongside the
component layer for callers that need it: the constructors `New` / `NewCustom`
with `Init` and `Size`, image placement via `ImageOptions`, file
attachments via `Attachment`, PDF/A output intents via `OutputIntent`, page
boxes via `PageBox` / `SetPageBox`, and standalone helpers `ComparePDFs` (test
diffing), `TtfParse` / `UTF8CutFont` (font tooling), `Tickmarks` (axis labels),
and the package-level `SetDefaultCompression`. These mirror the upstream fpdf
API; reach for them only when a typed component does not cover what you need.

## Coordinate system and units

The engine puts the origin at the **top-left** and Y grows downward (the PDF
imaging model itself uses a bottom-left origin). All coordinates, widths and
heights are in the document `Unit`; **font sizes are always in points**
regardless of the document unit.

## Errors

The engine accumulates the first error internally and silently turns subsequent
calls into no-ops; you must check `Renderer.Error()` (or `Ok` / `Err`). Every
primitive in this package does that for you and returns it from `Render`, and
components honor `context` cancellation.

## Concurrency

A `Renderer` is stateful and **not safe for concurrent use**. Build each
document from a single goroutine.

---

## Limitations of the engine vs. the PDF specification

The engine is a pragmatic generator, not a full PDF implementation. It emits
**PDF 1.3** (bumped to **1.4** for alpha/blend modes, PNG alpha masks, ICC
output intents, or PDF/A-1; **1.5** for layers, 16-bit PNGs, or two-page
layouts; and **1.7** for PDF/A-2 and PDF/A-3). The following parts of the PDF
spec are unsupported or only partially supported. Where a primitive in this
package can't help, drop down to the raw `Renderer` or post-process the output
with a more complete library.

### Text and fonts

- **Standard ("core") fonts are cp1252 only.** Helvetica/Arial, Times, Courier,
  Symbol and ZapfDingbats use the Windows Western-Europe encoding. Characters
  outside cp1252 (most non-Latin scripts, many typographic symbols) require
  embedding a TrueType/UTF-8 font — from a file via `Renderer.AddUTF8Font`, or
  from memory via `Renderer.LoadUTF8FontBytes` / `LoadUTF8FontReader`, which
  also switch the translator so UTF-8 strings pass through unchanged.
- **No complex text shaping.** No ligatures, contextual forms, Indic
  reordering, mark positioning or kerning beyond raw font metrics. `RTL()`
  merely reverses direction; there is no Unicode bidi algorithm and no
  Arabic/Hebrew shaping. No vertical writing modes.
- **No hyphenation.** `MultiCell` wraps on spaces only; a single word wider than
  the box is broken crudely by character.
- **Limited font formats.** TrueType and Type1; non-UTF8 custom fonts
  (`AddFont`, `AddFontFromBytes`, `AddFontFromReader`) need pre-generated JSON
  metrics from upstream fpdf's `makefont` tool (not included here; standard
  core fonts are already embedded). No reliable OpenType-CFF (`.otf` with
  PostScript outlines), no variable fonts, no automatic system-font discovery.

### Color and graphics

- **Color spaces:** DeviceRGB and DeviceGray only, plus Separation **spot
  colors** (`AddSpotColor`). No ICC-based color, no CIE Lab, and **CMYK only via
  spot colors** — there is no direct DeviceCMYK fill/stroke.
- **Shadings/patterns:** only **axial (linear)** and **radial** gradients. No
  tiling patterns, no function-based, free-form/lattice (Gouraud) or Coons/
  tensor mesh shadings (PDF shading types 4–7).
- **Transparency:** constant alpha and blend modes via `SetAlpha`, and an image
  soft mask, but no general soft masks, transparency groups, or
  isolated/knockout groups.

### Images

- **JPEG, PNG and GIF only** (PNG alpha supported via soft mask). No TIFF, BMP,
  WebP, JPEG 2000, or inline images. CMYK JPEG support is limited.

### Interactivity and structure

- **No interactive form fields (AcroForm).** No text fields, checkboxes, radio
  buttons, choice lists or push buttons. (Link annotations, file-attachment
  annotations, document-level JavaScript and a basic outline/bookmark tree are
  available.)
- **Annotations are limited** to links and file attachments — no highlight,
  text/sticky-note, stamp, ink, redaction or widget annotations.
- **No Tagged PDF / accessibility (PDF/UA).** No structure tree, logical reading
  order, alt text, or `/Tagged` marking, so output is not accessible.
- **No full PDF/A or PDF/X conformance.** `AddOutputIntent` supplies an ICC
  output intent, `XMPMetadata` builds XMP with the PDF/A identification, and
  attachments can be PDF/A-3 associated files — the building blocks — but
  nothing enforces or validates archival/print conformance, and font embedding
  and color still have to be made conformant by hand.
- **Optional content (layers)** is supported only as simple show/hide groups,
  not nested membership dictionaries or complex configurations.

### Security

- **Encryption is 40-bit RC4 only** via `SetProtection` — the legacy
  standard security handler, revision 2 (`/V 1 /R 2`). **No 128-bit RC4, no
  AES-128 or AES-256**, so protection is weak by modern standards. It also
  cannot exempt individual streams (no PDF 1.5 crypt filters), which is why
  combining it with XMP metadata is an error.

### Other

- **No SVG file import.** The upstream `SVGBasicWrite` / `SVGBasicDraw`
  helpers were dropped when the engine was inlined; there is no SVG *markup*
  parser. SVG element trees built with the go-mx [`svg`](../svg) package can
  be drawn with the [`SVG` component](#svg-rendering) (best effort).
- **No page transitions, multimedia, 3D, embedded-file UI, or digital
  signatures.**

## Divergences from the legacy engine

The inlined engine deliberately behaves better than upstream
`codeberg.org/go-pdf/fpdf` v0.12.0 (and the legacy
[`go-mx-fpdf`](https://github.com/ungerik/go-mx-fpdf) module wrapping it) in a
few places. These are the known intentional parity exceptions:

- **Non-BMP text is correct.** `utf8toutf16` emits proper surrogate pairs, so
  emoji and other characters above U+FFFF work in metadata, bookmarks and
  UTF-8 text; the legacy engine emitted garbage bytes for them.
- **Fonts whose OS/2 fsType forbids embedding are rejected** with an error
  (embedding them would violate the font license); the legacy engine printed
  a warning to stdout and embedded them anyway.
- **Malformed TrueType font bytes produce an error**; the legacy engine
  panics.
- **Output is deterministic.** Spot colors, page boxes, equal-width images
  and alias replacement are emitted in a fixed order; the legacy engine's
  order for these is random per process.
- **`ImageReader` / `ImageBytes` components are re-renderable** — the same
  component can be rendered any number of times, into any number of
  renderers (`ImageReader` buffers its source on first render); the legacy
  engine consumes a single reader.
- **Every string of a protected document decrypts.** Each string and stream
  is encrypted with a new RC4 keystream from its object key, as ISO 32000
  requires; the legacy engine continued one keystream across an object, so
  every string after the first of an object decrypted to garbage.
- **Output intents are escaped.** The subtype is written as an escaped PDF
  name and the `OutputConditionIdentifier` and `Info` strings as escaped (and,
  in a protected document, encrypted) literal strings; the legacy engine wrote
  all three verbatim.
