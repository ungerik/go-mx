# Changelog

All notable changes to this project are documented in this file. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

Versions use the Go module scheme, `vMAJOR.MINOR.PATCH`, and a release tags
every module of the repo in lockstep: the root module as `vX.Y.Z` and each
submodule with its path as prefix (`mcp/vX.Y.Z`, `openui/vX.Y.Z`).

This file starts with v0.1.0, the first release; the changes made before it
are in the commit history. go-mx is at v0, so the API may still change between
minor versions.

## [Unreleased]

## [v0.4.0] - 2026-12-27

### Added

- **`openui` module: user interfaces written by a language model.** The nested
  module `unger.software/go-mx/openui` renders
  [OpenUI Lang](https://www.openui.com) answers with `shadcn` components while
  they stream over `mx.SSEResponse`. Display only so far (forms, actions and
  live data are planned in [`openui/PLAN.md`](openui/PLAN.md)). Install with
  `go get unger.software/go-mx unger.software/go-mx/openui`, guide the model
  with `Library.SystemPrompt` and stream with `Stream.SendSSE`
  (`Library.Render` renders a stored answer), or run
  `go run ./openui/cmd/example-openui` from a checkout.
  - **Display library:** `openui.Display` provides layout, text, cards,
    callouts, tags, responsive tables and charts.
  - **Own components:** `openui.Define` and `openui.DefineData` turn Go structs
    into typed components, deriving their schemas and prompt signatures.
  - **Mistakes of the model:** a failing component is dropped while the rest
    renders; `Stream.Problems` and `FormatProblems` report mistakes for the
    model, and unexpected component errors go to `mx.ReportError`.
  - **Limits and safety:** text is escaped, program and frame sizes are
    bounded, queries never run and no display component takes a URL.
  - **Production builds:** Tailwind CSS v4 needs a second `@source` line for
    this module next to `shadcn` (see [`openui/README.md`](openui/README.md)).

- `shadcn.ChartOptions.RadialMax` sets the value that fills a whole ring of a
  radial chart, such as 100 for percentages. Leaving it 0 (or below the largest
  value) still uses the largest value.

## [v0.3.1] - 2026-12-27

### Added

- shadcn `Chart` shows a gap for a missing value, written as `math.NaN()` in
  `ChartSeries.Values`, in every chart kind. The category stays on the axis,
  the styled tooltip shows "–" and the data table for screen readers an empty
  cell. A NaN failed the render before; infinities still do.

### Fixed

- Line and area charts with no categories no longer emit an empty or invalid
  SVG path.

## [v0.3.0] - 2026-12-21

### Added

- `html.ScriptJSOnce` emits a shared script once at the end of the document
  body and keeps standalone fragments self-contained. The shadcn menu and hover
  components use it for their shared handlers.

- shadcn menus support keyboard activation, buffered typeahead, submenu
  hover, touch context menus and opt-in `MenuLocalState` for checked items.
  ToggleGroup supports roving focus. Use `TabsManualActivation` on TabsList
  to activate a focused tab with Enter or Space.
- NavigationMenu supports keyboard entry and sibling switching. Dialog,
  AlertDialog, Sheet and Drawer link static titles and descriptions.

### Fixed

- Combobox hides its backing select again after a pick even when the browser
  skips the blur event after validation.
- Tooltip and HoverCard handle pointer travel and replaced content.
- Two-thumb Slider forwards form attributes to both inputs and restores the
  range fill on reset.

## [v0.2.1] - 2026-12-21

### Changed

- **`internal/shadcntheme/theme.css` now matches upstream's `vega` / `neutral`
  theme** (`shadcn-ui/ui` at `b37b8de`):
  - **Radius scale**: switched `@theme inline` from the old `new-york-v4`
    pixel-offset scale (`- 4px` / `- 2px` / `+ 4px`) to upstream's
    multiplicative scale (`* 0.6` through `* 2.6`) and added `--radius-2xl`,
    `--radius-3xl`, and `--radius-4xl` so `vega` classes such as `rounded-2xl`
    (toasts) and `rounded-4xl` (badges) scale with `--radius`.
  - **Chart palette**: updated `--chart-1`–`--chart-5` in `:root` and `.dark`
    to upstream `neutral`'s five-step greyscale palette (`oklch(0.87 0 0)` down
    to `oklch(0.269 0 0)`).
  - Downstream apps that copied `internal/shadcntheme/theme.css` should update
    their theme file (see
    [the upgrade guide](docs/shadcn/how-to.md#upgrade-a-downstream-app-from-new-york-v4-to-vega)).

## [v0.2.0] - 2026-12-21

### Added

- **New upstream `vega` / Base UI parts and variants in `shadcn`**:
  - Structural & floating parts: `AlertAction`, `BadgeGhost`/`BadgeLink`,
    `AvatarBadge`/`AvatarGroup`/`AvatarGroupCount`,
    `PopoverHeader`/`PopoverTitle`/`PopoverDescription`,
    `ProgressTrack`/`ProgressIndicator`/`ProgressLabel`/`ProgressValue`,
    `SidebarRail`/`SidebarInput`/`SidebarGroupAction`/`SidebarMenuAction`/`SidebarMenuSkeleton`,
    and declarative Base UI `Toast` components (`ToastViewport`, `Toast`,
    `ToastContent`, `ToastIcon` + `ToastKind`, `ToastTitle`,
    `ToastDescription`, `ToastAction`, `ToastClose`).
  - Typed `mx.Attrib` option helpers (zero breaking signature changes):
    `AvatarSize` (`AvatarSizeSM`/`AvatarSizeLG`), `CardSize` (`CardSizeSM`),
    `SwitchSize` (`SwitchSizeSM`), `TabsOrientation` (`TabsVertical`),
    `TabsListVariant` (`TabsListLine`), `ToggleGroupOrientation`
    (`ToggleGroupVertical`), and `ToggleGroupSpacing(n)`.
- **`shadcn` architecture explanation and `vega` guides**: added
  `docs/shadcn/explanation.md` explaining the Base UI + `vega` reconstruction
  and native HTML/CSS primitive choices, and updated `docs/shadcn/how-to.md`,
  `docs/shadcn/tutorial.md`, and `shadcn/README.md` with recipes for the new
  parts and typed option helpers.

### Changed

- **`shadcn` components now follow upstream's `vega` style** (reconstructed
  from `shadcn-ui/ui`'s `bases/base/ui` + `style-vega.css` at `b37b8de`),
  retiring the frozen `new-york-v4` pin so older and newer components share
  one consistent look and one living upstream. No existing Go API or behavior
  broke, but the updated utility classes are a visible change for downstream
  apps:
  - **Buttons & Badges**: `ButtonDestructive` and `BadgeDestructive` switch
    from solid red (`bg-destructive text-white`) to tinted destructive
    (`bg-destructive/10 text-destructive`); `Badge` is now pill-shaped
    (`rounded-4xl`); buttons have tighter horizontal padding (`px-2.5`),
    `hover:bg-muted` on outline/ghost, and subtle press feedback.
  - **Cards, Dialogs, Popovers & Menus**: surfaces switch from `border` to
    `ring-1 ring-foreground/10` (`bg-popover` on dialogs, sheets, drawers,
    and toasts); modal overlays (`AlertDialog`, `Dialog`, `Sheet`, `Drawer`)
    use a lighter frosted backdrop (`bg-black/10` with `backdrop-blur-xs`)
    and ghost `icon-sm` corner close buttons; `Toaster` toasts use
    `rounded-2xl`.
  - **Form Controls & Indicators**: checked `RadioGroupItem` fills with
    `bg-primary` and a `primary-foreground` dot; `Progress` uses a thinner
    muted track (`bg-muted h-1.5`); `Toggle`, `Calendar` (today, range
    middle, ghost nav buttons), `Command` selection, `Menubar`, and
    `NavigationMenu` shift hover/active highlights from `accent` to `muted`;
    `DropdownMenu` and `ContextMenu` move checkbox/radio indicators to the
    right; `Tooltip` uses `bg-foreground text-background`.

### Fixed

- **`shadcn.Tabs` keyboard navigation**: added WAI-ARIA APG keyboard navigation
  (`tabsSelect.key` in the shared `tabsSelect` script, wired via a guarded,
  overridable `onkeydown` on `TabsList`) so keyboard-only users can move
  between tabs instead of being trapped by roving `tabindex="-1"`. Supports
  `ArrowRight`/`ArrowLeft` (reversed in RTL, and `ArrowDown`/`ArrowUp` when
  `TabsList` has `aria-orientation="vertical"` or `TabsList`/`Tabs` has
  `data-orientation="vertical"`) with wrapping, `Home`/`End`, skipping
  `disabled` (including `<fieldset disabled>`), `aria-disabled="true"`,
  `hidden`, and `inert` triggers, ignoring `Ctrl`/`Alt`/`Meta` and IME
  composition, keeping roving `tabindex` in sync, and automatically activating
  the focused tab via `.click()` so default, custom `onclick`, and `hx-*`
  triggers all work.
- **Closed `Popover` and `Tooltip` visibility under Tailwind v4**: gated flex
  display utilities on `[&:popover-open]` so closed `[popover]` panels stay
  hidden instead of overriding the browser's `display: none` user-agent rule.
- **Multi-provider `Sidebar` toggling and persistence**: `SidebarRail` and
  `SidebarTrigger` now toggle their enclosing `SidebarProvider` and persist
  collapsed state in per-provider cookies restored automatically for every
  provider on load (including HTMX-swapped providers).
- **`ToggleGroup`, `Progress`, `Tabs`, and `Toast` edge cases**: fixed
  `ToggleGroup` single-mode clicks clearing nested groups, clamped `NaN` in
  `Progress` and wrapped conditional bare `ProgressIndicator` children in a
  `ProgressTrack` at render time, preserved explicit horizontal `TabsList`
  layout/keyboard navigation and render-time context attributes across `Tabs`,
  `ToggleGroup`, and `Popover`, allowed long unbroken `Toast` text to wrap so
  dismiss buttons stay reachable, and clipped variadic slices so default
  attributes never overwrite caller-owned arrays.

## [v0.1.1] - 2026-12-11

### Changed

- **Improved readability across all repository documentation**: added
  subsections to the reflected-forms guide in `README.md`, promoted long
  component sections (`Command`, `Combobox`, `Calendar`) in `shadcn/README.md`,
  split `svg/README.md` into dedicated attribute and enum sections, and
  tightened dense paragraphs and tables across `docs/` and package READMEs.
- **Historical status note on `shadcn/RESEARCH.md`**: marked the pre-port
  research document as historical so readers refer to `shadcn/README.md` for
  the implemented 65-component package.

### Fixed

- **Corrected documentation errors and non-compiling snippets across all
  packages**:
  - **`hx` and `logview`**: removed incorrect guidance (in `hx/README.md` and
    `hx/events.go`) that passed `hx.Event*` constants to `hx.OnHTMX` (doubling
    the `htmx:` prefix), fixed the `hx.SetReswap` signature, clamped
    `Last-Event-ID` against overflow and server restarts in the SSE tutorial,
    guarded the tutorial form reset on `event.detail.successful`, added
    `Vary: HX-Request` and `Content-Type: text/html` to the htmx fragment
    recipes, and fixed `logview`'s server-side search wiring, scroll-pause
    threshold explanation, and `Theme.Levels` cloning.
  - **`shadcn`, `shadcn/cva`, `shadcn/magicui`, and `cmd/shadcn-gallery`**:
    fixed the production Tailwind v4 setup to install `tailwindcss@4` and scan
    the Go module cache via `@source`, pinned `@tailwindcss/browser` with SRI
    in tutorials, documented all 52 `shadcn.Labels` fields, fixed
    `DialogContent` close-button, `CalendarRange`, `NavigationMenu`,
    `ButtonGroupSeparator`, `Questionnaire`, `cva` resolution-order, and
    `HeroVideoDialog` CSP details, and documented `-addr` in
    `cmd/shadcn-gallery/README.md`.
  - **`html`, `svg`, and `xml`**: removed an unused import in
    `docs/html/how-to.md`, added an unescaped `text/template` warning for
    `html.Template`, replaced `html.BoolAttrib("hx-boost")` with a valid custom
    boolean example, fixed `html.Width`/`Height`, collision-table entries,
    `svg.AttribValue`/`ViewBox`, and `xml.Doctype`/`xml.String` details.
  - **`pdf`, `pdf/pdftable`, `highlight`, `mcp`, `web`, and root `mx`**: added
    CSRF and open-redirect guidance for `mx.ReflectFormHandler`, fixed
    `gomponents`'s repository URL and v0 status in `docs/why-go-mx.md`, fixed
    `pdf.TextColor`/`pdf.New`/PDF 1.7/font-metrics details, `pdftable` error
    and split-row behavior, `highlight` tutorial/design claims, `mcp` error
    string and sitemap vs. Markdown filtering, and `web` `IsPublished` routing.

## [v0.1.0] - 2026-12-04

### Added

- **Class shortcuts like `DivClass` for the elements that nearly always carry
  a class**: the layout elements (`html.MainClass`, `HeaderClass`,
  `FooterClass`, `NavClass`, `SectionClass`, `ArticleClass`, `AsideClass`),
  lists (`ULClass`, `OLClass`, `LIClass`), code (`PreClass`, `CodeClass`),
  form parts (`FormClass`, `ButtonClass`, `LabelClass`) and tables
  (`TableClass`, `TRClass`, `THClass`, `TDClass`), so `MainClass("mx-auto", …)`
  replaces `Main(Class("mx-auto"), …)`.
- **ID shortcuts like `DivID` for the elements other markup or code finds by
  id**: `html.SpanID`, `SectionID`, `ArticleID` (swap targets and fragment
  anchors), `FormID` (for the `form` attribute of controls outside it),
  `DialogID` (opened by `commandfor`), `TBodyID` (rows
  appended by htmx) and `SelectID`, `TextAreaID` (named by `LabelFor`), so
  `FormID("login", …)` replaces `Form(ID("login"), …)`. An empty id or one
  holding ASCII whitespace, which the spec forbids, makes `Render` return an
  error, `DivID` included.
- **`highlight.OneMonokaiTheme`**, a dark theme with the colors of the One
  Monokai editor theme, next to the GitHub-like `LightTheme` and `DarkTheme`.
  The documentation site colors its code blocks with `LightTheme` in light
  mode and `OneMonokaiTheme` in dark mode.
- **`highlight.ParseVSCodeTheme` and `LoadVSCodeTheme`** turn a VS Code color
  theme file (as VS Code and Cursor theme extensions ship it, JSON with
  comments) into a `highlight.Theme`. `LoadVSCodeTheme` reads the file from
  an `fs.FS` and follows its `include` chain; `ParseVSCodeTheme` takes the
  bytes of a theme without one and rejects a file that has one. Each token
  class takes the color the theme gives the matching scope of VS Code's Go
  grammar; colors must be hex values, so a theme file cannot inject CSS.
- **The documentation site is rendered by go-mx and deployed from CI.**
  `tools/gen-docs-site` (in the `tools` module, so goldmark stays out of the
  library's `go.mod`) renders every Markdown file of the repository — the
  `docs/` guides at their existing URLs, every package README, the design
  notes and this changelog below `/repo/` — with goldmark and the GitHub
  Flavored Markdown extensions into pages built from `html` and `shadcn` in
  the component gallery's theme, Go code highlighted server-side by
  `highlight`. Links between Markdown files become relative links between the
  pages, links to other files go to GitHub, and a link that resolves to
  nothing fails the build, as does any broken internal link or fragment of the
  written site. Next to the pages it writes the gallery, static snapshots of
  the example servers, the reference PDFs of the `pdf` golden tests, and
  through `web` a `sitemap.xml`, an `llms.txt` and a Markdown alternate of
  every page. The new `Pages` workflow builds it on every pull request and
  deploys it to <https://ungerik.github.io/go-mx/> on every push to `main`.
- **Example servers write static snapshots.** `cmd/example-form`,
  `cmd/example-sse`, `cmd/example-logstream` and `cmd/highlight-demo` take
  `-snapshot DIR`: they fetch their own pages from their handler and write
  them as static files for the documentation site, each with a note that it is
  a snapshot and the `go run` command of the live version; `-snapshot-index`
  links that note to the page listing all examples. The streaming
  examples show the state their stream ends in, which is the finished
  transcript for the chat and a fixed batch of log lines generated from the
  seed for the log view.
- **`cmd/shadcn-gallery -home`** links the gallery's sidebar back to the home
  page of the site it is published in.
- **More closed sets are go-enum types**: `mx.FieldKind`,
  `mx.DateTimeProblem`, `mx.OptionPreface`, `mx.TextProblem`,
  `highlight.TokenClass` and `doc.Strike` get the generated `Valid`,
  `Validate`, `ValidOr`, `Enums` and `EnumStrings` methods (`TokenClass` also
  `String`), like the other enum types of go-mx.

- **`shadcn/magicui`, a port of Magic UI.** 41 components of
  [Magic UI](https://magicui.design) (the animated effects built on
  shadcn/ui's tokens), transcribed from `magicuidesign/magicui` at
  `magicui.UpstreamCommit`: the ones that are markup and CSS upstream (Marquee,
  ShimmerButton, OrbitingCircles, the SVG patterns, the device mockups, …) and
  the motion-library ones whose animation CSS can re-express (BorderBeam,
  BlurFade, TextAnimate, WordRotate, ScrollProgress, TextReveal,
  HeroVideoDialog on `shadcn.Dialog`, …). Every animation is Tailwind v4 CSS in
  `magicui.CSS`, which an app adds to its Tailwind input; under
  `prefers-reduced-motion: reduce` all of them stop and each component shows
  its final state. Positions upstream draws with `Math.random` come from a
  `Seed` option, and caller CSS values are validated so they cannot inject
  declarations. The gallery lists the components in a new Magic UI section,
  and `shadcn/TODOS.md` lists the scripted and library-based components still
  to port. See `shadcn/magicui/README.md`, and on the docs site
  `docs/shadcn/magicui/`: a tutorial (an animated landing hero), how-to guides
  (among them the production Tailwind build, whose `@source` line makes
  Tailwind scan the go-mx source in the Go module cache) and an explanation of
  why the port animates with CSS alone.
- **`shadcn.Combobox` is a form field.** `Combobox(ComboboxOptions{Name,
  Options, Selected, Placeholder, SearchPlaceholder, Empty, Required,
  Disabled, ID})` renders upstream's Combobox (a trigger button opening a
  searchable `Command` in a `Popover`) over `mx.NamedOption`s and submits
  the picked value under `Name`. After a click or Enter the trigger shows
  the label, the check mark moves, the popover closes and the focus returns
  to the trigger; ArrowDown, ArrowUp or a typed character open the list from
  the trigger, the character starting the search. The value lives in a
  transparent single-option `<select>` over the trigger, so `Required`
  blocks the submit with the browser's own message, which a hidden input
  cannot do. Several comboboxes on one page get distinct ids from their
  names. `form:"widget=combobox"` renders an option field as one in
  `shadcn.FieldDecider` (a select to the other renderers), parsed as the
  select is, and shows a stored value the list does not offer as the select
  does: never echoed nor submitted again. The search box's own `input` and
  `change` events stay inside the combobox, so an `hx-trigger="change"` on
  an enclosing element only sees picks. The trigger always shows what the
  form submits: after a form reset, after markup an htmx history restore
  puts back, and after a key the browser handles on the focused select. A
  field whose Go name is not a valid HTML id (non-ASCII letters) gets an id
  keyed from its path for the trigger and popover, which its label points
  at. A `disabled`, `required` or `form` attribute passed to `Combobox`
  applies to the select that submits the value; an `id` attribute is an
  error, as the id is `ID`. New labels `Labels.ComboboxSearch`
  and `ComboboxEmpty`; the gallery's Combobox page shows the component and
  a booking form.
  `window.commandFilter.select(item)` selects a `Command` item from script.
- **`shadcn` modal overlays animate open and closed.** `AlertDialog`,
  `Dialog`, `Sheet` and `Drawer` fade, zoom or slide like upstream's, and
  their backdrop fades, through CSS transitions between the `<dialog>`'s
  closed and `[open]` styles (`starting:` for `@starting-style`), with no
  script. Closing animates where the browser has the CSS `overlay` property
  (Chromium) and is instant elsewhere; `prefers-reduced-motion` turns the
  transitions off. The backdrop keeps `backdrop:bg-black/50` and fades
  through its opacity, so a caller's `backdrop:bg-*` class still sets the
  open overlay's color, and a caller's `transition-none` turns the
  transitions off in every browser. A dragged `Drawer` hands back to them as
  soon as the pointer is released.
- **`shadcn.Command` is keyboard-driven like cmdk.** The first match is
  selected (`data-selected="true"`), ArrowDown/ArrowUp/Home/End and the
  pointer move the selection, Enter clicks the selected item or the link or
  button inside it, and `data-disabled="true"` items are skipped. The input
  is a `combobox` pointing at the selected `option` of a `listbox` with
  `aria-activedescendant`, groups are named by their heading, and
  `CommandEmpty` and `CommandSeparator` get cmdk's `presentation` and
  `separator` roles. Keys are ignored during IME composition and when they
  come from a link or button focused inside an item, which keeps its own
  activation; an item an htmx swap puts into the list, or one that gets
  `data-disabled="true"` after loading, moves the selection as cmdk's does,
  and Enter never activates a disabled item. The Combobox recipe gets the
  same keyboard support.
- **`shadcn/README.md` lists what is not ported from upstream, and why**:
  React-only API, behavior left out, what depends on the browser, styles and
  tooling.

- **`mx.AsAttribsOrComponent(arg)`** sorts one argument of an
  `attribsChildren ...any` constructor into attributes (what `mx.AsAttribs`
  accepts) or a child (`mx.AsComponent`), returning neither for nil. It is
  the sorting `mx.NewElement` and `html.NewDocument` share, so a custom
  constructor sorts its arguments alike and follows a reassigned
  `AsAttribs` or `AsComponent`.
- **`mx.IsNilAttrib(a)`** reports whether an attribute is nil or a typed
  nil (a nil pointer or func in a non-nil `Attrib` interface), which
  `a == nil` misses and whose methods usually panic. `Element.Render`
  refuses a typed nil with its "nil Attrib" error instead of panicking,
  `Element.AttribIndex`, `html.NewDocument` and attributes passed as a child
  leave it out, and `html.Document.Render` refuses one in `BodyAttribs` or
  `HTMLAttribs` as it refuses a nil entry. A nil attribute func
  (`func() Attrib`, `func() Attribute`, `func() []Attrib`,
  `func() []Attribute`) or iterator (`iter.Seq[Attrib]`,
  `iter.Seq[Attribute]`), and a typed-nil `AttribProvider`, likewise yields
  no attributes in `mx.AsAttribs` instead of being called and panicking.
- **`mx.AttribStringContext(ctx, a)`** formats an attribute as
  `name='value'` like `mx.AttribString`, but values it with the given
  context and returns a failing value's error instead of formatting it into
  the text. Both escape the name as well as the value.
- **`html.Document` puts attributes on `<html>` and `<body>`.** The new
  `HTMLAttribs` render after `lang` on the root (a `class="no-js"`, a data-
  attribute), the new `BodyAttribs` on `<body>` (the classes a vendored theme
  stylesheet selects on, an id). `BodyAttribs` are written by the page's
  writer and `HTMLAttribs` by a copy of it (a default `CheckedWriter` when
  the page renders to another writer), so names are checked and values
  escaped and quoted as on any element; an
  attribute named `lang` in `HTMLAttribs` is refused, since `Lang` sets it,
  and so is a name repeated in another letter case. A Document without the
  new fields renders byte-for-byte as before; every field is now documented.
- **A reflected form's own captions follow the request's language.** The
  texts `mx.ReflectFormHandler` renders around the fields — the submit caption, the
  generic form error, the retype notice after a row command, a repeatable
  field's "Add row" and "Remove" buttons and its readonly "None" — are the
  new `mx.FormTexts`, read from the request's context
  (`mx.ContextWithFormTexts`, `mx.FormTextsFromContext`) and defaulting to
  `mx.DefaultFormTexts`, as `shadcn.Labels` does for the components. A field
  left empty falls back to the default and then to the built-in English.
  They replace the package variables `mx.FormSubmitLabel`,
  `mx.FormErrorMessage`, `mx.FormRetypeSensitiveMessage` and
  `mx.RepeatableNoRowsText`; `ReflectFormConfig.SubmitLabel` still
  overrides the caption of one handler. The core validation messages of a
  field ("required", "not a valid value", the length limits) stay English.
- **A public knowledge layer for crawlers and AI agents.** A site publishes the
  same pages as HTML, Markdown, an llms.txt index, schema.org JSON-LD and MCP
  tools, and every one of those surfaces lists exactly the pages
  `web.Page.Indexable` lets a search engine see — one predicate for "public",
  so a draft cannot leak through a surface that forgot to check. Only the parts
  that need no knowledge of what a site sells live here; prices, offerings and
  revision policy stay with the site.
- **`web.Alternate` and `web.Page.Alternates`: translations and other formats
  of a page, from one list.** `Site.AddPageMetadata` renders them as `<link>`
  elements after the canonical link and `Site.PageHeaders` returns the same
  links as `Link` headers, so the HTML head and the response headers cannot
  drift apart.
  - A page with translations also names itself, from the new `Page.Lang`
    (falling back to `Site.Lang`): search engines ignore an hreflang set whose
    pages do not each list themselves. A translated page without any language
    is an error, not a set crawlers will discard.
  - `Site.DefaultLang` adds the `hreflang="x-default"` link, pointing at the
    version in that language, and only when that version exists. An explicit
    `x-default` alternate (a language chooser) takes precedence.
  - What would give crawlers two answers to one question is an error:
    `Page.Validate` rejects a repeated rel, type and hreflang, a translation
    pointing back at the page itself and a `text/markdown` alternate anywhere
    but at the page's `MarkdownPath` (or its own URL, for content
    negotiation), which llms.txt and the MCP tools link; building the links
    rejects a translation in the page's own language.
- **Markdown alternates of pages.** A page with Markdown content gets a
  Markdown version for readers that have no use for layout and scripts.
  `Site.MarkdownAlternate` puts a header in front of the page's own source —
  title, description, canonical URL, language, last update and translations —
  so the document makes sense without the HTML page around it, and leaves room
  for `MarkdownDocument.Sections` a site adds itself. The last update is the
  new `Page.LastModified` (`LastUpdated`, else `Published`), the date the
  sitemap uses too. `MarkdownPath` maps `/en/faq` to `/en/faq.md`, and
  `Site.MarkdownAlternateURL` returns the absolute URL of a page's alternate,
  failing for a page whose alternate could not be built, so llms.txt and the
  MCP tools never list one that is not there. `Site.ServeMarkdown` serves it
  with a canonical `Link` header pointing at the HTML page, `Vary: Accept`, and
  conditional requests answered by `http.ServeContent` — under a tag of the
  caller's revision marked `-md`, which never equals the HTML page's under
  content negotiation — and a 404 for a page without a Markdown source.
  `AcceptsMarkdown` decides from the `Accept` header whether a client asked
  for Markdown over HTML — a browser's `*/*` never counts as asking, while an
  agent's `text/markdown, text/html, */*` does, because at equal quality the
  client's order decides.
- **`web.Site.ServeMarkdownDocument`** serves a `MarkdownDocument` the caller
  built with `Site.MarkdownAlternate` and then extended, typically with
  `Sections` of facts only the site knows. Without it a site adding sections
  could not use `ServeMarkdown` and had to copy its response headers, a copy
  that drifts: a second `Vary: Accept` after a content-negotiating handler set
  one, or a `-md` tag that mishandles weak entity tags. `ServeMarkdown` now
  builds the document and calls it, so both write the same headers. A nil
  document is a caller bug and gets a 500.
- **`web.LLMsTxt`** renders an [llms.txt](https://llmstxt.org) index and, like
  `web.Robots`, validates first: a line break in any field, a bracket,
  backtick, `<` or trailing backslash in a link title, a parenthesis or
  backslash in a URL or a context opening a heading, quote, code or HTML block
  would add a heading, a link or a summary nobody wrote, or swallow the
  sections after it, so each is an error instead of a file. `ServeHTTP` serves it with an ETag
  derived from the content. `Site.LLMsTxt` builds one from the public pages
  with a Markdown alternate, grouped by `Page.Type`.
- **`html.JSONLD`** embeds structured data as a
  `<script type="application/ld+json">`. Unlike `html.ScriptJS` it is safe for
  untrusted values: `encoding/json` escapes `<`, `>` and `&` inside strings, so
  no `</script` can end the element early. A value that fails to marshal, or
  marshals to `null`, is a deferred render error.
- **`html.ValidLangTag`** exposes the BCP 47 charset check `Document.Lang` is
  rendered with, which `web` now validates `Page.Lang`, `Site.Lang` and
  hreflang values with instead of a copy of it.
- **`web/schemaorg`: a typed subset of schema.org** — `Person`,
  `Organization`, `WebSite`, `WebPage` and its `AboutPage`/`ContactPage`/
  `CollectionPage`/`FAQPage` subtypes, `ItemList`, `Service`, `Offer`,
  `Event`, `Place`, `VirtualLocation`, `PostalAddress`, `Question`/`Answer` —
  as plain structs that marshal to JSON-LD. `Price` formats integer cents as a
  decimal string and there is no `float64` in the package, so a price is never
  whatever its nearest float rounds back to. `EventStatus`,
  `EventAttendanceMode` and `Availability` are typed enums carrying the
  schema.org URLs.
- **`mcp` module: a site's public pages as MCP tools.** `AddPageTools` adds
  `search_pages`, `list_pages` and `get_page` — read-only, returning Markdown
  alternates of public pages only — to a Model Context Protocol server of the
  official Go SDK that the caller owns, next to the caller's own tools.
  Nothing is exposed without the caller passing a source, `get_page` answers a
  missing page and a non-public one alike, and server-side failures reach the
  client only as "unavailable" — a panic on the page path included, which the
  SDK would otherwise let crash the whole process. A `search_pages` query is
  limited to `MaxQueryBytes` and `MaxQueryWords`, because one call costs its
  words times the text of every page, a `language` filter has to be a
  language tag, and a cancelled call stops reading the source.
  `GuardHandler` adds what a public endpoint needs: an `Origin` allowlist, an
  optional `Host` allowlist against DNS rebinding, a 413 for oversized bodies,
  a 400 for JSON-RPC batches (which would carry hundreds of tool calls past
  every per-call bound; `AllowBatches` opts back in), and
  `no-store, no-transform`, which replaces the `no-cache` the SDK sets on
  its own responses. It is a nested module, so the SDK stays out of the core
  module.
- **`mx.SSEResponse`: components streamed to a client as Server-Sent Events.**
  go-mx buffers whole responses on purpose, so that a deferred computation
  failing mid-render becomes a clean 500 instead of a truncated page.
  `SSEResponse` keeps that guarantee at *event* granularity: `Send` renders into
  a buffer and reports a render error — or a panic — before a byte of the frame
  is written. Only the response-level contract changes, and it changes in one
  documented place: after the first flush the 200 is committed, so
  `SendError` carries a later failure in band as the `mx.SSEEventError` event.
  - Rendered markup is re-split into one `data:` line per line of output, on all
    three SSE line terminators, because a client stops a `data:` field at the
    first newline and `Writer.Newline` puts newlines in ordinary markup.
  - `NewSSEResponse` fails at handler entry if the writer cannot flush, while a
    500 is still available to send, and sets `X-Accel-Buffering: no` so a reverse
    proxy the caller does not control cannot buffer the stream into uselessness.
  - `SendEvent` takes an `SSEEvent` with an `ID`, and `LastEventID` reads back
    what the client acknowledged. A browser silently reconnects to any stream
    that ends, so without these a dropped connection replays the whole stream or
    skips what it missed. `SetRetry` tunes the reconnect delay and
    `KeepaliveLoop` keeps an idle connection from being dropped at all.
  - `SetWriteTimeout` bounds a single frame. The response-wide
    `http.Server.WriteTimeout` has to be cleared for a stream that never ends,
    which would otherwise leave a write with no bound: a client that stops
    reading would pin the producer goroutine forever.
- **`mx.KeyedID` / `mx.KeyedIDValue`** derive an element id deterministically
  from key parts, so the id is the same in the initial render and in every later
  event — which `mx.UniqueID`'s process-lifetime counter cannot do, and which an
  out-of-band swap needs to find its own target. A sanitising join keeps the id
  readable (`_msg-<uuid>-3`); when a character has to be reduced away, a digest
  of the exact parts is appended, so keys that differ only in reduced characters
  stay distinct instead of colliding silently. Part boundaries are deliberately
  outside the digest — `KeyedIDValue("a-b")` and `KeyedIDValue("a", "b")` are
  still one id — because keeping a literal `-` readable is worth more than a
  case only a caller mixing both spellings for one entity can reach.
  `mx.ValidIDRune` is the shared definition of which characters an id may hold.
- **`hx.SSEConnect` / `hx.SSESwap` / `hx.SSEClose`** for the htmx SSE extension,
  with `hx.ScriptSSEFromCDN` to load it (htmx 2.0 moved SSE out of core) and
  `hx.EventSSEOpen` / `EventSSEClose` / `EventSSEBeforeMessage` /
  `EventSSEMessage` alongside the existing `EventSSEError`. Each attribute
  defers an error for an empty value, because the extension skips a falsy
  attribute and the result looks exactly like a server that never sends.
- **`shadcn.StickToBottom` / `StickToBottomThreshold`** make a `ScrollArea`
  follow content that grows after the page was delivered, and leave a user who
  has scrolled up where they are. Following survives layout-only growth (an
  image or webfont loading, a container resize, a class or style change), holds
  position when a scroll event has not been dispatched yet, takes a scroll
  event caused by layout alone (the page's stylesheet arriving) as a reason to
  re-pin rather than as the user scrolling away, and marks the element
  `data-stuck` so a "jump to latest" affordance is pure CSS.
- **`mx.ContentTypeEventStream`** for `text/event-stream`, the content type
  `SSEResponse` sends. It is the one `text/*` constant carrying no `charset`
  parameter: the SSE specification fixes the stream at UTF-8 and requires
  clients to ignore the parameter.
- **`cmd/example-sse`** streams a chat transcript against all of the above:
  `-drop` cuts the connection mid-reply so the browser reconnects and the
  handler resumes, and `-fail` reports an error in band.
- **`logview` package: streamed log lines rendered as a readable surface.**
  Logs are mostly structured JSON, and a raw JSON line is unreadable at stream
  speed. `logview.Line` parses one and renders its fields in source order: the
  timestamp and level promoted without labels, everything else as `key=value`
  with the value colored by its JSON type, nested objects in braces, arrays in
  brackets, and a multi-line string value in a `<pre>` so a stack trace keeps
  its indentation. Anything that is not one JSON object renders as plain text
  with its leading level word colored, so a mixed stream still reads as one log.
  - **A level value can never reach a class attribute.** A space would end the
    class token and let the rest name arbitrary CSS classes — `hidden` alone
    would make the line vanish. Only tokens the `Theme` defines are emitted, and
    every other value renders as `logview.LevelUndefined`; `Theme.Levels` keys
    are restricted to `mx.ValidIDRune` characters so a careless theme cannot
    open the hole either. The level text still shows the raw value, escaped.
  - **Lines render through their own non-indenting writer,** so the markup is
    the same whether the caller's writer indents or not and never ends in a
    newline — which would otherwise reach the client as an extra `data:` line
    and become a stray text node between every pair of log lines.
  - `MaxLineLen`, `MaxDepth` and `MaxLines` bound what a log with no upper bound
    can do: a runaway line, hostile JSON nesting (unbounded recursion there
    would overflow the goroutine stack, which no recover can catch), and the
    number of lines the browser keeps.
- **`logview.View`** is the surface those lines stream into: a filter over the
  lines already received, a pause toggle, `shadcn.ScrollArea` with
  `StickToBottom` following the stream, and an `mx.SSEEventError` sink. One
  inline script drives all of it through fixed `data-mx-log-*` attributes,
  independent of the class prefix.
  - **Pausing keeps arriving lines in the DOM** and marks them rather than
    detaching them, so order, out-of-band targeting and htmx's settle step keep
    working. Pause and filter get one attribute each, because resuming must not
    reveal a filtered-out line — which is also why the "12 new" badge counts
    only the held lines the filter shows. The held lines get a `MaxLines` cap of
    their own, so a view left paused under a firehose stays bounded, at up to
    twice `MaxLines`: what is already on screen is what the reader is reading,
    and is not trimmed under them.
  - **Scrolling up pauses as well, and scrolling back down resumes.** Scrolling
    back to read something and wanting the stream to hold still are one intent,
    not two. Which one paused is remembered, because it decides what resumes: a
    pause the scroll caused is undone by returning to the bottom, while one the
    button caused stays until the button — whose caption swaps to
    `Labels.Resume` while paused — takes it back. The threshold is at most
    `shadcn.StickToBottomDefaultThresholdPx` rather than a number of its own, so
    scrolling can only pause once the scroll area has already stopped following.
  - **The paused state is announced, not just shown.** A caption change on a
    button that does not have focus reaches no screen reader, and the scroll
    entry point never touches the button, so the state also goes into a
    `role="status"` region carrying `Labels.Paused`. The caption names the next
    action instead of carrying `aria-pressed`, which paused would announce
    "Resume, pressed" — the opposite of what it reads; a stylesheet keys off
    `data-mx-log-paused` on the root instead, and the button is sized by the
    caption it swaps to rather than by an em value measured in English.
  - **The filter highlights what it matched**, as a CSS custom highlight styled
    by the `::highlight()` rule `Theme.CSS` emits for `ClassMatch`. Ranges
    rather than wrapper elements, because a line is a tree of spans that htmx
    swapped in and two MutationObservers are watching — and because one range
    can span the several spans a field is split into, which `status=200` is.
  - **The level is a fixed column,** `min-width` in `ch` as wide as the longest
    level the theme defines, so severity can be scanned straight down the log.
    `LevelUndefined` is excluded, since an unknown level displays its raw value
    rather than that key; such a value runs past the column rather than being
    cut off.
  - **The line cap only trims while the view is at the bottom,** since trimming
    under a reader who has scrolled up drags the text they are reading upward.
    The position is read live at trim time rather than remembered from the last
    scroll event: hiding or revealing lines moves the bottom without dispatching
    one, so clearing a filter would otherwise leave the view trimming and
    stick-to-bottom pinning as if the reader were still following.
  - **The view is a flex column,** so `Config.Height` is what the scroll area
    prefers rather than a fixed size: a page that gives the view a height of its
    own has the area fill whatever the toolbar and error sink leave.
- **`logview.Theme`** gives every value type and every log level a foreground
  and background color, bold, italic, underline and strikethrough, plus an
  optional image rendered in place of a level's text, with the level value as
  its alt text. `DarkTheme` and `LightTheme` ship; `Theme.CSS(prefix)` is
  deterministic.
- **`cmd/example-logstream`** simulates a production log against all of the
  above: randomly composed lines covering every rendering path, streamed
  indefinitely at exponentially distributed intervals with bursts and quiet
  stretches, resumable from a bounded history, with `-rate` and `-fail`. Its
  Split control puts a second viewer beside the first, each with its own
  connection to the same stream, so that filtering or pausing one while the
  other keeps streaming shows what "independent subscriber" means.

- **`web` package: robots.txt, sitemaps and page metadata for a whole site.**
  A `Site` holds what all pages share — the `BaseURL` every absolute URL is
  built from, the title, the language — and turns its `PageSource`s into the
  files search engines expect:
  - `Site.Sitemap` builds a sitemap of the pages that are meant to be found
    (published, not scheduled, not marked `NoIndex`), sorted by URL so a
    regenerated sitemap only differs where the site did.
  - `Site.RobotsTxt` serves a robots.txt pointing at that sitemap, and
    `Site.RegisterRoutes` registers both on an `http.ServeMux` at the paths the
    robots.txt advertises.
  - `Site.AddPageMetadata` gives a rendered page its canonical link,
    description, author and Open Graph tags, and marks drafts, scheduled pages
    and `NoIndex` pages `noindex, nofollow` so they cannot reach a search index.
- **`web.Robots`** builds a robots.txt from rule groups and sitemap URLs, with
  `AllowAllRobots` and `DisallowAllRobots` for the two cases most sites need.
  It writes through `encoding.TextMarshaler`, `io.WriterTo` or an
  `http.HandlerFunc`, and validates first: a rule that would not mean what it
  says once written — a smuggled line break, a path that is not anchored, a `#`
  that truncates the rule at a comment — is an error instead of a file.
- **`web.Sitemap` and `web.SitemapIndex`** render the sitemaps.org 0.9 protocol
  through the `xml` package. Both are `mx.Component`s, so the same value can be
  written to a file for a statically generated site or served over HTTP, and
  both enforce the protocol's limits (50000 URLs, 50 MiB, 2048-byte `<loc>`,
  the `changefreq` keyword set, the priority range) rather than only documenting
  them.
- **`web.Page`** gains `Path` (the URL a canonical link and a sitemap entry are
  built from), `Description` (the meta description), and `IsPublished`/
  `Indexable`, which put the definition of "should search engines see this" in
  one place.
- **`web.GlobPageSource`** derives `Page.Path` from the file path, so a
  directory of markdown files produces a working sitemap without any extra
  wiring, and reads a `description` from the front matter. Files without front
  matter (HTML, plain text) are dated by their modification time so they can be
  indexable at all.
- **`shadcn.Calendar` can be picked from, which makes the DatePicker recipe work.** `CalendarOptions.Name` turns on select mode, react-day-picker's single mode re-expressed with one small shared script: a hidden input of that name carries the picked day as `2006-01-02`, a click or Enter picks a day and fires `input` and `change` there, the arrow keys and Home/End move the focus between enabled days with a single Tab stop, and a surrounding popover closes on the pick. The new `shadcn.CalendarText(name, …)` shows the picked day's `DayLabel`, as the trigger of a date picker does; the gallery's DatePicker uses it and starts empty with "Pick a date" like upstream. `CalendarOptions.WeekdayLabel` gives each weekday heading its full name as `aria-label` (English by default, but none when only `WeekdayName` localizes the headings), so a screen reader moving through the grid announces "Sunday" rather than "Su". `CalendarOptions.Today` marks today with the accent background and `aria-current="date"`, and `StartMonth`/`EndMonth` disable the month buttons at the limits; like `Disabled`, they only shape the grid, so a handler must check a submitted day itself. In select mode the calendar is a `role="grid"` table named by its month whose selected gridcell carries `aria-selected` (a button may not), and the month buttons are labelled from the new `Labels.CalendarPrevious`/`CalendarNext`. Month navigation is still a server round-trip; `shadcn/TODOS.md` lists what react-day-picker does beyond this.

- **Errors the user can fix are recognized by their method set, and the
  errors go-mx hides reach the application.**
  - `mx.UserMessageError` is any error with a `UserMessage() string` method.
    Wherever go-mx hides the text of other errors it shows the `UserMessage` of
    one found anywhere in the chain (as `errors.As` finds it, also through
    `errors.Join`), never the `Error()` text around it: the form-level message
    of a reflected form for an `onSubmit` error or an error no input shows, a
    `form:"sensitive"` field's validation and parse errors (also of a date or
    time field, which otherwise shows the format to enter), and a context
    option list that fails while a POST is read. A field of the `html` and
    `shadcn` deciders and a repeatable field's own box show an error's
    `UserMessage` too, and each message of a joined error, also a wrapped one,
    as an error of its own (a `form:"sensitive"` field shows the first). A
    parse error of `html.FieldDecider` longer than the new
    `mx.MaxFieldErrorLen` (512 bytes, reassignable, 0 for no bound) that
    carries no user message reads "the text is not a valid value" (a
    sensitive field's: "not a valid value"), so a forged value of any size
    reaches neither the page nor the hook whole through it. A
    domain package marks its user-fixable errors without importing go-mx;
    `mx.FormMessage` gains the method and works as before. An empty
    `UserMessage` counts as none. `mx.UserMessage(err)` is the test,
    `mx.FormErrorText(ctx, err)` the text a form shows for an error it cannot
    show at a field, and `mx.FieldErrorTexts(err)` the messages a field shows, for
    a decider of the application.
  - `mx.ReportError`, a `func(ctx context.Context, err error)` that is nil by
    default, gets every error go-mx answers with a generic text instead: the
    500s of `mx.RespondNonContextError` (so also the render errors of
    `mx.ComponentHTTPHandler`, `mx.ComponentFuncHandler`, the reflected forms
    and the `html`, `xml` and `web` handlers, and the panics the first two
    recover), a reflected
    form's load error, `SSEResponse.SendError`, an `onSubmit` error or an error
    no input shows that the form answers with `mx.FormTexts.Error`, a
    sensitive field's "not a valid value", a failing context option list of
    `html.FieldDecider`, and the 500 of `pdf.Document.ServeHTTP`. Each such
    error arrives once, also two that read alike and share one message above
    the form, whether or not `mx.RevealInternalServerErrors` is set, with the
    request's context stripped of its cancellation; a recovered panic carries
    its debug stack. An error the user sees is not reported, nor is a
    `context.Canceled` or `context.DeadlineExceeded`. A sensitive field's error
    may quote the value the form keeps off the page, so a hook that logs must
    keep it as secret as that value. `mx.ReportHiddenError(ctx, err)` reports
    through the same rules, for a decider or handler of the application that
    hides an error.
- **The reflected-form rules a custom renderer needs are exported from `mx`,
  so `html` and `shadcn` no longer keep copies of them that drift apart.**
  `mx.FormValueText` is the text an input shows for a field value, the text the
  `html` parser reads back, and `mx.FormValueChecked` whether its checkbox is
  checked; `mx.OptionComponents` renders a field's option list,
  resolving a context list while rendering; `mx.SetElemType` and
  `mx.SetMemberValues` tell a set-shaped field and its members;
  `mx.BrowserTag` drops HTML `required` where a blank keeps the stored value;
  `mx.MaskSensitiveError` is the error a `form:"sensitive"` field shows;
  `mx.TextIsRFC3339`, `mx.MaxDateTimeLen`, `mx.FieldLabel`,
  `mx.StringInputType` and `NamedOption.Label` complete the set.
- **`form:"key"` matches repeatable rows by the record they stand for.** A
  key, such as a row's ID, renders as a hidden input but is never written from
  the POST, and a submitted row starts from the loaded row whose key it sends.
  Rows were matched by client-controlled position markers, so a tampered POST
  could save one row's `form:"readonly"` cells, or a stored secret, under
  another row's `form:"hidden"` ID, and an `onSubmit` updating by ID wrote
  them to the wrong record. A key naming no loaded row now makes a new row
  with a zero key, and the values follow the record also when the stored rows
  changed order between the GET and the POST. A top-level key keeps its
  loaded value too. Rows without a key keep the position markers.
- **`web.GlobPageSource.Confine` keeps a source inside its `Dir`.** It globs
  and reads through an `os.Root`: a relative symlink that stays below `Dir` is
  followed, a file reached through any other symlink fails the source, a
  directory reached through one is not searched, and a `Pattern` reaching
  above `Dir` with `..` is an error. Set it for content that people who may
  not read the server can write; `Dir` stays trusted by default, because
  deploy tools symlink content directories.

- **`form:"maxrows=N"` and `mx.DefaultMaxRows` cap a repeatable field.** Rows
  were bounded only by Go's form limits, so one 218 KB POST of forged row
  markers rendered a 6 MB page and allocated about 127 MB, and a row whose
  cell failed made one `mx.ReportError` call per forged row. A field now takes
  at most `mx.DefaultMaxRows` rows (1000), or the cap of its tag: the add-row
  button is gone at the cap, a forged add-row click past it adds nothing, and
  a POST with more rows is rejected before any row is bound.
- **`web.GlobPageSource.MaxFileSize` limits the size of a page file.** Every
  Markdown file was read whole, also for a sitemap, and no file had a limit,
  so a huge, sparse or growing file cost its size in memory on every request.
  A file past `web.DefaultMaxPageFileSize` (10 MiB), or the source's own
  limit, now fails the source, and a sitemap, llms.txt or page list reads only
  the head of a Markdown file holding its front matter.

- **Form fields say more, in markup screen readers read.** A field's help
  text and each of its error messages get ids that the control's
  `aria-describedby` lists, after what it referred to already, such as a
  date's format hint, so a screen reader reads them with the control
  (`role="alert"` on server-rendered markup is not announced on a full page
  load); `mx.AddDescribedBy` does it for a decider of the application. A file
  field holding a file says so next to the picker, which the browser labels
  "No file chosen" either way, with its name (`mx.StoredFile`) and that a
  blank keeps it; a `form:"sensitive"` input holding a value says that a
  blank keeps it; and an add-row or remove-row click after text was typed
  into a sensitive input says it must be typed again
  (`mx.FormTexts.RetypeSensitive`). shadcn takes the captions from the new
  `Labels.FormStoredFile`, `FormStoredFileUnnamed`, `FormKeepStoredFile` and
  `FormKeepStoredValue`.
- **Form-level messages can be styled.** `ReflectFormConfig.FormMessage`
  renders the messages above a form, and `shadcn.FormMessage` renders them
  as a destructive `Alert`; the default paragraph carries
  `data-slot="form-message"`.
- **Date and time errors and formats can be translated.** The errors of a
  date or time field are `mx.DateTimeError` values (with the
  `mx.DateTimeProblem` and the bounds), user messages a renderer translates;
  shadcn takes the formats and messages from the new `Labels.FormDateFormat`,
  `FormDateTimeFormat`, `FormTimeFormat`, `FormDateTimeNotInFormat`,
  `FormDateTimeTooEarly`, `FormDateTimeTooLate` and
  `FormDateTimeOutsideRange`, and shows the same translated format as the
  placeholder and in the hint of a text fallback.
- **Datetime and time inputs keep milliseconds.** A fraction of up to three
  digits, which an input with a step under a second sends, is read and
  written back, so a `form:"step=…"` down to a millisecond works; a value
  that is no whole number of seconds after `min` gets `step="any"`.
- **`mx.CheckNumberRange` and `mx.BoundFieldError` are exported** for a
  decider of the application, the range check and the error bound the
  reflected forms apply to every field.
- **`cva.Config.Composes` builds a variant config on other configs.** A
  component can share another component's variant table instead of restating
  it: the composed configs resolve first with the caller's props over the
  merged defaults, a composer's `DefaultVariants` retune the composed ones,
  and the `"class"` override is added once at the end. Ported from cva
  v1.0.0-beta.12, which replaced its earlier `compose()` function with this
  `composes` option.
- **`logview` can search the whole log on the server.** With
  `Config.SearchParam` set, changing the filter reconnects the stream with
  the filter as a query parameter, and the handler answers with the matching
  history and live lines, tested with the new `Config.Matches`, the same
  rendered-text match the browser filter applies. `cmd/example-logstream`
  demonstrates it.
- **A docs-site section for `hx` and streaming.** A live-feed tutorial and
  how-to guides cover the htmx attributes, `mx.SSEResponse`, `mx.KeyedID`,
  the `hx.SSE*` attributes, `shadcn.StickToBottom` and `logview`.
- **`Site.RegisterRoutes` can serve llms.txt and the Markdown alternates.**
  Set `Site.LLMsTxtOptions` to serve the llms.txt of `Site.LLMsTxt` at
  `/llms.txt` below the BaseURL (also available as the `Site.ServeLLMsTxt`
  handler), and `Site.MarkdownAlternates` to serve every public Markdown
  page's alternate at its `MarkdownPath`, with a content hash as ETag. Both
  are opt-in. Each alternate gets an exact route when `RegisterRoutes` runs,
  and whether the page is public is checked on every request.
- **`Page.HasMarkdownSource` checks for a Markdown alternate without copying
  the content.** `Site.LLMsTxt`, `Site.ServeMarkdown` and the MCP page tools
  use it instead of `MarkdownSource`, which copies string content on every
  call.
- **shadcn components for chat and agent UIs: `Message`, `Bubble`, `Marker`,
  `Attachment`, `Trace`, `CodeBlock` and `MessageScroller`**, ported from
  upstream's "AI elements" with their class strings reconstructed from the
  Base UI registry and `style-vega.css`, each with gallery examples. `Message`
  lays out a chat turn and `Bubble` its bubbles in seven variants with
  reactions; `Marker` is a status or divider row; `Attachment` a file card with
  upload states; `Trace` an agent's steps, its collapsible rows built on the
  `<details>`-based `Collapsible`. `CodeBlock` frames a code listing with a
  header, line numbers, diff lines and a copy button (one small shared script,
  labels in the new `Labels.CodeBlockCopy`/`CodeBlockCopied`); it does not
  highlight but takes highlighted markup, such as the `highlight` package's
  tokens, as children. `MessageScroller` is a transcript that follows new
  messages through `StickToBottom` and shows its scroll-to-end button
  (`Labels.MessageScrollerButton`) from `data-stuck` with CSS alone. Upstream's
  `shimmer` and `scroll-fade-*` effects come from shadcn's own stylesheet, not
  from Tailwind, so a running or uploading item pulses with `animate-pulse`
  instead and the edge fades are left out.
- **`shadcn.NativeSelect`**, upstream's styled native `<select>` with
  `NativeSelectOption` and `NativeSelectOptGroup`. Unlike `Select`, whose open
  picker is styled only where `appearance: base-select` is supported, it
  styles only the closed control and so looks the same in every browser.

- **`shadcn.Chart`: bar, line and area charts drawn as SVG in Go.**
  Upstream's Chart themes the SVG Recharts draws in the browser; here
  `Chart(kind, data, opts)` computes the scales, round axis ticks, grid, bars
  (grouped or stacked), lines (linear, monotone or step) and areas (stacked
  or not) server-side, with no script. Series are colored through upstream's
  `--color-<key>` variables, by default the theme's `--chart-1…5`; each point
  has a native `<title>` tooltip, and assistive technology reads a visually
  hidden table of the data instead of the SVG. Four gallery examples.
- **`shadcn.Calendar` loads other months itself.** With
  `CalendarOptions.MonthURL` the month buttons, PageUp/PageDown and an arrow
  key past the grid fetch the month's URL and swap in the calendar it
  returns, keeping the focus and the picked days, without htmx.
  `CalendarOptions.CaptionLayout` adds native month and year dropdowns
  (`MonthName`, `Labels.CalendarMonth`/`CalendarYear`). The gallery serves
  the months of its calendar examples as pre-rendered static fragments.
- **Range and multiple selection in `shadcn.Calendar`.**
  `CalendarOptions.Mode` picks a range (`CalendarRange`, with `RangeEnd`,
  `EndName` and upstream's range look) or several days (`CalendarMultiple`,
  with `Selected`, one hidden input per day). New Calendar Range and Month and
  year selector examples, and a Date Range Picker.
- **Calendar days say "Today" and "selected" in their names.** Today's
  accessible name is wrapped in `Labels.CalendarToday` and, in select mode, a
  selected day's in `Labels.CalendarSelected`, which the script moves with the
  selection, so a screen reader confirms a pick on the focused button.
- **`form:"widget=datepicker"`.** `shadcn.FieldDecider` renders the field as
  the DatePicker recipe, a popover trigger and a select-mode calendar that
  submits what a date input submits; other renderers show a date input.
  `shadcn.ContextWithDatePickerOptions` sets the calendar options per field,
  and `shadcn.DatePickerCalendar` answers its `MonthURL`. The placeholder is
  `Labels.FormPickDate`. The trigger is described by the field's help and
  error messages (`aria-describedby`), and the calendar's hidden input
  carries the `hx-trigger="change"` of every other control.
- **`highlight.Highlighter.Lines`** cuts highlighted tokens into one
  `mx.Components` per line, a token spanning lines into one span per line, so
  highlighted code can be numbered with `shadcn.CodeBlockLine`.
- **Browser tests for the inline scripts.** `internal/headless` runs a test
  page in the system's Chrome or Chromium (`--dump-dom`, no Go dependency); the
  calendar, CodeBlock copy and MessageScroller scripts are tested with it.
  Without a browser the tests skip, unless `MX_REQUIRE_CHROME` is set, as in
  CI.

- **`shadcn.Questionnaire`: one question at a time, each step a server round
  trip.** The port of shadcn/ui's Questionnaire (choice cards, a free-text
  answer, progress, previous/skip/next/submit) keeps no client state: the
  form posts the active item's answers with `questionnaire-item` and
  `questionnaire-action`, and the server answers with the same item and a
  `QuestionnaireError` or with the next item, over `hx.Post` or a plain form
  post. Choice cards are native radios and checkboxes; one small shared
  script makes Enter press Next and letter or number keys pick a choice.
  With it every component of the shadcn/ui registry is ported.
- **Pie, radar and radial charts and a styled chart tooltip.** `ChartPie`
  (a donut with `ChartOptions.Donut`), `ChartRadar` and `ChartRadial` join
  the bar, line and area kinds, colored per category through
  `ChartData.CategoryColors` or the theme; `ChartOptions.Tooltip` shows
  upstream's tooltip card on hovering a category, with CSS alone.
- **More of react-day-picker in `shadcn.Calendar`.**
  `CalendarOptions.NumberOfMonths` shows months side by side, sharing the
  buttons, the selection and the keys; Shift+PageUp/PageDown move a year;
  `ExcludeDisabled` keeps a range off disabled days; and the script's
  `calendarPick(name, date, label)` picks a day from outside the calendar,
  such as a typed date or a preset, while an `<input>` with
  `data-calendar-text` shows the pick as its value. New DatePicker recipes:
  Basic, Time picker, Input, With presets and RTL.
- **`shadcn.UtilitiesCSS` and `shadcn.UseUtilities`: upstream's shimmer and
  scroll-fade.** The `@utility` rules of shadcn's own stylesheet ship as a
  CSS string to add to the app's Tailwind input; with `UseUtilities` the
  components shimmer and fade their scrolled edges as upstream's do instead
  of pulsing.
- **`MessageScrollerButton(…, MessageScrollerStart)`**, upstream's
  scroll-to-start button, shown while the viewport is not at the top
  (StickToBottom now also sets `data-at-start`). Any `data-direction="start"`
  attrib makes it too.
- **Text-length, autocomplete and input-mode tag options.**
  `form:"minlength=…,maxlength=…"` become the input's attributes and are
  checked on the server (`mx.CheckTextLength`, in UTF-16 code units and
  with a textarea's line break counted once, as the browser counts; a
  stored text posted back unchanged is not checked, as the browser does not
  check it, so a bound added later does not block saving the form), and `form:"autocomplete=…,inputmode=…"` tell the browser
  what to fill in and which keyboard to show.
- **Several files per field, and file previews.** A `[]string`, `[][]byte` or
  `[]*multipart.FileHeader` field takes a multiple file input and binds every
  upload (`mx.MultipleFiles`); a `*multipart.FileHeader` field needs no tag;
  `form:"accept=…"` limits the picker. shadcn's file input previews the
  chosen images and shows the progress of an htmx upload.
- **`mx.AddOutOfBand`: out-of-band fragments from `onSubmit`.** An htmx
  submit's response carries them after the form, a toast or an updated row
  elsewhere on the page; a successful one is answered in place instead of
  redirected, so the fragments arrive. A boosted submit, whose response
  replaces the whole body, still redirects.
- **`mx.FieldPathFromContext` tells `ReportError` which field an error
  belongs to.** The form handler puts each field's path into the context of
  its parse, validation and rendering (`mx.ContextWithFieldPath`).
- **Standard option lists for reflected forms.** The new `stdoptions`
  package registers ISO 4217 currencies, ISO 639-1 languages and ISO 3166-1
  alpha-2 countries with `mx.RegisterNamedOptions`, so a field takes
  `form:"options=iso4217"`, `"iso639-1"` or `"iso3166-1"` after one
  `stdoptions.Register()` call. Option values are the codes and labels the
  English or German names from Unicode CLDR 49, picked per request with
  `stdoptions.ContextWithLanguage` and sorted by their localized name. The
  data is regenerated from cldr-json by `go generate ./stdoptions`.
- **`cva.DefineConfig` sets the class concatenator program-wide.** Ported from
  cva v1.0.0-beta.12: `DefineConfig(cva.Options{CX: ...})` returns a
  `Factory` whose `New` resolvers pass their assembled classes to `CX` (one
  argument each, empty ones left out), and `Factory.CX` exposes it directly.
  That makes it the single place to wire in tailwind-merge; `cva.New` is the
  zero `Factory` and behaves as before.
- **`logview.Config.OverwriteCR` reads carriage returns like a terminal.** A
  progress bar that redraws itself with `\r` renders as its final state
  instead of one line per redraw, in plain-text lines and in decoded JSON
  strings alike; a trailing CR or CRLF still ends the line. Off by default,
  so a log that uses `\r` as a separator loses nothing.
- **`logview.Config.Expandable` opens a record into its pretty-printed form.**
  Each JSON record becomes a `<details>` whose summary is the usual compact
  line and whose body shows the whole record, one field per line with nested
  objects and arrays indented, styled through the new `ClassDetails` and
  `ClassPretty`.
- **Front matter fields of your own survive.** `Page.FrontMatter` holds every
  field of a Markdown page's front matter, the ones `GlobPageSource` maps to
  page fields included, with nested objects as `map[string]any` whatever the
  format, so a `PageRenderer` can read an `image`, `layout` or `aliases`
  again. Translations now also get an `og:locale:alternate` tag each from
  `Site.AddPageMetadata`, which link previews read instead of hreflang.
- **`mcp.GuardOptions.CORS` lets pages on the allowed origins call the
  endpoint from a browser.** `GuardHandler` answers their preflight with the
  methods and headers of the Streamable HTTP transport and sets
  `Access-Control-Allow-Origin` (exposing `Mcp-Session-Id`) on every response
  to an allowed origin, its own errors included. Credentials are not allowed;
  CORS stays off by default.

### Changed

- **The module path is `unger.software/go-mx`**, and `unger.software/go-mx/mcp`
  for the MCP module, instead of `github.com/ungerik/go-mx`. The code stays in
  the GitHub repository; `unger.software` answers the go command's lookup with
  a `go-import` tag that points there. Replace `github.com/ungerik/go-mx` with
  `unger.software/go-mx` in imports and `go.mod`. go-fs and go-enum moved the
  same way: go-mx requires `unger.software/go-fs` v1.0.0, and the tools
  module runs `unger.software/go-enum` v1.4.0.
- **`highlight.GoSource` generates the class shortcuts.** The Go source it
  emits builds the block with `html.PreClass("hl", …)` and each token with
  `html.SpanClass("hl-keyword", …)` instead of `html.Pre(html.Class(…), …)`
  and `html.Span(html.Class(…), …)`. The markup it builds is unchanged.
- **`shadcn.SidebarMenuButton` given an `href` is a link.** It renders an
  `<a>` instead of a `<button>`, upstream's `asChild` navigation item, so a
  sidebar menu can navigate without a script.
- **The documentation site uses the shadcn Sidebar and a mode toggle.** Its
  navigation is `shadcn.Sidebar` with the site's own classes merged over the
  defaults (prominent group labels, a sticky column that collapses out of
  sight), and the theme button became shadcn/ui's mode toggle: a sun or moon
  icon opening a menu with Light, Dark and System, where System follows the
  operating system's setting. Without a saved choice the demo pages now follow
  the system instead of starting light. Footnote references show in brackets,
  as on GitHub.
- **`HandleHTTP` is renamed to `ServeHTTP`** on `html.Document`,
  `xml.Document`, `web.Robots`, `web.Sitemap`, `web.SitemapIndex` and
  `web.LLMsTxt`, so each is an `http.Handler`: register one with
  `mux.Handle(pattern, doc)` instead of `mux.HandleFunc(pattern, doc.HandleHTTP)`.
- **`Site.HandleLLMsTxt`, `HandleRobotsTxt` and `HandleSitemapXML` are
  renamed to `ServeLLMsTxt`, `ServeRobotsTxt` and `ServeSitemapXML`**, the
  prefix of the other methods that write a response (`ServeMarkdown`,
  `ServeHTTP`); `Handle` is what a mux calls registering a handler.
- **`html` constructors take the attribute their element requires as the
  first argument**: `Img(src, …)`, `Track(src, …)`, `OptGroup(label, …)`,
  `Data(value, …)`, `Map(name, …)` and `BDo(dir, …)`. The argument is the
  element's only source of that attribute: the same attribute passed again
  among the others makes `Render` fail as a duplicate. A value the spec does
  not allow makes `Render` return an error: an empty `src` of `Img` or
  `Track` (also next to a `SrcSet`), a `Map` name that is empty or holds
  ASCII whitespace, and a `BDo` dir other than `DirLTR` or `DirRTL`.
  `OptGroup` and `Data` render an empty argument as an empty attribute. So
  the `ThumbnailSrc` of `magicui.HeroVideoDialog` and the `ImageURL` of a
  `magicui.AvatarCircle` are required now.
- **`shadcn/magicui` components left at their defaults write no `style`
  attribute.** A Content-Security-Policy without `'unsafe-inline'` in
  `style-src` makes the browser ignore every `style` attribute, and every
  component wrote its defaults into one. Now an option left at its default
  is a class on the element (`[--blur-fade-duration:0.4s]`), fixed
  declarations are classes or `@utility` rules in `magicui.CSS`, and only
  options that are set go into `style`. 26 of the 41 components render
  without a `style` attribute at their defaults; a caller class such as
  `[--shimmer-color:#3b82f6]` replaces a default through `Cn`, which works
  under such a policy where the option does not. The 15 that still need one,
  for an index, a seeded position or a computed value per element, are listed
  in `shadcn/magicui/README.md` under "Strict Content-Security-Policy", and
  a test in `magicui_test.go` fails for any other. A caller class now also
  beats a component's default where the inline default used to win (the
  background of a GlareHover, ComicText's lettering and font size). A
  BorderBeam's width and the corner radius of its path both read
  `--border-beam-size`, and its border width is inherited from the parent,
  since the caller's classes go to the beam.

- **The gallery and the documentation site share one theme head.**
  `theme.css`, the shadcn/ui new-york-v4 stylesheet the tutorials tell readers
  to copy, is now `internal/shadcntheme/theme.css` (was
  `cmd/shadcn-gallery/theme.css`), next to the `<head>` wiring both use. That
  head loads Tailwind's browser build at a pinned version (4.3.5) with a
  Subresource Integrity hash instead of the floating `@4` tag, so a new
  Tailwind release can no longer restyle the demo pages without a commit.
  The gallery's output is otherwise unchanged apart from its demo links and
  one command: the breadcrumb examples link `#` instead of the root paths `/`
  and `/components`, which do not exist where the gallery is published, the
  attachment, marker and trace examples link `#` instead of a fragment of
  their own name, and the floating `CodeBlock` example shows the gallery
  command writing to `./dist`.

- **`shadcn.StyleSlot` is exported.** The helper every `shadcn` component
  finishes its element with (merge the caller's classes over the base classes
  with `Cn`, set one `data-slot`, dedupe attributes), formerly the unexported
  `finish`, so add-on packages such as `shadcn/magicui` build their components
  the same way.
- **`twmerge.Merge` caches its results** like tailwind-merge does (its
  two-generation cache of 500 entries, read under a read lock so concurrent
  renders do not wait on each other), so building a component no longer
  re-merges its base classes: a `shadcn.Button` with a caller class takes
  1.6 µs and 23 allocations instead of 20 µs and 294.
- **`shadcn.CommandItem` carries upstream's item classes.** The selected item
  is highlighted by `data-[selected=true]:` instead of `hover:`, disabled
  items are dimmed, and icons without a color class are muted.
- **`html.NewDocument` sorts attributes onto `<body>`.** Its body arguments
  are sorted as `mx.NewElement` sorts those of any element: what
  `mx.AsAttribs` accepts (an `Attrib`, an `Attribs` map, a struct with
  `attr` tags) goes to `BodyAttribs`, the rest to `BodyChildren`. So
  `NewDocument("T", html.Class("dark"), content)` renders
  `<body class="dark">` instead of the escaped text `class='dark'` inside
  the body. A nil `Attrib` among those attributes is left out, as a nil
  argument is. Two exceptions: a `Component` is always a child, even one that
  also provides attributes, as `Render` treats `BodyChildren`; and a `lang`
  attribute such as `html.Lang("de")` sets `Document.Lang` on the `<html>`
  root, where the language of the page belongs. Only a static `lang`
  (`mx.Attribute`, `mx.ConstAttrib`) can be moved; another one, or a second
  one, makes `Render` return an error instead of landing on `<body>`; of
  several such `lang` attributes only the first error is reported.
  Without children `BodyChildren` is now nil, so `web.PageTypeRenderer`
  still renders `Page.Content` into a document from `NewDocument(title)` or
  one given only body attributes. Errors about a name in `BodyAttribs` that
  `NewDocument` filled mention that it put its arguments there.
- **`mx.NewElement` drops children `AsComponent` converts to nil**, as
  `mx.AsComponents` already did, so an `AsComponent` replacement can filter
  values out by returning nil; the `AsComponent` docs show it for an
  attribute passed as a child.
- **Attributes passed as a child render as `name='value'` text.**
  `mx.DefaultAsComponent` asks `mx.AsAttribs` before the `error` and
  `fmt.Stringer` cases, so every attribute shape that reaches it through
  `mx.AsComponents` or `mx.ModifyOnRender` (an `Attrib`, a `[]Attrib`, an
  `Attribs` map, an `AttribProvider`, a struct with `attr` tags) renders
  alike, as space-separated `name='value'` texts formatted by the new
  `mx.AttribStringContext`, whatever the type's `String` method returns: an
  enum attribute such as `html.AutoCapitalize` no longer as its bare value,
  an `mx.UniqueID()` or a `[]Attrib` no longer as a pretty dump, and an
  `Attribs` map no longer escaped twice. Each value is computed when the
  child is rendered, with the render context, as for an attribute of an
  element, so a failing value, as of an `mx.ErrAttrib`, makes `Render`
  return its error instead of showing it on the page. Name and value are
  escaped, a nil `Attrib` is left out, and a `Component` that also converts
  to attributes stays a `Component`.
- **`mx.ConstAttrib` and `html.BoolAttrib` implement `fmt.Stringer`** like
  `mx.Attribute`, formatting as `name='value'`. A `ConstAttrib` without `=`
  is now both name and value, as a boolean attribute
  (`ConstAttrib("hidden")` renders `hidden="hidden"`), instead of
  panicking.
- **`html.Document.Body` is renamed `BodyChildren`**, since it holds the
  children of `<body>`, not a `Body` element, and pairs with the new
  `BodyAttribs` as `Attribs` and `Children` do on `mx.Element`, and its type
  is `mx.Components` instead of `mx.Component` (wrap a single child as
  `mx.Components{child}`). It is now always rendered as those children, even
  when an element could also convert to attributes (an `mx.AttribProvider`,
  a struct with `attr` tags), which `Body(…)` used to turn into attributes
  of `<body>`. `web.PageTypeRenderer` renders `Page.Content` into a
  document whose `BodyChildren` is nil or empty.
- **The gallery's pages link to each other relatively**, naming the
  `index.html` files (`components/button/index.html`, `../../index.html`), so
  `cmd/shadcn-gallery -out` writes a site that works under any URL path and
  opened from disk. The `-base` flag is gone; the server answers the same
  `…/index.html` paths.
- **A static `shadcn.Calendar`'s days are text, not buttons.** As
  react-day-picker renders days without a mode, a calendar without a `Name`
  shows each day's number with its `DayLabel` as screen-reader text and names
  its table by its month; the days are no longer Tab stops and the selected
  one says "selected" instead of being `aria-pressed`.
- **The MessageScroller buttons leave the tab order while hidden**, after
  fading out.
- **Readonly text, number, date and textarea inputs of a shadcn form look
  readonly** (a muted background, no focus ring).
- **A `database/sql` text an input cannot show is shown and kept.** A NUL or
  invalid UTF-8 shows as U+FFFD with a note, a line break in a one-line input
  gets a note, and saving the shown text unchanged keeps the stored text; a
  new value is scanned, where every save used to fail. A plain string's line
  breaks, which a one-line input strips, are kept the same way.

- **Attribute values keep their line breaks and tabs.** The `CheckedWriter`
  writes them as `&#10;`, `&#13;` and `&#9;` instead of replacing them with
  spaces, so a script reading an attribute back gets the value written.
- **An indenting `CheckedWriter` leaves the inside of `pre`, `textarea`,
  `script` and `style` as written.** It no longer breaks lines and indents
  there, which changed the shown code of a `<pre>` with element children;
  `shadcn.CodeBlockContent` no longer needs to render its `<code>` through a
  non-indenting writer.
- **A `Today` day's `aria-label` reads "Today, …"** (`Labels.CalendarToday`),
  also in a static calendar, so tests matching the bare date need updating.

- **`shadcn/twmerge` follows tailwind-merge 3.7.0.** An axis shorthand now
  overrides the logical sides (`ps-2 px-4` → `px-4`, likewise for `my`,
  `inset-x`, `border-x`, `scroll-px` and the rest), `columns-auto`,
  `max-h-none`, `leading-none`, bare `bg-conic`, `shadow-inner` and container
  sizes like `inline-2xl` merge with their groups, and arbitrary `color()` and
  `light-dark()` values are colors, not lengths. It also carries the
  unreleased upstream fix #721: a legacy leading `!` with a postfix modifier
  (`!text-lg/7 !text-sm` → `!text-sm`) no longer skips the conflict.
- **A `FieldLabel` choice card tints on hover and draws the focus ring.** As
  upstream's style sheet now does, the card wrapping a `Field` shows the
  focus ring of the control inside it, and `Checkbox`, `RadioGroupItem` and
  `Switch` drop their own there. Unlike upstream, whose classes for this do
  not take effect, the ring really is drawn once, a control labelled inline
  keeps its own focus ring, and a checked card keeps its selected tint on
  hover.
- **`cva` compound variants treat an empty prop as omitted.** A variant
  already fell back to its default for `""`, but a compound variant matched
  the `""` itself, so a compound on a default value missed whenever a caller
  passed the variant unset, and a config resolved differently once wrapped
  in `Composes`. Now the composed configs, the variants and the compound
  variants all see the default. This deliberately differs from
  class-variance-authority, where an explicit `""` overrides the default in
  compound matching.
- **A `database/sql` type gets the widget of the value it holds.** A
  `sql.NullBool` is a checkbox with a clear control for its null, a
  `sql.NullInt64` or `sql.NullFloat64` a number input with its `min`, `max`
  and `step`, and a `sql.NullTime` the datetime widget, instead of a text input
  of the driver value; a blank number or time stores the null. One holding
  text, such as `sql.NullString`, stays a text input. `DetectField` decides by
  what the type's `Scan` reads.
- **The MCP `list_pages` tool pages its results.** It returns 50 pages unless
  asked for another `limit`, at most 200 (`DefaultListLimit`, `MaxListLimit`),
  and sets `next_cursor` when more remain, to be passed back as `cursor`.
  Before, it returned every public page at once.
- **`get_page` compares pages by path and builds the URLs of the requested
  page only.** It no longer builds a description of every public page per
  call, and it reports a broken page to `OnError` only when that page was
  asked for.
- **`logview.View` connects its stream on an inner element instead of the
  root.** `sse-connect` and `sse-close` move to the element holding the scroll
  area and error sink (`hx-ext` stays on the root), so a search can reconnect
  without replacing the toolbar.
- **`mx.Route.Path` returns an error and takes a single values map.**
  `Path(values map[string]any) (string, error)` replaces
  `Path(values ...map[string]any) string`.
- **`mx.MaskSensitiveError` returns an `error`** holding every user message
  of the masked error, joined when there are several, each kept as the error
  it is where its text is its message.
- **A timeout of the server's own call is a 500, not a client that went
  away.** `mx.RespondNonContextError`, `mx.SSEResponse.SendError`,
  `mx.ReportHiddenError` and the reflected forms took every
  `context.Canceled` or `context.DeadlineExceeded` for a disconnected client,
  so a database query under its own `context.WithTimeout` answered an empty
  200 and was never reported. Only such an error while the request's context
  is done is now silent; the same errors while the client still waits are
  answered with a 500 (or an error event) and reported, and so is a real
  error joined with a `context.Canceled` of a fan-out's own cancel.
- **`mx.RespondNonContextError` takes the request: `RespondNonContextError(w, r,
  err)`.** It now passes the error to `mx.ReportError`, which needs the
  request's context, and the former `(w, err)` had none to give. A sibling
  function taking the request would have left two ways to answer the same 500,
  one of them reporting nothing, and nothing is tagged yet; a caller in a
  handler has the request at hand. Pass it as the second argument.
- **A reflected form reads a multipart body up to 32 MB.** Every reflected form accepted a multipart body of any size, also one without a file field, and the parser writes file parts past `MaxMemory` to disk, so a single request could fill it. A larger body now answers 413. The new `ReflectFormConfig.MaxUploadSize` sets the bound per handler, and `mx.DefaultMaxUploadSize` sets it for all; a negative value removes it, for a handler behind a limit of its own (a larger `http.MaxBytesReader` limit is otherwise cut to it). Urlencoded bodies keep net/http's 10 MB limit, or that of an `http.MaxBytesReader`.
- **The static `shadcn.Calendar` marks the selected day differently.** The selected day's button no longer carries `aria-selected`, which ARIA does not allow on a button: it is `aria-pressed`, and the look moved from the `aria-selected:` class variants to `data-selected="true"` with `data-[selected=true]:` variants, so styles or tests keyed to `aria-selected` on the button need updating. Day buttons show a focus ring, disabled days no longer light up on hover, and days of the adjacent months are muted but no longer faded like disabled days.
- **go-mx requires Go 1.27 and no longer depends on
  `github.com/domonda/go-types`.** The `doc/dbdoc` record types use the
  standard library `uuid.UUID` for their ids and `*uuid.UUID` for the nullable
  `Text.FontID`. Unlike the go-types ids, `uuid.UUID` has no `Scan` and `Value`
  methods: the default converter of `database/sql` stores it as its string form
  and scans it from a string or 16 bytes, but a driver that converts arguments
  itself has to support the type.
  `Document.Name` is a `string`, and the nullable `DocVersion.Description` and
  `DocVersion.CreatedBy` are `*string`, so they are no longer trimmed the way
  the go-types string types trimmed them. Only a nil pointer is NULL now: an
  empty string or the Nil UUID is stored as such, where the go-types nullable
  types stored it as NULL.
- **go-mx depends on `github.com/ungerik/go-fs` v1.0.0-rc.8 instead of
  v0.1.0.** `web.GlobPageSource.Dir` is a go-fs `fs.File`, so a module that
  uses it moves up to the new go-fs as well, whose breaking changes, like the
  `context.Context` that `File.ReadAll` and `File.WriteAll` take now, are
  listed in its
  [migration guide](https://github.com/ungerik/go-fs/blob/v1.0.0-rc.8/docs/MIGRATION_v1.md).
  `GlobPageSource.Pages` checks its context before each file and passes it on
  to the file reads, so a cancelled context ends it with the context's error,
  also when it yields pages without content, as for a sitemap, or when no
  file matched. A `%` in a `Dir` given as a plain path is taken literally
  now: the `File.Path` of go-fs v0.1.0 percent-decoded local paths, so a
  `Dir` of `fs.File("a%20b")` matched the files below `a b`. A matched file
  is also read as matched: one whose relative path began with `~`, like
  `~draft.md` or a file below a directory named `~`, used to be read from the
  home directory. A `Dir` that names no directory on the local file system,
  like a URI of another file system, fails the source; go-fs v1 gives it its
  URI as path, which matched no file, so the source was empty without an
  error. On Windows go-fs v1 reads a file URI with a host, like
  `file://server/share`, as the network share `\\server\share`, where v0.1.0
  took `server/share` for a relative path.
- **`web.GlobPageSource` skips hidden and special files and reports a file it
  cannot stat.** Like a shell glob, a wildcard of `Pattern` no longer matches a
  name beginning with `.`, so `*` does not publish `.secret.txt` as the page
  `/.secret`; a pattern that names the dot, like `.well-known/*.txt`, still
  matches; on Unix an escaped `\.` does too. Directories, named pipes, sockets
  and devices are no pages: a named pipe blocked the source past any deadline
  and a symlink to `/dev/zero` was read without end. An HTML or text file
  whose stat fails, like a dangling symlink, fails the source instead of
  being yielded without dates, which kept it out of the sitemap, while a file
  that is gone since the glob listed it, as during a deploy, is skipped. A
  missing `Dir`, or one that is a file, fails the source as well instead of
  matching nothing. `Dir` stays trusted, as its doc now says: symlinks below
  it are followed, so they can publish files from outside it.
- **`web.GlobPageSource` no longer includes the front matter in the content of
  a Markdown page.** It is parsed into the page fields, and passing it along as
  well put it into every rendering of the page — and into the Markdown
  alternate, where a reader would get the YAML block as text. The front matter
  is also read for a `lang`, the new `Page.Lang`. A locale like `en_US`, as
  Jekyll writes it, becomes the language tag `en-US`; anything else that is
  no language tag fails the source with the name of the file, as front matter
  that cannot be parsed now does too. A `ContentRenderer` that parsed the
  front matter itself for fields of its own no longer gets it: only `title`,
  `description`, `lang`, `date`, `publishDate`, `draft` and `tags` are read.
- `Site.AddPageMetadata` sets the html `lang` attribute from `Page.Lang` before
  `Site.Lang` (the new `Site.PageLang`), and fails for a page that does not
  pass `Page.Validate` even when the renderer declared the page URL itself, so
  a page with a Path needs a `Site.BaseURL` in every case. A
  renderer declaring it has to declare the canonical URL of the page, because
  `Site.PageHeaders` sends that one: a document whose `og:url` names another
  URL is an error rather than a response with two canonicals. `Site.Validate`
  checks `Lang` and `DefaultLang` too, and `Site.Sitemap` fails for a public
  page whose links cannot be built, instead of listing a URL that answers
  with an error.

- **`mx.SSEEventError` is `"mx-error"`, not `"error"`.** A browser dispatches
  its own transport failures at the `EventSource` under the name `error`, so a
  subscriber to `error` would also fire on every dropped connection, with an
  event carrying no data for htmx to swap. Both names are unreleased — the
  rename happened within this cycle, so there is nothing to migrate; it is
  recorded because anyone naming their own SSE events walks into the same
  collision.

- `web.GlobPageSource.Dir` now scopes the glob: `Pattern` is matched below it
  instead of against the working directory, so the directory is named once
  rather than repeated in both fields where the two could disagree. A `Pattern`
  that is absolute while `Dir` is set is an error, and a directory matching the
  pattern is skipped instead of being read as a page.

- **`hx.ScriptFromCDN` and `hx.ScriptDebugFromCDN` load htmx 2.0.11**
  instead of 2.0.10, with new Subresource Integrity hashes verified against
  both the npm tarball and the jsDelivr bytes. 2.0.11 is a patch release: it
  fixes `hx-push-url="false"` on an ancestor of a boosted element and
  out-of-band targets of a detached context element, and adds the
  `<hx-partial>` response tag backported from htmx 4. The package stays on
  htmx 2, which npm still publishes as `latest` (htmx 4 is `next`).

- **htmx is served from jsDelivr, not unpkg.** `hx.ScriptFromCDN`,
  `hx.ScriptDebugFromCDN` and `hx.ScriptSSEFromCDN` now point at
  `cdn.jsdelivr.net`. The Subresource Integrity hashes are unchanged and were
  verified against the jsDelivr bytes. A Content-Security-Policy `script-src`
  allowlist that names `unpkg.com` has to name `cdn.jsdelivr.net` instead.

- **Closed sets of values are go-enum types, checked with the generated
  methods instead of hand-written lists.** An unknown value now fails with the
  generated `Validate` error (`invalid value "x" for type pkg.Type`) or
  resolves to the documented default with `ValidOr`, the same way everywhere.
  The build-time generator is pinned to go-enum v1.3.0 and all enum methods
  have been regenerated:
  - `pdf.Renderer.SetLineCapStyle` and `SetLineJoinStyle` take, and their
    getters return, `pdf.LineCapStyle` and `pdf.LineJoinStyle` instead of a
    string. An unknown style is the renderer error rather than a silent butt
    cap or miter join, so `pdf.LineCap` and `pdf.LineJoin` fail the render
    for one. The errors for an invalid unit, page size, orientation, blend
    mode or attachment `AFRelationship` are the generated ones too.
  - `hx.SetReswap` takes a `hx.SwapStyle` plus modifiers like `hx.Swap`, and
    returns the `Validate` error of an invalid style instead of sending it.
  - `web.Alternate.Rel` is the new `web.AlternateRel` type.
  - `shadcn.Button` and `shadcn.InputGroupButton` emit the default in
    `data-variant` and `data-size` for an unknown value, like every other
    component, instead of echoing it next to the default classes.
    `shadcn.SheetSide` and `shadcn.ResizeDirection` get the go-enum methods.
  - `logview.Class` gets the go-enum methods, and `Theme.CSS` ignores a
    `Styles` key that is none of the classes, as no markup carries it.
- **A reflected form posts urlencoded unless it has a file field.** It was
  always `multipart/form-data`, whose limit is 1,000 parts, and every field
  takes two (its value and `__present` sentinel), so 100 rows of 5 cells
  were rejected with 413 and the record could no longer be edited. A form
  without a file input now posts `application/x-www-form-urlencoded`, which
  allows 10,000 values. A decider that renders its own upload widget for a
  field that is no file field sets the new `FieldBehavior.Multipart` to get
  a multipart form, and a file field posted urlencoded with a file name is
  a field error instead of a save that silently drops the upload.
- **A reflected form no longer shows the text of an internal `onSubmit`
  error.** An error that is neither `mx.FieldErrors` nor the new
  `mx.FormMessage` was shown above the form as its `Error()` text, which
  could carry SQL, addresses or a go-errs call stack. The form now shows
  `mx.FormTexts.Error` ("The form could not be saved.", translatable)
  unless `mx.RevealInternalServerErrors` is set. Return a `mx.FormMessage`, or
  any error with a `UserMessage() string` method, also wrapped, for a message
  meant for the user.

### Removed

- **`html.ImgSrc`**: `html.Img(src, …)` takes the required `src` as its first
  argument.
- **The committed gallery and the Jekyll configuration.** `docs/shadcn/gallery/`
  is no longer committed and the `Gallery up to date` CI job is gone: the
  documentation site build writes the gallery and fails when it does not
  build. `docs/_config.yml` went with Jekyll; `docs/` holds only the Markdown
  sources now.

- **The `fpdf` and `wordpress` nested modules moved to their own
  repositories.** `github.com/ungerik/go-mx/fpdf` is now
  [`github.com/ungerik/go-mx-fpdf`](https://github.com/ungerik/go-mx-fpdf) and
  `github.com/ungerik/go-mx/wordpress` is now
  [`github.com/ungerik/go-mx-wordpress`](https://github.com/ungerik/go-mx-wordpress)
  (the CLI installs with
  `go install github.com/ungerik/go-mx-wordpress/cmd/wordpress-import@latest`).
  Both keep the history of their directory and require go-mx like any other
  consumer. The parity test of `pdf` reads the legacy reference PDF from
  `pdf/testdata/legacy_reference.pdf`, a copy kept apart from the
  `reference.pdf` that `TestGoldenPDF -update` rewrites, and the scenarios of
  the legacy parity suite (text flow, cells, shapes, saved state, page breaks
  and fonts, header and footer, images, conditionals) still run on every
  change to `pdf` as `TestLegacyParity`, against reference PDFs the legacy
  stack rendered into `pdf/testdata/parity/`.
- **The commented-out `reflectroutes.go`, `writereflect.go` and nested-route
  code.** Explicit `mx.Route`/`TypedRoute` registration and the typed
  attribute constructors replace them.
- **`hx.EventNoSSESourceError`.** htmx's `sse` extension never raises
  `htmx:noSSESourceError` — it does not check nesting at all, so an `sse-swap`
  element with no `sse-connect` above it subscribes to nothing silently. The
  constant named an event that cannot occur.

### Fixed

- **`shadcn.Sidebar`'s script no longer leaks global variables.** Its
  restore-on-load part declared a top-level `var w` and `var m`, which share
  the page's global scope with every other inline script, so a page script
  using either name was overwritten. On the documentation site, which uses
  both, every choice in the mode toggle threw. The script now keeps its
  variables in a function scope, and a headless Chrome test runs it next to
  the theme script.
- **`magicui.WarpBackground` clips its tunnel.** Its class
  `[clipPath:inset(0)]`, the React style key carried over from upstream, is
  no CSS property, so Tailwind generated nothing for it; it is
  `[clip-path:inset(0)]` now, and a test checks every arbitrary property the
  components use for a CSS property name.
- **A `magicui.BlurFade` inside a horizontal one moves vertically.** A
  vertical BlurFade set no `--blur-fade-x`, so it inherited the offset of an
  enclosing horizontal BlurFade; every root now resets both axes.
- **A `form:"widget=datepicker"` field with a non-ASCII Go name no longer
  panics the form render** in `shadcn.FieldDecider`: a field path that is
  not a valid HTML id cannot name the picker's popover, so the trigger and
  popover get an id keyed from the path, which the field label points at.
- **`shadcn.PopoverTrigger` reports whether its popover is open.** Its
  `aria-expanded` stayed `"false"`; `PopoverContent` now has a default
  `ontoggle` that keeps it in step (a caller's `ontoggle` replaces it), as
  the menus' triggers already were.
- **Enter in a `shadcn.Command` input no longer submits an enclosing
  form** when the search matches nothing or the selected item is disabled;
  cmdk prevents its default too.

- **A field error no longer shows the call stack of a go-errs error.**
  `mx.FieldErrorTexts` showed the `Error()` text of a field error that has no
  user message, and a `go-errs` error (`errs.New`, `errs.Errorf`) carries its
  call stack and function parameters in that text, so a decider or validator
  returning one put source paths and argument values on the page. It now
  shows `errs.MessageWithoutCallStacks(err)`, which removes them at every
  level, also from wrapped errors. `mx.BoundFieldError` measures the same
  text against `MaxFieldErrorLen`, so a short message no longer reads as the
  substitute because of its call stack. Requires `github.com/domonda/go-errs`
  v1.3.0 or newer.
- **An attribute name can no longer break out of its start tag.**
  `mx.CheckedWriter.Attribute` writes names unescaped and checked only that
  they were not empty, so `mx.NewAttrib("x onload=alert(1)", "")` rendered an
  event handler. It now refuses every name the new `mx.ValidateAttribName`
  rejects (whitespace, controls, `"`, `'`, `>`, `/`, `=`, `<`), with an error
  naming the offending character, as does `mx.Attribute.Validate`;
  `mx.ValidAttribName` is its boolean form. Rendering an element with a nil
  `mx.Attrib` in its attributes returns an error instead of panicking, and
  `mx.Element.AttribIndex` skips a nil entry.
- **A submit that fails no longer shows its uploads as stored.** The
  request's temporary files are removed with the response, so the re-rendered
  form said "Leave empty to keep it" about a file the next submit no longer
  had. The handler now renders the file fields as loaded, and a required one
  asks for the file again.
- **`highlight.TokenizeGo` keeps a block comment or raw string of a CRLF
  source whole.** go/scanner strips their carriage returns, so the token
  ended short and its tail was highlighted as code.
- **A required time-of-day type whose zero is midnight takes 00:00**, and
  shows a stored midnight, such as `civil.Time`'s.
- **A required enum that was not sent keeps a stored zero that is one of its
  options** instead of reporting "required".
- **A readonly repeatable field with no rows says so** ("None",
  `mx.FormTexts.NoRows`) instead of showing an empty box.
- **The error helpers no longer panic on a nil context or request** once a
  `ReportError` hook is set.
- **A missing directory in a `GlobPageSource` pattern is an error, not an
  empty source.** Like a missing `Dir`, a missing directory in the fixed part
  of `Pattern` (`blog/*.md` without `blog`) now fails the source. A cancelled
  context is checked before `Dir` is looked at, so it gets the context's
  error rather than one of `Dir`.

- **`form:"pattern=…"` is checked on the server.** It was only the input's
  pattern attribute, so a scripted POST stored any string. html.FieldDecider's
  parser now holds a string field to it, anchored to the whole text as the
  attribute is; an empty text and a pattern Go's RE2 cannot compile are not
  checked.
- **A missing `__present` sentinel no longer skips `required` and `min` of a
  number.** The 0 a submit-only form's `new(T)` starts a number with is still
  rejected for a required number and for one whose range does not include it
  (`mx.CheckNumberRange`); a stored number is kept, so a partial update keeps
  working.
- **A float written with more than 64 characters can be saved again.** The
  renderers write 1e64 and more in full, and the number fields took no more
  than 64 characters; they now take up to 327, the longest float64 written
  out.
- **A text-held date type that reads only its own spelling can be saved.** A
  `type DEDate string` whose `UnmarshalText` takes `02.01.2006` showed its
  text as not in the expected format and rejected every save; it now renders
  as a text input of its own text and binds what was posted through its
  `UnmarshalText`.
- **A failing temporary file of an upload is a 500.** A full or missing temp
  directory answered every upload with the client's 400 and was not
  reported; it is now a 500 that reaches `mx.ReportError`.
- **More hidden errors are reported.** A panic a binding guard recovers, a
  bug in the application's type, is reported with its stack; an internal
  error joined with a user message or with `onSubmit`'s `FieldErrors`, such
  as a failed audit write, is reported while the page shows the message; and
  a long error of long posted text, which `mx.BoundFieldError` hides, is
  reported as a stand-in naming its type and lengths, which quotes nothing
  of a value that may be forged.
- **The user message at a field is found in every error.** A message an `As`
  method supplies now shows at a field too, an empty message no longer hides
  one deeper in the tree, a `form:"sensitive"` field shows every message of a
  joined error, not only the first, an error without text reads "not a valid
  value", and a decider's `Validate` returning an empty `FieldErrors` is no
  error.
- **`logview` strips ANSI escape sequences instead of showing them as text.**
  Colour codes and other terminal sequences are removed from plain-text lines
  and from decoded JSON strings before parsing; `Config.KeepANSI` keeps them.
- **`TypedRoute.Path` fills in the pattern's wildcards.** It used to return
  the raw pattern, placeholders and all; it now fills `{name}`, `{name...}`
  and `{$}` with escaped values and reports a missing or unknown name as an
  error.
- **`GlobPageSource` can be cancelled inside the glob and the reads.**
  Directories are read in batches and files in 64 KiB chunks, with the
  context checked in between. Only a single stalled system call still blocks.
- **`GlobPageSource.Dir` is no longer a pattern.** A directory named like
  `content[prod]` is globbed below as named; only `Pattern` holds wildcards.
- **`GlobPageSource` opens each page file once and reads the file it
  checked.** The open does not block on a named pipe (O_NONBLOCK on Unix). A
  page file that cannot be opened now fails the source even when no content
  is read.
- **`GlobPageSource` errors no longer leak URI credentials.** A non-local
  `Dir` is printed without user info, query or fragment, and a local `Dir` URI
  with user info (a Windows UNC path) is refused before any error prints it.
- **A static enum without a validator rejects a value its list does not
  offer.** Only a type's own `Validate` or `Valid` rejected a forged value, so
  a forged `"42"`, or a `"0"` for a required enum whose zero is no option,
  was saved for a hand-written `Enums()` type, a single value or the member of
  an enum set. The form handler now checks such a type against its static
  option list, as the parser already checked a context list; a type with a
  validation method of its own is trusted to know its values.
- **A `form:"sensitive"` field masks `onSubmit`'s `mx.FieldErrors` entry.**
  After a blank submission the record holds the stored secret, and an entry
  such as `fmt.Errorf("token %q rejected", r.Token)` showed it at the field.
  It now reads its user message or "not a valid value", and is reported, as
  the field's own errors are, also for a cell of a repeatable row.
- **Every error a field shows is bounded by `mx.MaxFieldErrorLen`.** Only the
  `html` parse errors were, so a forged 200 KB value showed whole in the error
  of a go-enum `Validate`, which quotes it, and a checkbox set gave one such
  error per forged element. The bound now applies to every decider's parse
  errors and to validation errors, part by part, user messages included; the
  new `mx.BoundFieldError` applies it for a decider of the application. The
  `html` binders no longer quote a forged value before the bound drops it: a
  12 MB value in a `sql.NullInt64` field allocated about 1.1 GB, and about
  380 MB in a context-option select or a type whose `UnmarshalText` panics.
- **`web.GlobPageSource` reports a directory it cannot read.** A `Dir` with
  mode `000`, or an unreadable directory a wildcard matched (`*/*.md`), gave
  an empty source with a nil error, so an empty sitemap, llms.txt and MCP page
  list. Both now fail the source; a hidden directory is not searched unless
  the pattern names its dot. A `Pattern` without `Dir` that names a hidden
  directory with an escaped dot, like `/srv/site/\.well-known/*.txt`, gave
  pages without a path, which failed the sitemap; its pages now get paths
  below the prefix before the escape, as with `Dir`. With `Confine`, a
  symlinked directory leading out of `Dir` fails the source too, instead of
  being skipped.
- **The date, datetime and time widgets work on fields that hold the value as text.** A `string`, `*string` or named string type (a date type with an underlying string) tagged `form:"widget=date"`, `widget=datetime` or `widget=time` rendered an empty input, so editing a saved record showed no value, and every non-empty submit failed with `cannot assign time to <type>`. Now, in both the `html` and the `shadcn` renderer, the input shows the stored value: a `Format(string) string` method is asked for it, and otherwise text in the input's own form is shown. That form has no zone and carries seconds only when they are not zero: `2006-01-02`, `2006-01-02T15:04[:05]` and `15:04[:05]`. A submitted value is stored in that same form, through `UnmarshalText` when the type has it, so zero seconds are dropped and other seconds are kept. An empty submission stores the zero value, which a required field still rejects, and `form:"min=…,max=…"` is checked on the server. Stored text the input cannot show, such as another spelling (`06.07.2026`), an invalid value or a time with a zone, renders in a `type="text"` input with the same name instead of a blank input that would clear it on the next save. The text input is marked `aria-invalid` from the start, in `shadcn` together with its `Field` (unless the field is readonly, so never saved), and has the format to enter (`YYYY-MM-DD`, `YYYY-MM-DDTHH:MM` or `HH:MM`) as its placeholder (unless a `form:"placeholder=…"` sets one) and in a hint below it, linked with `aria-describedby`, which reads "Not in the expected format" when the stored text is invalid (until a submit's field error says so), so not only the color says so; shadcn takes the hint's captions from the new `Labels.FormExpectedFormat` and `Labels.FormInvalidFormat`. Posting such text back fails with a field error naming the format, so nothing is saved, and the form keeps showing the posted text, also in a repeatable row after an add-row or remove-row click. A `Format` method that answers invalid text with `""` gets the text input too, and a string type without `Format` shows its `MarshalText`. A value that is not a whole number of minutes after the field's `min` gets `step="1"`, so the browser accepts it unchanged; a `form:"step=…"` tag sets the step itself. A GET followed by an unchanged POST stores exactly the value the GET showed. The new `mx.DateTimeInput` and `mx.ParseDateTimeInput` make these decisions for both renderers (with `mx.DateTimeInputLayout` and `mx.DateTimeFormatError` for a custom one), and `time.Time` fields render and bind as before, apart from the sensitive masking, server-side range, `step` and pointer changes below.
- **Date structs and types that wrap `time.Time` keep their value in a date or time input.** A type such as `civil.Date` that declares the date widget rendered a blank date input, so an unchanged save stored the zero value. Its `MarshalText` now fills the input under the same rules as text, and its zero or null value renders none. Types that wrap `time.Time`, a type defined as `time.Time` or a struct embedding it (whose `MarshalText` is RFC 3339), render and bind like a `time.Time`: the defined type takes the parsed time converted, and the embedded time is set through its `UnmarshalText` with RFC 3339 when the type does not read the input's own form, and a result that reports itself null afterwards (`IsNull`, or a `driver.Valuer` answering nil) is refused, so a struct holding a validity flag next to an embedded time is never half set, while a nullable time with its own RFC 3339 `UnmarshalText`, such as `null.Time`, binds. A time-of-day or date-and-time struct whose text needs seconds, such as `civil.Time`, gets the submitted value with seconds, since the inputs leave zero seconds out. A nil embedded time pointer renders an empty input instead of panicking and takes a submitted date. Untagged, a struct embedding `time.Time` with text methods of its own, such as a date-only one, stays a text input through them, as before; with a date widget it is a date struct. A null result of any bind step is refused, so a posted RFC 3339 value cannot half set a flagged struct either, and a wrapped time only takes what the input sends, not its own RFC 3339 text. A string type whose `UnmarshalText` needs seconds, as a `civil.Time` held as text does, gets them when the input leaves zero seconds out. A date struct reads its own text back first, so a struct whose text the picker cannot show renders it in a text input that is not marked invalid, and an unchanged save keeps the value, also in a repeatable row after an add-row or remove-row click. A `min` or `max` on such a field is checked on the value as the input shows it; text the input can only show as text cannot be checked, so with a bound set it is rejected with the format to enter and its input is marked invalid. A date type whose `UnmarshalText` reads only its own spelling, such as `02.01.2006`, cannot take what the picker sends: it renders as a text input of its own text without a format hint (a `form:"placeholder=…"` names its format), also when null or sensitive, and a `min` or `max` on it fails the form when it is shown, with the new `mx.DateTimeTagError`, instead of rejecting every save. A date type that is no struct, such as an integer day count with text methods, binds through its `UnmarshalText` too, instead of failing with `cannot assign time`. A date or time field bound through a pointer gets a new pointee, so a rejected value never reaches a record a shallow-copying `load` shares with a store. A registered single-value struct that holds no time, such as a money type, is now a text input through `MarshalText`/`UnmarshalText` instead of a date and time field, and an untagged type defined as `time.Time` is detected as one. `shadcn` renders every such catch-all value as a styled text input in a `Field`, like a string, instead of the unstyled `html` fallback.
- **A `form:"sensitive"` date or time field no longer shows its value.** The date, datetime and time inputs echoed a sensitive `time.Time`, and the new text path would have echoed the stored text. Like a sensitive text input, the field now renders empty, and its validation errors no longer quote the posted value.
- **A `FormWidgetHint` now decides the widget the way a tag does.** `mx.DetectField` returns the hint's widget as the tag's `Widget`, so renderers and the parser read one value. A type whose `FormWidget()` returns `"date"` rendered `type="datetime-local"` and failed to bind; it now renders and binds like a field tagged `form:"widget=date"`, which lets a date type declare itself once instead of every field carrying the tag. A `"skip"` hint now skips the field like `form:"widget=skip"` instead of rendering and binding it, a `"checkbox"` hint renders a checkbox in `shadcn` instead of a switch, and an explicit tag such as `form:"widget=text"` is no longer overridden by an `"email"` hint. A nil pointer field whose element type has a value-receiver `FormWidget` no longer panics `DetectField`.
- **The `shadcn` date and time inputs render `min` and `max`.** A `form:"min=…,max=…"` tag reached the `html` date input but was dropped by `shadcn`; both now render it on a date, datetime or time input. The text fallback leaves it out, since a text input cannot enforce it, and the server now checks the range for every date and time field, `time.Time` included, so a crafted POST cannot store a date outside it (`mx.CheckDateTimeRange`). The check compares the wall clock, as the bounds have no zone, so an RFC 3339 offset cannot move a date across a bound (an offset of 24 hours or more, which RFC 3339 does not allow, is rejected), a value whose text cannot be read back is rejected when a bound is set, and it allows a time range that wraps past midnight (`min=22:00,max=06:00`) as the browser does. A value outside the range is still bound, so the re-render and a repeatable row keep it after an add-row click, but the form is not saved. A value that is not whole minutes after the `min` gets `step="1"`.
- **A tampered POST can no longer null a `form:"readonly"` field.** The `__clear__` sentinel was handled before the readonly skip, so a POST carrying a readonly nullable field's `__present__` and `__clear__` sentinels set it to null, an approval timestamp for instance. Readonly is now checked first, at the top level and in repeatable rows.
- **Repeatable rows keep their stored values.** Rows were rebuilt from the submission alone, so a readonly cell, never parsed, was saved as its zero value on every save, and a typo in a date followed by an add-row click blanked the row and the next save stored zero. Each row's `__row__` marker now carries the index of the loaded row it came from, also through the re-renders of add-row and remove-row clicks and of a rejected save, and a rebuilt row starts as a copy of that loaded row before the submission is applied: a readonly cell keeps its value, a rejected cell behaves as the same top-level field does (it keeps the stored value, or the posted text where the field keeps that, as for an out-of-range number or date and rejected date text), and a cell the client did not send stays as loaded; an added row starts at the zero value. Rows are matched by position, so an `onSubmit` that returns an error must not reorder or remove them; rows it appends have no origin. The marker reads `o<index>`, so the bare `1` of a page rendered before this change claims no row. The marker is client-controlled, so each loaded row goes to at most one submitted row and a marker naming no loaded row claims none.
- **`form:"readonly"` on a section, nested struct or repeatable field protects what is in it.** It only worked on leaf fields: a readonly repeatable field still rendered add and remove buttons and rebuilt its rows from a POST, and the fields of a readonly section were editable. Now every field inside is readonly, keeping its own options (a field tagged `form:"-"` stays skipped), a readonly repeatable field keeps its loaded rows and takes no add or remove command, and a readonly file input is disabled instead of required.
- **A nil pointer section no longer hides the fields after it.** The form walk stopped at a nil `*T` tagged `form:"nested"` or `form:"section=…"`, so every later field at that level was neither rendered nor bound, and in a repeatable row it was saved as zero. The nil section is still skipped; the fields after it are not.
- **Numbers are checked against `form:"min=…,max=…"` on the server.** Only the browser enforced the range, although a code comment said the parsers did. The bound value of an integer is compared exactly, so an `int64` bound above 2^53 holds, while a float is compared at its own precision, as a browser compares doubles, so a value on a decimal bound such as `max=99.9` is in range. `NaN` and infinities, which no bound can hold and no input submits, are rejected for any float field, as is a number text longer than 64 bytes. A bound that is no valid HTML number, or lies past the range of a double, is ignored, as a browser ignores it. The number stays bound, so the re-render shows it, and the form is not saved.
- **A rejected text value keeps the stored one.** A type whose `UnmarshalText` zeroes itself on an error, as `netip.Addr`'s does, lost its stored value on a typo, and in a repeatable row an add-row click then saved the zero value; the value is now unmarshaled into a copy.
- **Every field bound through a pointer gets a new pointee.** Text, number, bool and checkbox-set fields wrote a submission through the existing pointer, so with a shallow-copying `load` a rejected form could still change a record shared with a store; now they bind into a new pointee that starts as a copy, as date and time fields do. The fields of a pointer section are still written in place, so `load` must return a deep copy.
- **A slice of times tagged `form:"repeatable"` is skipped.** A `time.Time`, a type defined as it or a struct embedding one has no visible fields, so its rows had no cells and every save zeroed the stored times, and no input binds a slice of times; the field is now never rendered or bound, and its stored value is left alone.
- **An apostrophe in a form tag value no longer drops the options after it.** The tag parser opened a quote at any `'` or `"`, so `form:"label=Owner's email,readonly"` lost `readonly`, and `required` or `sensitive` the same way. Only a quote that starts a value opens one now.
- **The form tag of an embedded struct applies to the fields it promotes.** The form walk skipped embeds before reading their tag, so `form:"-"` on an embed still rendered and bound its fields, a mass-assignment hole, and `form:"readonly"` did not protect them. Now `-` omits them and `readonly` locks them.
- **Repeatable rows validate like top-level fields.** A blank optional enum in a row could not be saved, nor the "(none)" of an optional int enum anywhere, and a checkbox set in a row accepted members that are not enum values.
- **A required field cannot be skipped by leaving out its `__present__` sentinel.** The sentinel gate came before the required check, so a POST without it saved a blank required field, the zero of an int enum included, of a submit-only form or an added repeatable row. A field the decider does not render, or renders as nothing, is still left alone. A number that is no pointer is never blank there, so its `required` and range are not checked without the sentinel yet (`TODOS.md`).
- **A hidden `time.Time` round-trips.** It rendered without its zone in a format its parser could not read, so a form with a hidden `UpdatedAt` failed every save without a message; it now renders and binds as RFC 3339, whatever its widget or range tag.
- **A sensitive number no longer shows its value.** The number inputs of both renderers echoed it in `value=`.
- **A blank `form:"sensitive"` field keeps its stored value.** A sensitive text, number, date or time input renders empty, so an unchanged save cleared the stored value (or failed a required field), also in a repeatable row. A blank submission now means "unchanged", as with a password field, when a value is stored; with nothing stored a blank is parsed as before, so `required` and a number's range still reject it. A new value replaces the stored one. Every optional sensitive input now has the clear control, also when it is no pointer or nullable, as it could otherwise never be emptied: it is ticked while the value is empty, so a clear survives an add-row click or a rejected save, and text typed into the input wins over the tick. While a value is stored, a required sensitive input no longer carries the HTML `required` attribute, which made the browser block an unchanged save until the secret was typed again; the server still rejects a blank when nothing is stored. A sensitive field's validation errors read "not a valid value", as its parse errors do, since a type's own message may quote the kept value; the `UserMessage` of an `mx.UserMessageError`, such as an `mx.FormMessage` for a password rule, shows as it is (without what it was wrapped or joined with), and a number outside its range says "must be at least …". A tick on a value without a null clears it by parsing the blank, so its range, `required` and validation apply. The clear checkbox is named after its field ("clear Token"; shadcn takes the wording from the new `Labels.FormClearField`, such as "%s leeren"), and in shadcn only the box and its caption are clickable. `FieldKind.KeepsStoredWhenBlank` is the rule a custom decider can use to tell which kinds keep a blank's stored value, and `mx.KeepsStoredValue` tells whether a field holds one; the form handler and both renderers share it, so a value that is null without being zero, such as `sql.NullString{String: "x"}`, counts as nothing stored everywhere. Checkboxes, checkbox sets, hidden and file fields are unaffected, and so are selects, which show their stored option, so their "(none)" still clears.
- **A `time.Time` shown as text round-trips.** A time field tagged `form:"widget=text"`, also of a type defined as `time.Time`, rendered Go's `String()` form (`2026-07-06 09:05:07 +0200 CEST`), which its own parser rejects, so saving the form unchanged failed. It renders as RFC 3339 now (`2026-07-06T09:05:07+02:00`, fraction included), and the zero time as an empty input.
- **A form body that cannot be parsed is rejected.** A truncated multipart body, or one past a size limit, read as a submission of no fields, so `onSubmit` saved the unchanged record and the user's edits were lost without a message. The handlers now answer 400, or 413 for a body past the multipart limits, net/http's 10 MB for a urlencoded body or an `http.MaxBytesReader` limit (a larger one a caller sets is honored), without calling `onSubmit`. A URL query that cannot be parsed, such as one with a semicolon, fails nothing on its own: the body, parsed apart from it, is the submission. The handler removes a multipart body's temporary files when it returns, also behind a middleware that passes a copy of the request on, which the server's own cleanup does not see, and keeps the uploads of a form a middleware parsed itself. A body a middleware parsed first and failed to read is answered with 400 too, not saved as what was left; a middleware that reads a multipart form must parse all of it (`r.ParseMultipartForm` or `r.FormValue`, not only `r.ParseForm`). A body that is no form, such as JSON or one without a content type, is answered with 415.
- **A forged clear no longer sets a required field to null.** A POST carrying the `__clear__` sentinel of a required nullable or pointer field, which the forms never offer, saved it as null past the required check, also in a repeatable row. It is now rejected as "required".
- **A blank required number is rejected.** A number that is no pointer stored 0 for a blank submission, which a required field accepted, and the server-side range skipped a blank, so `form:"min=1,required"` saved 0. A blank required number is now "required", as the browser already checks, and the range is checked on the 0 a blank optional one stores, so an optional `min=1` int that the user empties shows an error rather than storing an out-of-range 0; a number that may be empty is a pointer.
- **A time with a zone keeps its instant.** The input shows a stored time's wall clock in its own location without the zone, and the submission was read as UTC, so 10:30 in Berlin was saved as 10:30 UTC and moved by the offset on every save, a date at midnight in New York by a day. An unchanged submission now keeps the stored value as it is, also in the hour repeated when the clocks go back, for `time.Time`, types defined as it and wrappers. A changed one is read in the zone the input showed the stored time in (the new `mx.DateTimeInputSpec.Time`, a wrapper's own named zone where its text shows the same time): a date at the first instant of its day, which is not midnight where the clocks jump over it, a time on the stored date, and a time posted with an offset keeps its instant in that zone. The range is checked on the time as the form will show it. A new record still reads UTC.
- **Pressing Enter saves a form with repeatable rows.** Enter in an input clicks the form's first submit button, which was the first row's "Remove" (or "Add row"), so it removed a row instead of saving. Such a form now starts with an out-of-sight default submit button that saves.
- **A hidden number or bool binds.** A `form:"hidden"` int, float or bool went through the text binder, which cannot parse it, so every save of a form with such a hidden field, such as a numeric per-row key, failed. It binds as a number or checkbox value now; a nil `*bool` stays nil.
- **A password widget no longer shows the stored password.** A field tagged `form:"widget=password"` (or hinted so) without `sensitive` rendered its stored value into the page. A password widget is now sensitive: it never shows its value, and a blank submission keeps the stored one.
- **An error no input shows is reported.** A hidden field, a hidden cell in a repeatable row such as a per-row key, a field the decider does not render and a path that names no field have no place for a message, so a parse error of a tampered hidden value, or an `onSubmit` `mx.FieldErrors` entry for such a path (a typo, say), failed the save with no visible reason. Such errors are now shown above the form, once each, worded as an `onSubmit` error would be, which is the `UserMessage` of an `mx.UserMessageError` such as an `mx.FormMessage`, otherwise `mx.FormTexts.Error`. An error of a repeatable field itself, such as one asking for at least one row, shows inside its box after the legend. A nil entry in `mx.FieldErrors` is no error rather than a panic.
- **A field the decider renders as nothing is left alone.** It still got a `__present` sentinel, so every save blanked it; it gets none now.
- **An upload is read into memory only up to `MaxMemory`.** A file field read the whole upload into a buffer of its size, whatever `ReflectFormConfig.MaxMemory` said, so one large POST could exhaust memory. A larger file is now a field error; the new `mx.FormMaxMemory(ctx)` tells a decider the limit.
- **The note on unlisted checkbox-set members says they are removed.** It read "(some current values are not available)", although saving drops them; it now says "(… and are removed when you save)", in `html` and in `shadcn.Labels.FormValuesNotAvailable`. A readonly set, which is never saved and keeps them, still reads "(some current values are not available)" (`shadcn.Labels.FormValuesNotAvailableReadonly`).
- **A select whose stored value the list no longer offers says that saving removes it.** Its disabled placeholder "(current value not available)" submits nothing, so a save clears an optional select's value without a word. An optional, editable select now has the note "The current value is removed when you save." below it, as the checkbox set has; a required one, which rejects the blank, and a readonly one, which is never saved, have none. The new `OptionPreface.RemovesValue` tells a renderer when to say so for a select or a checkbox set, and shadcn takes the note from the new `Labels.FormValueRemovedOnSave`.
- **A hidden or catch-all `database/sql` type such as `sql.NullInt64` can be saved.** It rendered as a Go struct (`{42 true}`), which nothing could read back, so every save of the form failed. Both renderers now show the value it holds (a time in RFC 3339, a null as nothing), and the `html` parser reads it back with the type's `Scan`, as text, as bytes for a JSON column whose `Scan` takes only those, or as a time; an unchanged value is kept as it is, so a valid empty string stays valid and a time keeps its zone. A number follows the rules of a number field: it must be finite, at most 327 characters long (the longest float64 written out) and within `form:"min=…,max=…"`. Text that does not scan says what to enter ("not a whole number", "not true or false", an RFC 3339 example) instead of quoting the driver, and the clear control empties the value with `Scan(nil)`. Only a type a driver reads and writes this way is shown so: one with its own `MarshalText`, `UnmarshalText` or `String`, such as a `null.String` or a money type that shows major units but stores cents, keeps using those, and bytes an input cannot hold unchanged (invalid UTF-8, a NUL) are not shown at all, so such a field fails visibly instead of being changed by a save. The new `mx.DriverValueText` gives a custom renderer the same text.
- **The labels of a shadcn checkbox set name their boxes.** Each label pointed at an id no checkbox had, so the boxes had no accessible name and a click on an option's caption did nothing. Each box now has an id derived from the field and its value with `mx.KeyedIDValue`, valid also for a value with spaces.
- **A checkbox set's field label names its group.** In both renderers the label pointed with `for` at an id no element had, and the group of boxes had no accessible name. The label now has an id that the group's `aria-labelledby` names.
- **A blank required `*sql.NullString` no longer crashes the request.** The required check called `Value` through the nil pointer and panicked; `mx.IsNull` now reads a nil pointer as null first.
- **A field a decider renders as nothing is not written by a POST.** A decider that hides a field from a user by returning a nil `Render`, or a `Render` that returns nil, still had the field bound when a crafted POST added its `__present` sentinel and a value. The handler now asks `Render` with a render probe and leaves such a field alone, so a per-request decider can hide a field without also clearing its `Parse`; every decider in a chain is asked, nested hiding wrappers included. The probe holds no errors, as a GET's render, and `mx.IsRenderProbe` lets a `Render` answer it without building markup, as the built-in deciders do, so binding a POST costs no markup. A `form:"repeatable"` field is hidden the same way, by a nil `Render` for its path: its rows are then neither rendered nor rebuilt, and a forged row command does nothing.
- **A required enum whose zero is an option saves it.** A required select could not save a constant whose value is the zero, such as `Low = iota` or an option `"0"`, from any list (`Enums`, `EnumStrings`, `NamedOptions`, `Options`, `form:"options=…"`); a blank choice is now told from the submitted text. A non-empty value that binds the zero of an enum without such a constant is validated, not taken as "no choice".
- **An enum with nothing chosen shows "(none)" or "Choose…".** An enum whose zero is none of its options, such as an `iota+1` enum or an `int64` key from a list, showed "(current value not available)" and a note that saving removes it on a new record; its zero now selects the list's own empty option or the leading "(none)" ("Choose…" when required; a readonly select prompts no choice). `mx.SelectPreface` decides it for a renderer: it takes the field's value and returns the option the select shows along with the preface.
- **A required file field that holds a file does not demand a new upload.** Its input rendered HTML `required`, so the browser blocked every save of the edit form until the user picked the file again, although a blank file input keeps the stored file.
- **An option list that fails while a POST is read shows no internal error.** A context option list (`form:"options=…"` with a provider) failing during the parse put its error text, a go-errs call stack included, next to the field; it now shows the `UserMessage` of an `mx.UserMessageError` it returned, such as an `mx.FormMessage`, or `mx.FormTexts.Error` unless `mx.RevealInternalServerErrors` is set, also in a `form:"sensitive"` field.
- **Rejected date text is not echoed back without a bound.** Date or time text longer than any input sends (64 bytes) is rejected without being bound into the re-render or quoted in the error, as a `database/sql` number's error does not quote long text, so one large POST cannot grow into a larger page.
- **A date on its `max` day passes in zones whose clocks skip midnight.** A date read in such a zone starts at 01:00, which the range check compared as later than the `max` day; a date input's bounds now compare dates only.
- **A value whose promoted methods panic no longer crashes the required check.** A struct embedding a nil pointer whose `IsNull` or `IsZero` is promoted panicked when the field was checked; it now counts as empty.
- **The shadcn clear checkbox is named in the caption's language, and the removal note is read out.** A translation that set only `Labels.FormClear` left the box's accessible name in English ("clear Token" next to "leeren"); `FormClearField` now follows the caption. The note that saving removes a select's value, or a checkbox set's members, is the control's `aria-describedby` in both renderers.
- **Form errors no longer carry a call stack.** A few parser errors (`cannot parse value into …`, unsupported kinds, an unsettable field or set) were go-errs values whose text includes the stack, and the form showed it; they are plain errors now.
- **Text, number and option fields guard the type's own methods.** An `UnmarshalText` that panics, as the promoted method of a nil embedded pointer does, failed the whole request; it is now a field error, and a `MarshalText` that panics renders no value instead of failing the page. A `form:"sensitive"` text, number, catch-all, select or checkbox-set field's parse error reads `not a valid value` instead of quoting the posted value through an option list, `UnmarshalText` or `strconv` error; only the `UserMessage` of an `mx.UserMessageError` in it, such as a number's range error ("must be at least …"), shows, without what it was wrapped or joined with.
- **A readonly nullable field no longer offers a clear control.** The parser ignores `__clear__` on readonly fields, so the checkbox did nothing; neither renderer shows it now.
- **A required reflected-form field no longer accepts a blank ID or date.** An empty submission stores the zero value of a `uuid.UUID`, any other fixed-size array ID, or a `time.Time`, and the required check now reads that zero value as missing. A hidden or text ID field tagged `form:"required"` rejects a blank instead of saving `uuid.Nil()`, and a required date rejects a blank instead of saving 0001-01-01. A zero ID also renders as no value, in both the `html` and the `shadcn` renderer: a select leads with "Choose…" or "(none)" instead of the "(current value not available)" placeholder, and an input stays empty instead of showing `00000000-0000-0000-0000-000000000000`.
- **Reflected selects and enum-sets no longer invent a value when the option list and the stored value disagree.** A required select with no current value leads with a disabled "Choose…" option, and an optional one with "(none)", so the browser does not submit the first real option. A stored value the list does not offer, including a sensitive one, uses that same generic placeholder. A context-dependent list that comes back empty still renders the form. An enum-set shows a note when stored members are absent from the list and does not keep those members on save; a submitted value outside the list is still rejected. A blank optional enum saves, and a decider `Validate` on that blank value still runs. A required select rejects an empty submission even when the zero value is not "empty" to reflection (a `[4]byte` id). Enum-set membership uses the same text form as the option list — `MarshalText`, otherwise `fmt.Sprint` — so a `Stringer` stays checked and a named string whose text form adds a prefix round-trips instead of growing that prefix on every save.

- PDF output intent subtypes escape spaces, delimiters, and other special
  bytes as PDF names, preserving custom extension values without malformed markup.
  The `OutputConditionIdentifier` and `Info` strings of an output intent are
  escaped too, so a parenthesis or backslash no longer ends the string early,
  and a protected document encrypts them like its other strings.

- **Every string of a protected PDF decrypts, not only the first of each
  object.** The engine, like upstream fpdf, kept one RC4 cipher per object
  number, so the second string of an object continued the first one's
  keystream, while a reader decrypts each string on its own: the `Title`,
  `Author` and other metadata after `Producer` came out as garbage, as did an
  embedded file stream after its `/ModDate`. Each string and stream now starts
  a new keystream from the object key.

- **A reflected form validates every element of an enum set.** For a
  `[]T` or `map[T]struct{}` field the validation chain only probed the slice
  or map, which has no `Validate`, so a tampered POST could bind any string
  as an element. Each element now runs through the chain of `T`, rejecting a
  value that is none of the enum's values like a single enum field does.
- `mx.DetectField` no longer takes a type whose `Enums` or `EnumStrings`
  method has parameters for an enum: the options could not be collected, so
  it rendered an empty select.
- CI runs `go-enum -validate` on every module, so committed go-enum methods
  can no longer fall out of date.

- `web.DefaultRenderPage` no longer panics when a page is marked `NoIndex`, and
  now marks drafts and scheduled pages `noindex, nofollow` too — previously
  only an explicit `NoIndex` was honored, so a draft served from a preview
  deployment could be indexed.

[Unreleased]: https://github.com/ungerik/go-mx/compare/v0.4.0...HEAD
[v0.4.0]: https://github.com/ungerik/go-mx/releases/tag/v0.4.0
[v0.3.1]: https://github.com/ungerik/go-mx/releases/tag/v0.3.1
[v0.3.0]: https://github.com/ungerik/go-mx/releases/tag/v0.3.0
[v0.1.0]: https://github.com/ungerik/go-mx/releases/tag/v0.1.0
