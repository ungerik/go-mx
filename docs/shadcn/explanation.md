---
title: Why shadcn ports Base UI and the vega style without a JS runtime
---

# Why `shadcn` ports Base UI and the `vega` style without a JS runtime

[shadcn/ui](https://ui.shadcn.com) ships React components backed by Base UI
(and previously Radix UI), paired since July 2026 with style sheets that expand
semantic `cn-*` hooks through a CLI. go-mx renders HTML on the server in Go
with no client framework, no bundler, and no registry CLI. This page explains
why the `shadcn` package tracks upstream's `vega` style and Base UI registry
as self-contained Tailwind v4 classes, how web-platform primitives and typed
`mx.Attrib` options replace React's props and runtime, and what trade-offs that
brings. For step-by-step tasks, see the [how-to guides](how-to.html); for exact
signatures and variants, see the
[package reference](https://github.com/ungerik/go-mx/blob/main/shadcn/README.md).

## The problem

Porting shadcn/ui to server-rendered Go runs into four structural mismatches
with upstream:

- **Two diverging upstream styles.** In July 2026 shadcn/ui froze the classic
  `new-york-v4` registry and moved active development to composable bases
  (`bases/base/ui/*.tsx`) plus named style sheets (`style-vega.css`,
  `style-nova.css`, …). Keeping older components on frozen `new-york-v4` while
  porting newer components (`Field`, `InputGroup`, `ButtonGroup`, `Item`,
  `Empty`, `Kbd`) from `vega` left one package with two subtly different
  visual languages — solid vs. tinted destructive buttons, `border` vs.
  `ring-1 ring-foreground/10` surfaces, and `accent` vs. `muted` hover states.
- **No `shadcn` CLI to expand `cn-*` tokens.** Upstream's Base UI components
  emit placeholder classes like `cn-card` or `cn-dialog-content` that the CLI
  rewrites at install time from `style-vega.css`. A Go library has no install-time
  AST transform: if a component emitted unresolved `cn-*` tokens, downstream
  Tailwind builds would ship broken styling.
- **No React runtime for overlays, state attributes, or portals.** Base UI and
  Radix mount/unmount dialogs and popovers in React portals, compute floating
  coordinates with Floating UI, and toggle `data-open` / `data-checked` /
  `data-active` attributes from JS. On a server-rendered page, closed overlays
  sit in the DOM from the first byte, and there is no runtime toggling library
  `data-*` attributes.
- **Additive options without breaking Go signatures.** Upstream React
  components add optional props freely (`<Card size="sm">`,
  `<Tabs orientation="vertical">`, `<ToggleGroup spacing={2}>`). Adding new
  positional parameters to existing Go functions breaks every caller.

Shipping a client framework to bridge these gaps would pull back the bundle,
hydration step, and client-side state bugs go-mx exists to avoid (see
[Why go-mx?](../why-go-mx.html)).

## The approach

Every upstream mechanism maps to either compile-time Go code or a built-in
browser feature:

```
upstream (React + Base UI + CLI)       go-mx/shadcn (Go + Web Platform)
--------------------------------       -----------------------------------------
bases/base/ui + style-vega.css    -->  static, self-contained Tailwind v4 class
  (cn-* tokens expanded by CLI)          strings in Go (zero cn-* emitted)
Radix / Base UI modal portals     -->  native <dialog> + ::backdrop + open:grid
Floating UI / Popover portals     -->  Popover API (popover="auto") + CSS Anchor
                                         Positioning + [&:popover-open]:flex
data-checked / data-active /      -->  native checked: / aria-selected: /
  data-open / data-pressed               aria-pressed: / group-open: selectors
React optional props (size,       -->  typed mx.Attrib values in variadic args
  orientation, variant, spacing)         (CardSizeSM, TabsVertical, …)
asChild / render prop             -->  buttonOrLink (<button> or <a href>)
Sonner client toast() only        -->  Toaster + declarative Toast* components
                                         (HTMX OOB swaps, hx-* opt-out on close)
Math.random() inline style width  -->  deterministic CSS variable class
  (SidebarMenuSkeleton)                  ([--skeleton-width:70%], CSP-safe)
```

**One living visual baseline (`vega`).** Every component's class string is
reconstructed in Go from `bases/base/ui/*.tsx` plus `style-vega.css` with all
`cn-*` tokens resolved at port time and verified by tests
(`TestNoLibraryOnlySelectorsOrCNTokens`). Pre- and post-July-2026 components
share one consistent look, and Tailwind v4 compiles everything from plain
utility strings with no extra style sheet beyond your theme tokens.

**Display-gating closed overlays so the browser hides them.** Because closed
`<dialog>` and `[popover]` elements stay in the DOM on a server-rendered page,
the browser hides them via user-agent rules (`dialog:not([open]) { display: none }`
and `[popover]:not(:popover-open) { display: none }`). In CSS, **any**
unconditional author-origin `display` utility — even inside `@layer utilities`
— overrides a non-`!important` user-agent rule and leaks closed overlays onto
the page. That is why modal dialogs use `open:grid` / `open:flex` and floating
panels use `[&:popover-open]:flex` (`PopoverContent`) and
`[&:popover-open]:inline-flex` (`TooltipContent`) rather than bare `flex` or
`inline-flex`.

**Typed `mx.Attrib` values for optional axes.** Because every constructor
accepts variadic `attribsChildren ...any`, optional axes (`AvatarSize`,
`CardSize`, `SwitchSize`, `TabsOrientation`, `TabsListVariant`,
`ToggleGroupOrientation`, `ToggleGroupSpacing(n)`) implement `mx.Attrib` and
ride directly in the variadic arguments:

```go
shadcn.Card(shadcn.CardSizeSM, /* … */)
shadcn.Tabs("settings", shadcn.TabsVertical,
    shadcn.TabsList(shadcn.TabsListLine, /* … */),
)
shadcn.ToggleGroup(shadcn.ToggleGroupSingle, shadcn.ToggleOutline, "", "align",
    shadcn.ToggleGroupVertical, shadcn.ToggleGroupSpacing(2),
    /* … */
)
```

Existing call sites keep working without signature changes, callers get
compile-time typing and `go-enum` validation, repeated options follow
`StyleSlot`'s last-wins deduplication, and invalid values defer a clear error
to `Render` instead of silently emitting broken attributes.

**HTML attributes over `asChild` / `render` props.** Where upstream uses a
`render` or `asChild` prop to switch an interactive button into a link
(`SidebarMenuButton`, `SidebarGroupAction`, `SidebarMenuAction`, `ToastAction`),
`shadcn` inspects the attributes: pass `html.HRef("/path")` and the component
renders an `<a>` without `type="button"`; omit `href` and it renders a
`<button type="button">`.

**Declarative toasts alongside imperative `Toaster`.** Client-side `toast(...)`
fits click handlers, while server-driven apps push notifications as HTML
fragments over HTMX out-of-band swaps or Server-Sent Events. The Base UI
`Toast` family (`ToastViewport`, `Toast`, `ToastContent`, `ToastIcon`,
`ToastTitle`, `ToastDescription`, `ToastAction`, `ToastClose`) renders plain
HTML with a one-line client dismiss on `ToastClose` that automatically opts
out when you pass any `hx-*` attribute (`hasHX`), letting the server own
dismissal when needed.

**Deterministic, CSP-friendly defaults.** Where upstream calls `Math.random()`
to set an inline `style` width on `SidebarMenuSkeleton`, go-mx defaults to the
Tailwind arbitrary-property class `[--skeleton-width:70%]`. Output is
deterministic for tests and caches, and works without `'unsafe-inline'` styles
unless a caller explicitly passes `html.Style`.

## Trade-offs

- **One curated style (`vega`), no runtime style switcher.** Upstream offers
  several named styles (`vega`, `nova`, `maia`, `lyra`, `mira`, `luma`,
  `rhea`, `sera`). Supporting all of them would multiply every component's
  class strings and complicate `twmerge`. Callers who want a different look
  override specific utilities via `html.Class` / `Cn` or adjust `theme.css`
  tokens.
- **Modern browser features with graceful degradation.** CSS Anchor Positioning
  (floating placement) and `appearance: base-select` (`Select`) are progressive
  enhancements: browsers that do not implement them yet still open, close, and
  submit the controls natively, with simpler placement or native select chrome.
- **No exit animations on unmounted DOM nodes.** Native `<details>` snaps open
  and closed, and removing a declarative `Toast` removes it immediately without
  a JS lifecycle hook (modals use `@starting-style` + `transition-behavior:
  allow-discrete` for entry/exit).
- **Tailwind `@source` must scan the Go module cache.** Because utility strings
  live in Go source inside your module cache, production Tailwind v4 CLI builds
  need an `@source` directive pointing at `go list -f '{{.Dir}}'
  unger.software/go-mx/shadcn` (see the
  [production Tailwind guide](how-to.html#set-up-tailwind-v4-for-production)).
- **Shared inline scripts for the few gaps the platform lacks.** `Tabs`,
  `ToggleGroup`, `Command`, `Resizable`, `Toaster`, `Sidebar`, `Calendar`,
  `Combobox`, `CodeBlock`, `Drawer` drag-to-close, and menu keyboard navigation
  still emit small guarded `<script>` blocks. Consolidating them into a single
  nonce-aware script for strict CSP is tracked in `TODOS.md`.

## Alternatives considered

- **Stay pinned to frozen `new-york-v4`.** Avoids visual churn for existing
  apps, but forces every newly ported upstream component (`Field`, `InputGroup`,
  `ButtonGroup`, `Item`, `Empty`, `Toast`) to either clash visually with older
  components or be hand-downgraded away from upstream's living registry.
- **Ship `style-vega.css` and emit `cn-*` classes directly.** Keeps Go strings
  shorter, but breaks caller class overrides via `Cn`/`twmerge` (which resolves
  conflicts between standard Tailwind utilities, not opaque `cn-*` aliases) and
  forces every downstream app to import an extra stylesheet that must stay in
  sync with the Go package version.
- **Add an `Options` struct parameter to every component.** Works for complex
  widgets (`CalendarWith`, `Combobox`), but adds boilerplate to simple
  components (`Card`, `Avatar`, `Switch`, `Tabs`) and breaks existing callers
  when new optional axes appear upstream. Typed `mx.Attrib` options keep the
  zero-boilerplate call style intact.
- **Wrap React / Base UI in client-side islands.** Preserves 100% of upstream's
  JS behavior, including spring animations and swipe-to-dismiss toasts, at the
  cost of a Node/JS bundle, hydration mismatch bugs, and a second template
  layer.

## Related

- [Tutorial: build your first shadcn page](tutorial.html)
- [How-to guides](how-to.html) — declarative toasts, typed option attributes,
  upgrading from `new-york-v4` to `vega`, production Tailwind v4 setup
- [Package reference (`shadcn/README.md`)](https://github.com/ungerik/go-mx/blob/main/shadcn/README.md)
- [Why Magic UI animates with CSS alone](magicui/explanation.html)
- [Why go-mx?](../why-go-mx.html)
