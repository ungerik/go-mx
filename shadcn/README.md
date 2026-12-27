# shadcn

[![Go Reference](https://pkg.go.dev/badge/unger.software/go-mx/shadcn.svg)](https://pkg.go.dev/unger.software/go-mx/shadcn)

> [!IMPORTANT]
> **New import path: `unger.software/go-mx/shadcn`**.
> Earlier commits are `github.com/ungerik/go-mx/shadcn`. The code stays in this GitHub repository;
> replace the old path in your imports and `go.mod`.

A Go port of [shadcn/ui](https://ui.shadcn.com), built on the go-mx `html`
primitives. It contains every component of the shadcn/ui registry, the thin
`cn` class-merging helper, and faithful Go ports of the three npm packages
shadcn/ui's class handling depends on — each in its own subpackage:

- [`clsx`](clsx/) — flattens class-value arguments into one class string
- [`twmerge`](twmerge/) — resolves Tailwind utility-class conflicts
- [`cva`](cva/) — class-variance-authority, the variant builder

[`magicui`](magicui/README.md) builds on it: a port of
[Magic UI](https://magicui.design), the animated components and effects that
use shadcn/ui's tokens.

shadcn/ui ships React components. go-mx renders HTML on the server with no
client runtime, so this is a *port*, not a wrapper: the markup and Tailwind
classes are reproduced in Go, and behavior that React delegates to libraries is
re-expressed with web-platform primitives.

> **New here?** Walk through the
> [tutorial](https://ungerik.github.io/go-mx/shadcn/tutorial.html) and the
> [how-to guides](https://ungerik.github.io/go-mx/shadcn/how-to.html), and browse
> every component live next to its source in the
> [gallery](https://ungerik.github.io/go-mx/shadcn/gallery/). This README is the
> component reference and the design rationale.

Every component of the registry is ported, but not every upstream feature:
[What is not ported from upstream, and why](#what-is-not-ported-from-upstream-and-why)
lists the gaps in one place.

## `Cn` — the class-merging helper

shadcn's `cn` helper is `clsx` piped through `tailwind-merge`. `Cn` is the Go
equivalent — a one-line composition: it flattens its arguments with
[`clsx.Join`](clsx/) and resolves Tailwind conflicts with
[`twmerge.Merge`](twmerge/) so a later class overrides an earlier one:

```go
shadcn.Cn("px-2 py-1", "p-4")        // "p-4"
shadcn.Cn("text-sm", "text-lg")      // "text-lg"
```

`clsx.Join` accepts strings, `[]string`, nested `[]any` and `map[string]bool`
conditional classes; see its doc comment for the contract. `twmerge.Merge` is a
faithful port of `tailwind-merge` v3.7.0 (Tailwind CSS v4) — the merge
algorithm and full config live in the [`twmerge`](twmerge/) subpackage
(`merge.go`, `classmap.go`, `validators.go`, `parse.go`, `defaultconfig.go`).
Like tailwind-merge, `Merge` caches its results by class list (`lrucache.go`,
about the 500 most recent), so merging a class list again is a map lookup.

## `cva` — the variant builder

shadcn/ui declares each component's style variants with
[class-variance-authority](https://cva.style) (`cva`): a base class plus a
table of variants, compound variants and defaults. The [`cva`](cva/)
subpackage is a faithful Go port of cva v0.7.1, plus `Config.Composes` and
`DefineConfig` from cva v1.0.0-beta.12.

```go
buttonVariants := cva.New(cva.Config{
	Base:            "inline-flex ...",
	Variants:        map[string]map[string]string{"variant": {/* ... */}},
	DefaultVariants: map[string]string{"variant": "default"},
})
buttonVariants(map[string]string{"variant": "destructive"})
```

Like the npm package, `cva` only concatenates classes — compose it with `Cn`
to resolve Tailwind conflicts, just as shadcn/ui composes `cva` with `cn`, or
wire a merging concatenator in once with `cva.DefineConfig`. Thirteen
components (`Button`, `Alert`, `Badge`, `Toggle`, `Field`, `Empty`, `Item`,
`ButtonGroup`, `InputGroup`, `Bubble`, `Marker`, `Attachment`, and `CodeBlock`)
declare their variants this way.

## Component model — how a React component maps to Go

| shadcn/ui (React)            | this package (Go)                        |
|------------------------------|------------------------------------------|
| `<Alert variant="..." />`    | `Alert(variant, attribsChildren...)`     |
| `className` prop             | `html.Class("...")` in the variadic args |
| `cn(variants(), className)`  | the shared `StyleSlot` helper            |
| `data-slot="..."`            | always emitted by the component          |
| children / `...props`        | the rest of the variadic `...any`        |

Every component function takes go-mx's variadic `...any` of mixed attributes
and children, with primary typed variants as leading parameters and optional
axes (such as `CardSizeSM`, `AvatarSizeLG`, `SwitchSizeSM`, `TabsVertical`,
`TabsListLine`, `ToggleGroupVertical`, `ToggleGroupSpacing(n)`) passed as
typed `mx.Attrib` values in the variadic args. A caller supplies extra classes
the normal go-mx way, by passing `html.Class("...")`.

**Why `StyleSlot` exists.** go-mx's `CheckedWriter` rejects two attributes with
the same name on one element. A component carries base classes *and* may
receive a caller `class`, so it must merge them into a single `class` itself.
`StyleSlot` (in `component.go`) does that: it pulls every caller `class` value,
merges `Cn(baseClasses, callerClasses...)` so caller classes win conflicts,
guarantees one `data-slot`, deduplicates any other repeated attribute
(last wins), and rebuilds the element's attribute list. It is exported so
add-on packages such as [`magicui`](magicui/README.md) build their
components the same way.

Conditional classes: go-mx attributes have no `clsx`-style object form. Compute
them with `Cn(...)` yourself and pass the result as `html.Class(...)`.

### Typed option attributes (`mx.Attrib`)

Optional layout and size axes added alongside existing constructors are typed
`mx.Attrib` values passed directly in `attribsChildren ...any`, so existing
call sites keep their signatures unchanged:

| Option | Target component | HTML attribute | Values | Default |
|---|---|---|---|---|
| `AvatarSize` | `Avatar` | `data-size` | `AvatarSizeDefault` (`"default"`), `AvatarSizeSM` (`"sm"`), `AvatarSizeLG` (`"lg"`) | `AvatarSizeDefault` |
| `CardSize` | `Card` | `data-size` | `CardSizeDefault` (`"default"`), `CardSizeSM` (`"sm"`) | `CardSizeDefault` |
| `SwitchSize` | `Switch` | `data-size` | `SwitchSizeDefault` (`"default"`), `SwitchSizeSM` (`"sm"`) | `SwitchSizeDefault` |
| `TabsOrientation` | `Tabs` | `data-orientation` | `TabsHorizontal` (`"horizontal"`), `TabsVertical` (`"vertical"`) | `TabsHorizontal` |
| `TabsListVariant` | `TabsList` | `data-variant` | `TabsListDefault` (`"default"`), `TabsListLine` (`"line"`) | `TabsListDefault` |
| `ToggleGroupOrientation` | `ToggleGroup` | `data-orientation` | `ToggleGroupHorizontal` (`"horizontal"`), `ToggleGroupVertical` (`"vertical"`) | `ToggleGroupHorizontal` |
| `ToggleGroupSpacing(n int)` | `ToggleGroup` | `data-spacing` | Any `n >= 0` (positive values also merge `--gap: n` into `style`) | `0` (`[--gap:0]`) |

All six enum option types validate in `AttribValue` and return a render-time
error for an invalid value (such as `CardSize("xl")`); `ToggleGroupSpacing`
defers a render error via `mx.ErrAttribf` when `n < 0`. Repeated option
attributes follow `StyleSlot`'s last-wins deduplication.

### Binding labels to controls

A `<label>` is tied to its control by matching the label's `for` to the
control's `id`. These shortcuts bake in that one attribute, so the pairing reads
as the two ids lining up — the same `<Element><Attribute>` convention the `html`
package uses for `LabelFor` / `InputID`:

```go
shadcn.LabelFor("email", "Email"),
shadcn.InputID("email", html.Type("email")),
```

| Shortcut               | Shortcut for                  |
|------------------------|-------------------------------|
| `LabelFor(id, …)`      | `Label(html.For(id), …)`      |
| `FieldLabelFor(id, …)` | `FieldLabel(html.For(id), …)` |
| `InputID(id, …)`       | `Input(html.ID(id), …)`       |
| `TextareaID(id, …)`    | `Textarea(html.ID(id), …)`    |
| `CheckboxID(id, …)`    | `Checkbox(html.ID(id), …)`    |
| `SwitchID(id, …)`      | `Switch(html.ID(id), …)`      |

## What is not ported from upstream, and why

Three reasons recur. **React plumbing** (props that pass behavior around a
component tree, context providers, portals) has nothing to attach to in HTML
rendered on the server. **Behavior that upstream gets from a JavaScript
library** (Radix, cmdk, Vaul, Sonner, Embla) is re-expressed with web-platform
primitives where the platform has one, and with a small inline script where
it does not; behavior that would need substantially more script than that is
left out. **Browser support** decides the rest: a few ports rely on CSS that
not every browser ships yet and degrade where it is missing.

### React and primitive-library API

| Upstream | Here | Why |
|----------|------|-----|
| `asChild` / `render` (Radix Slot, Base UI render prop) | pass attributes and children to the element the function renders; for a button look on a link, `html.Class(ButtonClasses(…))` | Go functions render the element directly; there is no child component to merge props into |
| controlled state and callbacks: `open`/`onOpenChange`, `value`/`onValueChange`, `checked`/`onCheckedChange`, `onSelect` | the initial state as a parameter or attribute; changes reach the page as native DOM events (`input`, `change`, `toggle`, `close`, `click`) and reach the server as form submissions or htmx requests (`hx.*`) | there is no client component tree to call back into |
| `…Portal` parts (Dialog, AlertDialog, Sheet, Drawer, Popover, Tooltip, …) | none | a modal `<dialog>` and a popover render in the browser's top layer, above everything, without being moved in the DOM |
| `…Overlay` parts (Dialog, AlertDialog, Sheet, Drawer) | none | the overlay is the `::backdrop` pseudo-element, styled through the content's `backdrop:` classes |
| `SelectTrigger`, `SelectValue`, `SelectContent`, `SelectItem`, `SelectScrollUpButton`, `SelectScrollDownButton` | `Select`, `SelectGroup`, `SelectOption` | `Select` is a real `<select>`; these parts are Radix's reconstruction of one |
| `ScrollBar` | none | the scrollbar of `ScrollArea` is a pseudo-element, not an element |
| `TooltipProvider`, the tooltip arrow | none | the provider shares delay settings through React context, which has no counterpart; the arrow is not ported |
| `FormField`, `FormItem`, `FormControl`, `FormLabel`, `FormDescription`, `FormMessage` (react-hook-form with zod) | `Form` is a native `<form>`; fields use the [Field system](#post-restructure-components-july-2026) (`FieldError` for per-field errors, `shadcn.FormMessage` for form-level error banners); validation runs on the server through `mx.ReflectFormHandler` and `shadcn.FieldDecider` | react-hook-form keeps form state in the browser; here the server renders it |
| `DatePicker`, `DataTable` as components | [gallery](https://ungerik.github.io/go-mx/shadcn/gallery/) recipes | upstream ships them as copy-paste recipes too, not as components |
| Base UI's Combobox parts (`ComboboxInput`, `ComboboxChips`, `ComboboxClear`, …) | `Combobox(ComboboxOptions{…})`, one form field | upstream's parts style the Base UI Combobox runtime; here the Popover + Command recipe is the component, with the form value added |

### Behavior not reproduced

| Component | Not reproduced | Why |
|-----------|----------------|-----|
| Command | cmdk's fuzzy ranking: the filter matches substrings and the matches keep their order | ranking means a scoring function and reordering the list in the DOM; substring matching covers a command palette's short labels |
| Collapsible, Accordion | the open/close height animation | a native `<details>` snaps open and closed; CSS can animate it (`::details-content` with `interpolate-size: allow-keywords` and `transition-behavior: allow-discrete`), but this package does not emit that yet |
| Drawer | Vaul's snap points, momentum, background scaling, and drawers on the top, left or right edge | each is more drag physics in the drawer's script; `Sheet` covers the other edges |
| Toast (Sonner) | swipe to dismiss, stacking offsets, expanding the stack on hover | gesture and layout handling that would multiply the toaster's script |
| Carousel | Embla's autoplay, looping, vertical orientation and its `setApi` handle | CSS scroll snapping, which carries the carousel, has no looping; vertical orientation needs a new parameter, which waits for the decision on how components take variants (`TODOS.md`, "How do `shadcn` components take variants and state?") |
| NavigationMenu | the shared `NavigationMenuViewport` and the `NavigationMenuIndicator` arrow | each item's content is its own popover; a shared viewport that morphs between items needs measuring and animating in script |
| Sidebar | the `floating` and `inset` variants, and turning into a Sheet on mobile | not ported yet; the offcanvas and icon collapse and the full part set are |
| MessageScroller | the autoscrolling and pending-scroll states and anchored turns of upstream's primitive | the viewport follows the stream with `StickToBottom` instead |

### Depends on the browser

- **Popovers next to their trigger** (Tooltip, HoverCard, Popover, the menus,
  NavigationMenu) use CSS anchor positioning. Where it is missing (Firefox as
  of mid-2026) the popover still opens and dismisses, centered in the viewport;
  see [Anchor positioning](#anchor-positioning).
- **`Select`'s shadcn look** needs `appearance: base-select` (Chromium; see
  the `Select` entry under [Tier 3](#tier-3-components)). Other browsers show
  their native dropdown, which works the same.
- **Closing animations of the modal overlays** need the CSS `overlay`
  property, which keeps a closing `<dialog>` in the top layer until its
  transition ends (Chromium). Elsewhere the overlays animate in and close at
  once; see [Open and close animations](#open-and-close-animations).

### Styles and tooling

- **One look.** Every component follows upstream's `vega` style,
  reconstructed as self-contained Tailwind v4 utility strings from
  `bases/base/ui` + `style-vega.css` (superseding the earlier `new-york-v4`
  pin so pre- and post-July-2026 components share one look and one living
  upstream). The other named styles (`nova`, `maia`, `lyra`, `mira`, `luma`,
  `rhea`, `sera`) are not offered: each would be another full set of class
  strings per component. Caller classes still override anything through `Cn`.
- **No primitive library.** Upstream's Radix, Base UI and React Aria bases
  are irrelevant here: the behavior is native HTML plus the inline scripts.
- **No CLI or registry.** `shadcn add`, `components.json` and `eject` have no
  counterpart: import the Go package. `tw-animate-css` is not needed either;
  the animations use Tailwind's built-in transition utilities.
- **`cn` stays `clsx` plus `tailwind-merge`.** Upstream moved to its own `cn`
  package in September 2026; `Cn` keeps porting tailwind-merge (see
  `TODOS.md` in this directory, "Upstream sync").

### Port-wide limitation

The interactive components emit inline `<script>` elements and `on…`
handlers, so a page with a strict Content-Security-Policy (no
`'unsafe-inline'`) cannot use them yet. Moving the behavior behind `data-*`
attributes and one nonce-carrying script is an open v1.0 decision in the
root `TODOS.md` ("How do `shadcn` and `logview` support a strict
Content-Security-Policy?").

## Localization — built-in labels

A handful of components render user-visible strings the caller never passes:
landmark `aria-label`s, icon-only button labels (close, pagination, carousel,
calendar navigation, sidebar toggle, code copy, message scroller), `Combobox`
search/empty text, and reflected-form UI copy (clear checkboxes, placeholders,
availability notices, stored-file and sensitive-field hints, and date/time
format hints and validation errors). All 52 strings live in the `Labels` struct
and are resolved **from the render context**, not baked into the element at
construction time, so one process can serve several languages concurrently:

```go
func withLabels(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        labels := shadcn.DefaultLabels
        if lang(r) == "de" {
            labels = germanLabels
        }
        next.ServeHTTP(w, r.WithContext(shadcn.ContextWithLabels(r.Context(), labels)))
    })
}
```

No call site changes: every component rendered with that context picks the
strings up. `DefaultLabels` holds the upstream English strings and is used when
the context carries none; assign to it to change them program-wide.

Fields may be left empty: each one falls back to the corresponding
`DefaultLabels` field and then to the package's built-in English, so a partial
translation renders a default for the strings it does not cover instead of
dropping the label — an empty `aria-label` would take the accessible name away
entirely. `FormClearField` is the one exception: left empty in a struct that
sets `FormClear`, it is that caption followed by the field label, so the box's
accessible name keeps the caption's language. Translate the whole struct to
avoid mixed-language output.

The second step matters because `DefaultLabels` is itself assignable: without a
frozen English last resort, assigning it a struct that sets only some fields
would make every other field fall back to its own empty value. Assign
`DefaultLabels` during initialization, before the first render — it is a plain
package variable read by every render, like `mx.AsComponent`.

| `Labels` field                                  | Rendered by                            |
|-------------------------------------------------|----------------------------------------|
| `BreadcrumbNav`                                 | `Breadcrumb` `aria-label`              |
| `BreadcrumbEllipsis`                            | `BreadcrumbEllipsis` sr-only text      |
| `CalendarPrevious` / `CalendarNext`             | `Calendar` month button `aria-label`s  |
| `CalendarMonth` / `CalendarYear`                | `Calendar` caption dropdown labels     |
| `CalendarToday` / `CalendarSelected`            | day names, %s = the day's `DayLabel`   |
| `CarouselPrevious` / `CarouselNext`             | carousel button `aria-label`s          |
| `CodeBlockCopy` / `CodeBlockCopied`             | `CodeBlockCopyButton` label, announced |
| `DialogClose`                                   | `DialogContent`, `SheetContent` & `ToastClose` |
| `MessageScrollerButton`                         | `MessageScrollerButton` sr-only text   |
| `MessageScrollerStartButton`                    | the scroll-to-start button's text      |
| `NavigationMenuNav`                             | `NavigationMenu` `aria-label`          |
| `PaginationNav`                                 | `Pagination` `aria-label`              |
| `PaginationPrevious` / `PaginationNext`         | pagination link captions               |
| `PaginationPreviousPage` / `PaginationNextPage` | pagination link `aria-label`s          |
| `PaginationEllipsis`                            | `PaginationEllipsis` sr-only text      |
| `SidebarTrigger`                                | `SidebarTrigger` & `SidebarRail` label |
| `Spinner`                                       | `Spinner` `aria-label`                 |
| `FormClear`                                     | reflected-form clear checkbox caption  |
| `FormPickDate`                                  | empty `widget=datepicker` placeholder  |
| `ComboboxSearch` / `ComboboxEmpty`              | `Combobox` search placeholder, no match |
| `FormUploadProgress`                            | reflected file upload progress bar     |
| `FormTextNUL` / `FormTextInvalidUTF8` / `FormTextLineBreak` | note under unshowable stored text |
| `FormClearField`                                | clear box aria-label, %s = field       |
| `FormValueNotAvailable`                         | reflected select out-of-list option    |
| `FormValueRemovedOnSave`                        | note where saving clears that value    |
| `FormChooseOption`                              | required select with no current value, `Combobox` placeholder |
| `FormNoSelection`                               | optional select empty option           |
| `FormValuesNotAvailable`                        | enum-set members hidden by the list    |
| `FormValuesNotAvailableReadonly`                | that note on a readonly set            |
| `FormExpectedFormat`                            | date/time text-fallback format hint    |
| `FormInvalidFormat`                             | the hint when stored text is invalid   |
| `FormStoredFile` / `FormStoredFileUnnamed`      | stored file note (`%s` = filename)     |
| `FormKeepStoredFile`                            | note that empty input keeps stored file |
| `FormKeepStoredValue`                           | note under `form:"sensitive"` inputs   |
| `FormDateFormat` / `FormDateTimeFormat` / `FormTimeFormat` | displayed format strings for date/time fallbacks and errors |
| `FormDateTimeNotInFormat`                       | date/time format error (`%s` = format) |
| `FormDateTimeTooEarly` / `FormDateTimeTooLate`  | date/time min/max bound errors (`%s` = bound) |
| `FormDateTimeOutsideRange`                      | wrap-around time range error (`%s`, `%s` = min, max) |

A caller-supplied `aria-label` still wins over the context label for a single
call site — the components only fall back to `Labels` when the caller passed
none. The text labels (the close button, the pagination captions, the ellipsis
texts) come from `Labels` only.

`Calendar`'s weekday and month names are the exception (its month buttons do
take their `aria-label`s from `Labels`): they need locale data that Go's `time`
package does not have, so they stay on the explicit
`CalendarWith(CalendarOptions{…}, …)` hooks rather than on `Labels` — the same
"ship the hooks, not the translations" rule, just with a per-instance carrier
because a calendar's week start is a rendering decision, not an ambient string.

The texts the reflected-form handler renders itself — the submit caption, the
generic form error, the retype notice after a row command, and a repeatable
field's row buttons and readonly "None" — belong to the core package, so a
translated form also installs `mx.ContextWithFormTexts` with an `mx.FormTexts`
in the same middleware (or assigns `mx.DefaultFormTexts` program-wide). A
field's core validation messages, such as "required", stay English.

Set `html.Document.Lang` to the matching BCP 47 tag so the page also declares
its language (WCAG 3.1.1).

## Button

`Button(variant ButtonVariant, size ButtonSize, attribsChildren ...any)`. Pass
`""` for either to get the default. It renders `<button data-slot="button"
data-variant data-size class>` and defaults to `type="button"` (a server-
rendered `<button>` would otherwise submit an enclosing form); pass `html.Type`
to override.

| Variant       | Size                                      |
|---------------|-------------------------------------------|
| `ButtonDefault`     | `SizeDefault`, `SizeXS`, `SizeSM`    |
| `ButtonDestructive` | `SizeLG`, `SizeIcon`                 |
| `ButtonOutline`     | `SizeIconXS`, `SizeIconSM`           |
| `ButtonSecondary`   | `SizeIconLG`                         |
| `ButtonGhost`, `ButtonLink` |                              |

`ButtonClasses(variant, size)` returns just the merged class string (the
equivalent of shadcn's exported `buttonVariants`) — use it to give the button
look to a non-button element such as an `AlertDialogTrigger`.

## Alert

`Alert(variant AlertVariant, attribsChildren ...any)` with `AlertTitle`,
`AlertDescription`, and `AlertAction`. Variants: `AlertDefault`,
`AlertDestructive`. `Alert` adds `role="alert"` unless the caller supplies a
role. Placing an `AlertAction` inside an `Alert` pins it to the top-right
corner and automatically reserves right padding (`pr-18`) so the title and
description do not overlap it.

```go
shadcn.Alert(shadcn.AlertDefault,
    shadcn.AlertTitle("Heads up!"),
    shadcn.AlertDescription("You can add components to your app."),
)
```

## AlertDialog: native `<dialog>` instead of Radix

shadcn's Alert Dialog is built on Radix UI, which supplies the modal behavior
(top layer, backdrop, focus trap, Escape-to-close) in the browser via React.
That has no equivalent in server-rendered Go HTML, so this port replaces Radix
with the **native HTML `<dialog>` element**, which the browser provides for
free — no JavaScript framework, no client runtime.

What this means concretely:

- **`AlertDialogPortal` and `AlertDialogOverlay` are not ported.** A modal
  `<dialog>` already renders in the browser's top layer, and its backdrop is
  the `::backdrop` pseudo-element. The overlay's frosted backdrop
  (`bg-black/10 supports-backdrop-filter:backdrop-blur-xs` in `vega`) is
  reproduced with Tailwind v4 `backdrop:` variants on the `<dialog>`.
- **Opening.** `AlertDialogTrigger(dialogID, ...)` renders a button whose
  `onclick` calls `document.getElementById(dialogID).showModal()`.
- **Closing.** `AlertDialogContent` wraps its children in a
  `<form method="dialog">`. Any submit button inside it closes the dialog.
  `AlertDialogAction` and `AlertDialogCancel` are such buttons; they also set
  `dialog.returnValue` (default `"confirm"` / `"cancel"`) so the caller can
  tell which was used.
- **Dropped classes.** shadcn's content `class` includes library-only pieces:
  `fixed top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2` (replaced by
  `m-auto` — see below), `z-50` (the top layer is above everything), and
  `data-open:`/`data-closed:` animation hooks (originally Radix
  `data-[state=open|closed]:animate-*`; a native `<dialog>` has no such
  attribute). These are dropped; the box, sizing and layout classes are
  kept, the backdrop keeps its `backdrop:bg-black/10` color (with backdrop
  blur where supported) and fades through its opacity, and the animations
  become CSS transitions (see below).
- **Centering (`m-auto`).** A native modal `<dialog>` is centered in the top
  layer by the user agent's `margin: auto`. Tailwind v4 Preflight (which this
  package requires) resets every element's margin to `0`, defeating that and
  pinning the open dialog to the top-left — so the content keeps an explicit
  `m-auto` to restore the centering.
- **Display (`open:grid`, not `grid`).** shadcn mounts the content only while
  open; a native `<dialog>` is always in the DOM and stays hidden via the UA
  rule `dialog:not([open]){display:none}`. An unconditional `grid` is an
  author-origin style that overrides that rule and leaks the closed dialog onto
  the page, so the display utility is scoped to `open:` (the `[open]` attribute
  `showModal()` sets).

`AlertDialogTrigger` renders a `<button>`, so pass it content and styling, not
a nested `Button` (a `<button>` inside a `<button>` is invalid HTML). Use
`html.Class(shadcn.ButtonClasses(...))` for the button look:

```go
shadcn.AlertDialog(
    shadcn.AlertDialogTrigger("confirm-remove",
        html.Class(shadcn.ButtonClasses(shadcn.ButtonDestructive, shadcn.SizeDefault)),
        "Remove"),
    shadcn.AlertDialogContent("confirm-remove",
        shadcn.AlertDialogHeader(
            shadcn.AlertDialogTitle("Remove this item?"),
            shadcn.AlertDialogDescription(
                "It will be moved to the archive and can be restored later."),
        ),
        shadcn.AlertDialogFooter(
            shadcn.AlertDialogCancel("Cancel"),
            shadcn.AlertDialogAction("Continue"),
        ),
    ),
)
```

`AlertDialogTrigger` and `AlertDialogContent` are linked by the `dialogID`
string, not by DOM nesting. The `AlertDialog` wrapper is purely structural;
`AlertDialogMedia` frames an optional icon or illustration inside the header.

### `dialogID` is not sanitized

`dialogID` is interpolated into an `onclick` handler and an `id` attribute.
`AlertDialogTrigger` and `AlertDialogContent` call `validateID`, which by
default (`shadcn.PanicOnInvalidID = true`) **panics** unless the id is a
non-empty string of letters, digits, `-`, and `_` (setting
`shadcn.PanicOnInvalidID = false` turns it into a deferred render error
instead). Pass a constant, developer-chosen id — never user input.

### Open and close animations

Upstream animates its overlays with keyframes or transitions on library
state attributes (Base UI `data-open:`/`data-closed:`, originally Radix
`data-state="open"`/`"closed"`). A native `<dialog>` has no such attribute, so
`AlertDialog`, `Dialog`, `Sheet` and `Drawer` animate with CSS transitions
between the dialog's closed and `[open]` styles instead, with the same
movements and durations as upstream's `vega` style: the centered dialogs fade
and zoom (100ms), a `Sheet` slides in from its edge (200ms), a `Drawer`
slides up with Base UI's curve (450ms), and the backdrop fades.

- **Opening** transitions from the `starting:open:` classes (CSS
  `@starting-style`), which every current browser supports.
- **Closing** needs `display` and `overlay` in the transition with
  `transition-behavior: allow-discrete`, so the dialog stays visible and in the
  top layer until it has faded or slid out. Only browsers with the `overlay`
  property (Chromium) get that, through `supports-[overlay:auto]:transition-discrete`;
  elsewhere the dialog would leave the top layer at once and drop onto the
  page while fading, so it closes at once instead.
- `prefers-reduced-motion: reduce` turns the transitions off.
- **Overriding.** The transition is one unprefixed
  `transition-[opacity,scale,translate,display,overlay]` class, so a caller's
  `transition-none` or `transition-[…]` replaces it in every browser (and
  `backdrop:transition-none` the backdrop's). The backdrop color is
  `backdrop:bg-black/10` (plus `backdrop-blur-xs` where supported) in every
  state, so a caller's `backdrop:bg-*` class replaces it; the fade runs on
  the backdrop's opacity.
- A `Drawer` drag moves the drawer with an inline `translate` and turns the
  transitions off; on release both are cleared, so the classes slide the
  drawer back into place or, past the threshold, out as it closes.

### Accessible names and descriptions

Dialog, AlertDialog, Sheet and Drawer link the first matching title and
description in the element tree to the native dialog. They reuse static
ids or assign `<dialogID>-title` and `<dialogID>-description`. Explicit
ARIA labels and descriptions take precedence. For parts produced only at
render time or with dynamic ids, supply the ARIA references yourself.

### Known limitations

- `AlertDialogAction` only closes the dialog by default. For a server-side
  action, add `html.FormAction("/url")` plus `html.FormMethodPOST`, or attach
  `html.OnClick` for a client-side action.

## Tier 1 components

A set of structural and styled-markup components that port ~1:1 from
shadcn/ui. Each follows the model above — a leading typed variant where one
exists, then `attribsChildren ...any`, returning a single `data-slot`-tagged
element — with class strings reconstructed from upstream's `vega` style
(`bases/base/ui` + `style-vega.css`, originally transcribed from `new-york-v4`).

- **Separator** — `Separator(orientation, …)`. A `<div role="separator">`; a
  `data-orientation` drives the sizing, a vertical separator also gets
  `aria-orientation`. Pass `""` for the default horizontal orientation.
- **Skeleton** — `Skeleton(…)`. A pulsing placeholder `<div>`; give it
  sizing classes to match the content it stands in for.
- **Label** — `Label(…)`. A styled `<label>`; link it with `html.For(id)`.
- **Input** — `Input(…)`. A styled void `<input>`; set the type the normal
  way with `html.Type("…")`.
- **Textarea** — `Textarea(…)`. A styled `<textarea>`.
- **AspectRatio** — `AspectRatio(ratio, …)`. A `<div>` holding a CSS
  `aspect-ratio` — the native replacement for Radix's padding-bottom hack.
  `ratio` is width/height (e.g. `16.0/9.0`); `0` selects a square.
- **Badge** — `Badge(variant, …)`. A `<span>` plus variants
  (`BadgeDefault`, `BadgeSecondary`, `BadgeDestructive`, `BadgeOutline`,
  `BadgeGhost`, `BadgeLink`).
  `BadgeClasses(variant)` returns just the class string, mirroring
  `ButtonClasses`.
- **Card** — `Card` / `CardHeader` / `CardTitle` / `CardDescription` /
  `CardAction` / `CardContent` / `CardFooter`, all `<div>`s (pass
  `CardSizeSM` to `Card` for compact spacing).
- **Table** — `Table` / `TableHeader` / `TableBody` / `TableFooter` /
  `TableRow` / `TableHead` / `TableCell` / `TableCaption`. `Table` renders a
  `<table>` inside an overflow-scrolling `data-slot="table-container"` `<div>`;
  caller attributes land on the inner `<table>`.
- **Breadcrumb** — `Breadcrumb` / `BreadcrumbList` / `BreadcrumbItem` /
  `BreadcrumbLink` / `BreadcrumbPage` / `BreadcrumbSeparator` /
  `BreadcrumbEllipsis`. The separator and ellipsis default to inline lucide
  SVG icons; pass children to override them.
- **Avatar** — `Avatar` / `AvatarImage` / `AvatarFallback` / `AvatarBadge` /
  `AvatarGroup` / `AvatarGroupCount` (pass `AvatarSizeSM` or `AvatarSizeLG`
  for small/large avatars). `AvatarBadge` pins a status dot or small icon to
  the bottom-right corner scaled to the parent's `data-size`; `AvatarGroup`
  overlaps a row of avatars with background ring cutouts; `AvatarGroupCount`
  renders a `+N` overflow pill sized to match the group. See the note below.
- **Pagination** — `Pagination` / `PaginationContent` / `PaginationItem` /
  `PaginationLink(active, size, …)` / `PaginationPrevious` /
  `PaginationNext` / `PaginationEllipsis`. Links are styled with
  `ButtonClasses` — outline for the active page, ghost otherwise.

shadcn/ui draws icons from `lucide-react`. go-mx has no icon dependency, so the
few icons these components need by default (chevrons, ellipsis) are inlined as
SVG path data in `icons.go`.

### Avatar: revealing the fallback without JS

shadcn/ui's Avatar mounts either the image or the fallback based on a
JavaScript load check. This port renders both: `AvatarImage` is positioned
`absolute inset-0` so it overlays `AvatarFallback`, and it carries a default
`onerror` handler that hides the image when its `src` fails to load — revealing
the fallback beneath it. The `absolute inset-0` is a deliberate divergence from
shadcn's verbatim `aspect-square size-full`, the native replacement for Radix's
mount/unmount. Pass your own `onerror` attribute to override the default.

```go
shadcn.Avatar(
    shadcn.AvatarImage(html.Src("/avatar.png"), html.Alt("Jane Doe")),
    shadcn.AvatarFallback("JD"),
)
```

## Tier 2 components

Tier 2 covers interactive components whose behavior is carried by native form
controls and disclosure elements. Each follows the same model as Tier 1 — one
leading typed parameter where there is one, then `attribsChildren ...any`,
returning a single `data-slot`-tagged element — with `vega` Tailwind classes
reconstructed from upstream (`bases/base/ui` + `style-vega.css`), and
upstream's library state selectors (Base UI `data-*`, originally Radix
`data-[state=*]`) rewritten to native equivalents:

| Upstream selector (Base UI / Radix)                | Native rewrite                         |
|----------------------------------------------------|----------------------------------------|
| `data-checked:` / `data-[state=checked]:` (input)  | `checked:`                             |
| `data-[state=on]:` / `aria-pressed:` (button)      | `aria-pressed:`                        |
| `data-active:` / `data-[state=active]:` (button)   | `aria-selected:`                       |
| `data-open:` / `data-[state=open]:` (details)      | `group-open:` (with `group` on parent) |

- **Progress** — `Progress(value, …)` plus `ProgressTrack` /
  `ProgressIndicator(value, …)` / `ProgressLabel` / `ProgressValue`. Track +
  indicator with an inline `transform: translateX(-N%)`; the value is known
  server-side. Clamped to `[0, 100]` (`math.NaN()` clamps to `0`); sets
  `role="progressbar"` and `aria-valuemin/max/now` (all overridable). With no
  children (or a single direct `ProgressIndicator` child), `Progress` renders a
  compact single-element track. Passing other children such as `ProgressLabel`
  and `ProgressValue` switches to upstream's labeled flex-wrap layout and
  appends a `ProgressTrack(ProgressIndicator(value))` automatically — unless
  the rendered children already emit a `ProgressTrack` or `ProgressIndicator`
  (a bare `ProgressIndicator` alongside labels is wrapped in a `ProgressTrack`
  at render time).
- **Switch** — `Switch(…)`. A single styled void `<input type="checkbox"
  role="switch">` (pass `SwitchSizeSM` for the compact 24×14px switch); the
  thumb is drawn with a `before:` pseudo-element on the `appearance-none`
  input (the native equivalent of Radix's child `Thumb`).
- **Toggle** — `Toggle(variant, size, …)` plus `ToggleClasses(variant, size)`
  (the `toggleVariants` equivalent). Variants `ToggleDefault`, `ToggleOutline`;
  sizes `ToggleSizeDefault`, `ToggleSizeSM`, `ToggleSizeLG`. A `<button
  aria-pressed>`; a default inline `onclick` flips `aria-pressed` (see
  [HTMX integration (Tier 2)](#htmx-integration-tier-2) below).
- **RadioGroup** — `RadioGroup(name, …)` + `RadioGroupItem(name, value, …)`.
  Items are styled void `<input type="radio">`s with the dot drawn via
  `before:`. Roving focus and exclusive selection are native to radios with a
  shared `name`.
- **Checkbox** — `Checkbox(…)`. Styled void `<input type="checkbox">`; the
  check mark is a `background-image` data URL drawn when `:checked`.
  Indeterminate is a JavaScript-only DOM property — use
  `CheckboxIndeterminateScript(id)` to flip it after the page loads.
- **Collapsible** — `Collapsible` / `CollapsibleTrigger` / `CollapsibleContent`.
  Native `<details>`/`<summary>`; the root carries `group` so a caller chevron
  can rotate via `group-open:rotate-180`.
- **Accordion** — `Accordion` / `AccordionItem(groupName, …)` /
  `AccordionTrigger` / `AccordionContent`. Each item is a native `<details>`;
  **single mode** uses the same non-empty `groupName` for every item (the
  native `<details name="…">` exclusive group, one open at a time), **multiple
  mode** passes `""` (independent items). `AccordionTrigger` appends a default
  chevron-down icon that rotates `group-open:rotate-180`.
- **Tabs** — `Tabs(id, …)` / `TabsList(…)` / `TabsTrigger(tabsID, value,
  active, …)` / `TabsContent(tabsID, value, active, …)` (pass `TabsVertical`
  on `Tabs` for vertical layout — which also emits `aria-orientation="vertical"`
  on its direct `TabsList` at render time unless overridden — and `TabsListLine`
  on `TabsList` for the underline/sideline tab bar). Faithful
  `role="tablist"`/`role="tab"`/`role="tabpanel"` markup; one short inline
  script emitted once per `Tabs` instance (guarded with
  `if(!window.tabsSelect)`) defines `tabsSelect` (click-driven tab switching)
  and `tabsSelect.key` (wired via `onkeydown` on `TabsList`, overridable with
  a caller `onkeydown`). Keyboard navigation follows the WAI-ARIA APG tabs
  pattern with automatic activation: `ArrowRight`/`ArrowLeft` (reversed in
  RTL, or `ArrowDown`/`ArrowUp` when `TabsList` carries
  `aria-orientation="vertical"` or `TabsList`/`Tabs` carries
  `data-orientation="vertical"`) move focus across enabled visible triggers
  with wrapping, `Home`/`End` jump to the first/last enabled visible trigger,
  `disabled` (including `<fieldset disabled>`), `aria-disabled="true"`,
  `hidden`, and `inert` triggers are skipped, modified keys
  (`Ctrl`/`Alt`/`Meta`) and IME composition are ignored, roving `tabindex` is
  kept in sync, and moving focus clicks the trigger so both the default
  `tabsSelect` and caller `onclick` or `hx-*` handlers run.
  Pass `shadcn.TabsManualActivation` to `TabsList` to move focus with
  the arrows and activate with Enter or Space, as in Base UI.
- **ToggleGroup** — `ToggleGroup(groupType, variant, size, id, …)` +
  `ToggleGroupItem(groupID, value, variant, size, …)` (pass
  `ToggleGroupVertical` for vertical stacking and `ToggleGroupSpacing(n)` to
  separate items with a gap). `groupType` is `ToggleGroupSingle` or
  `ToggleGroupMultiple`. Items are styled with
  `ToggleClasses` plus join classes; one `toggleGroupClick` script reads the
  parent's `data-type` at click time to handle both modes. Tab enters the
  group once. Arrows, Home and End move focus without changing selection.
  Horizontal arrows follow text direction. Disabled items are skipped.
- **ScrollArea** — `ScrollArea(…)`. A single overflow `<div>` with CSS-styled
  scrollbars. shadcn's `ScrollBar` is intentionally **not exported** — in the
  native port the scrollbar is the `::-webkit-scrollbar` pseudo-element (plus
  Firefox's `scrollbar-width`/`scrollbar-color`), not an element, so a Go
  `ScrollBar` would have nothing to render. (Same precedent as
  `AlertDialogOverlay`.) Pass `StickToBottom` (or `StickToBottomThreshold(px)`)
  to follow content that grows after the page was delivered — a streamed chat
  transcript — while leaving a user who scrolled up where they are.
  `StickToBottomDefaultThresholdPx` is an upper bound, not the default itself:
  without an explicit threshold the effective value is `min(48px, 20% of the
  area's height)`, so a short area — where 48px could be most of what is
  visible — gets a proportionally smaller one. That is an addition, not a
  shadcn port: upstream has no equivalent. It emits a `data-stick-to-bottom` attribute plus one inline
  script (guarded like `tabsSelectScript`) that watches the element with a
  `MutationObserver`, so it works for content arriving over
  [`mx.SSEResponse`](../sse.go), from an htmx swap or from any other script, and
  needs no htmx on a normally loaded page.
- **Slider** — `Slider(min, max, step, values, id, …)`. `len(values)==1`
  renders a single-thumb styled void `<input type="range">`; `len(values)==2`
  renders a two-thumb range (two overlaid inputs + a fill `<div>` + one
  `sliderClamp` script that keeps the fill in sync on input and reset).
  Both inputs receive `name`, `form` and `disabled`. Read both values in
  DOM order, sorting them if you need numeric bounds. Any other length panics.
- **InputOTP** — `InputOTP(id, name, length, …)` + `InputOTPSeparator(…)`.
  Renders `length` real `<input maxlength="1">` slots plus a hidden field
  named `name` that the shared `otpAdvance` / `otpKey` script keeps in sync.
  This is a divergence from shadcn's `input-otp` library (one hidden input +
  fake slot `<div>`s): real inputs give a real per-slot caret and simpler
  per-slot styling, at the cost of N inputs in the form.

### CSS pseudo-element indicators on void inputs

A native `<input type=checkbox|radio>` is a void element and cannot hold the
child indicator shadcn renders for the check / dot / switch thumb. Switch,
Checkbox and RadioGroupItem instead draw the indicator with CSS on the
`appearance-none` input — a `before:` pseudo-element (Switch thumb,
RadioGroup dot) or a `background-image` data URL (Checkbox check) that shows
on `:checked`. Pseudo-elements render on checkbox/radio inputs once `appearance`
is removed. This is a deliberate divergence from shadcn's two-element
structure, mirroring the Avatar `absolute inset-0` note.

### Inline scripts for interactive state

Tabs, ToggleGroup, Slider (range mode), InputOTP and a `ScrollArea` carrying
`StickToBottom` each emit one short `<script>` once per component instance,
guarded with `if(!window.fn)`. The script is the native replacement for the
React reducer / Radix context that shadcn relies on. Inline `<script>` bodies
are emitted with `html.ScriptJS(...)` (wrapping `mx.Raw` internally, like
`html.StyleElem` does for CSS). The `Toggle` default `onclick` is one inline
expression (no `<script>` element); same for `TabsTrigger` and
`ToggleGroupItem`.

### HTMX integration (Tier 2)

`Toggle`, `TabsTrigger`, `ToggleGroupItem`, and `ToastClose` all check whether
the caller passed any `hx-*` attribute (the `hasHX` helper in `component.go`).
When one is present, the component **skips** its default `onclick` — htmx is
in charge.
The signature is unchanged; opt in by passing `hx.Post(…)` / `hx.Get(…)` /
`hx.Swap(…)` / `hx.Target(…)` from `unger.software/go-mx/hx` alongside the
other attribs:

```go
// Toggle posting its state to the server. The server returns the re-rendered
// button with aria-pressed flipped.
shadcn.Toggle("", "",
    hx.Post("/toggle-bold"), hx.Swap(hx.SwapOuterHTML),
    "Bold",
)

// Tabs whose triggers swap server-rendered panels in.
shadcn.Tabs("settings",
    shadcn.TabsList(
        shadcn.TabsTrigger("settings", "account", true,
            hx.Get("/tabs/account"), hx.Target("#settings-panel"), "Account"),
        shadcn.TabsTrigger("settings", "billing", false,
            hx.Get("/tabs/billing"), hx.Target("#settings-panel"), "Billing"),
    ),
    html.DivID("settings-panel", html.Class("flex-1 outline-none"), "Account panel"),
)
```

Tabs and ToggleGroup still handle keyboard navigation. To avoid a request
on every arrow key, use `TabsList(TabsManualActivation, …)`.

### Open / close animations

shadcn's Radix-driven open/close height animations on `CollapsibleContent` and
`AccordionContent` are not reproduced: a native `<details>` snaps open and
closed. They can be added in plain CSS with `::details-content`,
`interpolate-size: allow-keywords`, and `transition-behavior: allow-discrete`;
this package does not emit that CSS.

## Tier 3 components

Tier 3 covers the floating components — content that opens above the page in
the top layer and anchors to a trigger. shadcn's React components wrap Radix's
Popper + Floating UI + Portal + DismissableLayer + FocusScope; the native port
replaces all of that with the HTML **Popover API** (`popover` attribute +
`popovertarget` / `popovertargetaction`) and **CSS Anchor Positioning**
(`anchor-name` / `position-anchor` / `position-area`).

| Native primitive               | What it replaces                        |
|--------------------------------|-----------------------------------------|
| `popover="auto"` + `popovertarget` | Radix Root / Portal / Trigger lifecycle |
| `:popover-open` pseudo-class   | Base UI `data-open:` (originally Radix `data-[state=open]:`) |
| `position-anchor` + `position-area` | Popper / Floating UI positioning |

Upstream state selectors are rewritten:

| Native element           | Upstream selector (Base UI / Radix) | Native rewrite             |
|--------------------------|-------------------------------------|----------------------------|
| `[popover]`              | `data-open:` / `data-[state=open]:` | `[&:popover-open]:` or `:popover-open:` (Tailwind v4 variant) |
| popover trigger button   | `data-open:` / `data-popup-open:` / `data-[state=open]:` | `aria-expanded:` (`PopoverContent`'s `ontoggle`, or the `menuOpen` script, flips it on toggle) |

- **Popover** — `Popover` / `PopoverTrigger(id, …)` /
  `PopoverContent(id, side, …)` / `PopoverHeader` / `PopoverTitle` (`<h2>`) /
  `PopoverDescription` (`<p>`).
  The shared building block; everything else in Tier 3 reuses its anchor /
  position style helpers (`mergeStyle` combines multiple caller `html.Style`
  attributes in order and defers any attribute error). Sides: `PopoverTop`,
  `PopoverRight`, `PopoverBottom` (default), `PopoverLeft`. Empty `""` selects
  the default. The content's default `ontoggle` keeps the trigger's
  `aria-expanded` in step. Like `<dialog>` modals (`open:grid` / `open:flex`),
  `PopoverContent` and `TooltipContent` gate their flex display on
  `:popover-open` (`[&:popover-open]:flex` / `[&:popover-open]:inline-flex`)
  so Tailwind's author-origin display utilities never override the browser's
  `[popover]:not(:popover-open) { display: none }` user-agent rule.
- **Tooltip** — `Tooltip` / `TooltipTrigger(id, …)` / `TooltipContent(id, side, …)`.
  Default side is `PopoverTop`. The trigger is a `<span>` so any element can
  sit inside without nesting buttons; a shared `tooltipShow` / `tooltipHide`
  script wires `mouseover`/`mouseout`/`focusin`/`focusout` (the Popover API
  has no declarative hover-to-open).
- **HoverCard** — `HoverCard` / `HoverCardTrigger(id, openMs, closeMs, …)` /
  `HoverCardContent(id, side, openMs, closeMs, …)`. Same shape as Tooltip
  with timer-based open/close delays (defaults 700ms open, 300ms close to
  match shadcn). Trigger and content both fire show/hide so quick
  trigger-to-content travel doesn't close the card.
- **Select** — `Select` / `SelectGroup(label, …)` / `SelectOption(value, …)`.
  A native `<select>` + `<optgroup>` + `<option>` with `appearance: base-select`
  so Chromium 130+ and Safari Tech Preview render the dropdown with the full
  shadcn look; older browsers (and Firefox as of mid-2026) keep native chrome
  — visually different, fully functional, a real form control. shadcn's
  `SelectTrigger` / `SelectValue` / `SelectContent` / `SelectItem` /
  `SelectScrollUpButton` / `SelectScrollDownButton` are Radix-only abstractions
  that collapse to nothing here and are **not ported**.
- **DropdownMenu** — full set: `DropdownMenu` / `Trigger(id)` / `Content(id, side)`
  / `Item` / `Label` / `Separator` / `Group` / `CheckboxItem(checked, …)` /
  `RadioGroup(name)` / `RadioItem(name, value, selected, …)` / `Shortcut` /
  `Sub` / `SubTrigger(subID)` / `SubContent(subID)`. ArrowDown and ArrowUp open
  at the first and last enabled items. Navigation includes Home, End,
  buffered typeahead, repeated letters, and RTL-aware submenu arrows.
  Escape closes one level. Enter, Space and clicks activate an ordinary
  item and dismiss the menu chain unless the action cancels the event.
  A checkbox or radio stays open. Use `DropdownMenuCheckboxItem(false,
  MenuLocalState, "Show notifications")` for local updates or pass
  `MenuLocalState` to each radio in a group. Otherwise the caller manages
  checked state. ContextMenu and Menubar share these item behaviors.
- **ContextMenu** — same item parts as DropdownMenu, but the Trigger is a
  `<div>` wrapper with `oncontextmenu="contextMenuOpen(event, '{id}')"` and a
  shared `contextMenuOpen` script that prevents the browser's native context
  menu, pixel-positions the popover at the cursor (`top` / `left` in clientX /
  clientY), and shows it. Shift+F10, the context menu key and a touch
  long press also open it. ContextMenuContent carries **no** anchor-positioning
  — see "Cursor-positioned popovers" below.
- **Menubar** — `Menubar` / `MenubarMenu` / `MenubarTrigger(id)` /
  `MenubarContent(id, side)` plus all the item parts. A shared `menubarHover`
  script implements the OS-menubar click-to-switch-without-clicking idiom:
  hovering a trigger while a sibling menu is open closes it and opens this one.
  Left and Right switch triggers in both Menubar and NavigationMenu.
  ArrowDown enters the navigation panel and Escape returns to its trigger.
- **NavigationMenu** — `NavigationMenu` / `List` / `Item` / `Trigger(id)` /
  `Content(id, side)` / `Link(active, …)`. The trigger appends a chevron-down
  icon that rotates when the popover opens. shadcn's `NavigationMenuViewport`
  (a single content area shared across items) and `NavigationMenuIndicator`
  (the arrow that tracks the active trigger) are **not ported**: each item's
  content is its own popover, and active styling lives on each `Link` via the
  `active` bool (which emits `data-active="true"` + `aria-current="page"`).

### Anchor positioning

CSS Anchor Positioning is shipped in **Chromium 125+** and **Safari 26**;
**Firefox is in progress** as of mid-2026. In Chromium and Safari the floating
content is positioned correctly relative to its trigger via
`position-anchor: --{id}` + `position-area: {top|right|bottom|left}`. In
Firefox without anchor positioning the popover still opens in the top layer
and can be dismissed — it just renders centered in the viewport instead of
next to the trigger. This is a deliberate tradeoff: zero JavaScript for
positioning, perfect UX in modern browsers, functional degradation elsewhere.

### Cursor-positioned popovers (`ContextMenu`)

CSS Anchor Positioning is element-relative, not cursor-relative. ContextMenu
opts out of anchor positioning entirely (`ContextMenuContent` carries no
`position-anchor` / `position-area` style); the script measures the open menu and keeps
its edges inside the viewport. Moving a touch more than ten pixels cancels
the pending long press. Supplying any of `onpointerdown`, `onpointermove`,
`onpointerup` or `onpointercancel` on `ContextMenuTrigger` disables the
built-in long press so the caller controls the whole gesture.

### Inline scripts (Tier 3)

Tooltip and HoverCard share hover and focus handling. Timers belong to
individual popovers so replacing the markup cannot reopen a new instance.
Menu content shares keyboard, activation and pointer handlers. Menubar also
uses `menubarHover` to switch an open menu when the pointer enters a sibling
trigger. Nested controls handle their own clicks. Escape closes only the
deepest open submenu, including when hover left focus on its trigger.

These components use `html.ScriptJSOnce` to emit each shared script once
per `html.Document` render. Standalone fragments include the scripts so an
htmx swap can introduce the first instance. Guards prevent the browser
from installing duplicate listeners. (Scripts used by other
tiers — such as `tabsSelect`, `drawerStart`, `commandFilter`, `calendarSelect`,
`toast`, `sidebarToggle`, and `mxCodeBlockCopy` — are noted under their
respective components.)

### HTMX integration (Tier 3)

`popovertarget` is declarative and doesn't conflict with `hx-*` attributes,
so Popover / Tooltip / HoverCard / DropdownMenu / Menubar / NavigationMenu
triggers don't need an HTMX opt-out — pass `hx.*` attribs as normal and they
work alongside the popover-open behavior. For menu *items* (which fire
actions on click), the items are plain `<div>` / `<a>` / `<button>` — pass
`html.OnClick`, `hx.Post`, etc. however you like; no defaults to suppress.

## Tier 4 components — modal / overlay

Tier 4 covers the modal overlays. All of them reuse the native `<dialog>`
approach established by [AlertDialog](#alertdialog-native-dialog-instead-of-radix)
— top layer, `::backdrop`, focus trap, Escape-to-close, no framework — so the
notes there (trigger/content linked by a `dialogID`, `m-auto` centering,
`open:` display scoping, id validation,
[open and close animations](#open-and-close-animations)) apply to all three.

- **Dialog** — `Dialog` / `DialogTrigger(dialogID, …)` /
  `DialogContent(dialogID, …)` / `DialogHeader` / `DialogFooter` /
  `DialogTitle` / `DialogDescription` / `DialogClose`. Like AlertDialog plus
  light-dismiss (a backdrop click closes it) and a built-in corner close
  button (`DialogClose` adds an extra close button, such as in a footer, rather
  than replacing the corner button).
- **Sheet** — `Sheet` / `SheetTrigger(sheetID, …)` /
  `SheetContent(sheetID, side, …)` / `SheetHeader` / `SheetFooter` /
  `SheetTitle` / `SheetDescription` / `SheetClose`. A Dialog pinned to a
  screen edge; `side` is `SheetTop`, `SheetRight` (default, `""`),
  `SheetBottom` or `SheetLeft`.
- **Drawer** — `Drawer` / `DrawerTrigger(drawerID, …)` /
  `DrawerContent(drawerID, …)` / `DrawerHeader` / `DrawerFooter` /
  `DrawerTitle` / `DrawerDescription` / `DrawerClose`. A bottom sheet with a
  grab handle: one shared `drawerStart` pointer-drag script lets the user
  drag it down — past a ~40% threshold it closes, otherwise it slides back
  into place.
  This is the most client JS of any port (the Slider/Resizable tradeoff).
  Vaul's snap points, momentum physics, background scaling and non-bottom
  directions are not reproduced.

## Tier 5 components — composite

Tier 5 ports lean on React-only libraries upstream (cmdk, react-day-picker,
embla, react-hook-form, sonner, tanstack-table); here the behavior is
re-expressed server-side in Go, with a small inline script where the platform
has no equivalent. Two of them — **DatePicker** and **DataTable** — are
compositions of other components rather than primitives, exactly how
shadcn/ui ships them (copy-paste recipes, not package exports): they live as
[gallery](https://ungerik.github.io/go-mx/shadcn/gallery/) examples, not
functions in this package. **Combobox** is a recipe upstream too, but a
recipe cannot submit a value, so here it is a form field (below).

- **Form** — `Form`, a native `<form>` tagged `data-slot="form"`. shadcn's
  `Form` is react-hook-form's FormProvider and `FormField`/`FormControl` are
  React context/Slot plumbing with no server equivalent, so they are not
  ported: wire ids and aria the normal HTML way. The field layout inside the
  form is the [Field system](#post-restructure-components-july-2026), which
  replaced the former FormItem/FormLabel/FormDescription/FormMessage parts.
### Command

`Command` / `CommandInput` / `CommandList` / `CommandGroup(heading, …)` /
`CommandItem` / `CommandEmpty` / `CommandSeparator` / `CommandShortcut`.

One shared `commandFilter` script substring-matches each item's text on input,
hides non-matching items and empty groups, and toggles `CommandEmpty`
(`role="presentation"`). `CommandSeparator` carries `role="separator"`.

- **Selection & keyboard:** Like cmdk, one item is selected at a time
  (`data-selected="true"`): the first match initially and after filtering, then
  updated via ArrowDown/ArrowUp/Home/End (without wrapping) or pointer hover.
  Enter activates it (or the first link/button inside it) and never submits an
  enclosing form or activates a `data-disabled="true"` item. Focus remains in
  the `combobox` input, pointing to the active `option` via
  `aria-activedescendant`. Keys are ignored during IME composition
  (`isComposing` / Safari `keyCode` 229), after an earlier handler's
  `preventDefault`, or when focused on a link/button inside an item.
- **Dynamic swaps & scripting:** A `MutationObserver` watches `CommandList` for
  items swapped in later (such as htmx search results), moving selection if the
  active item is removed or disabled and relinking a replaced list.
  `window.commandFilter.select(item)` selects and scrolls to a visible, enabled
  item programmatically (used by `Combobox` on open). cmdk's fuzzy ranking is
  not reproduced: matches keep their source order.

### Combobox

`Combobox(ComboboxOptions{Name, Options, Selected, …}, …)` turns upstream's
`Popover` + `Command` recipe into a real form field. `Options` are
`mx.NamedOption`s: `Value` is submitted under `Name`, while `Label()` is
listed, searched, and displayed.

- **Interaction:** Clicking or pressing Enter picks an option, moves the check
  mark and trigger label, closes the popover, returns focus to the trigger, and
  fires `input`/`change`. Opening clears the search and selects the picked
  option; ArrowDown, ArrowUp, or typing a character on the trigger opens the
  popover (typing seeds the search). Picking the active option again unpicks it
  unless `Required`. An option with value `""` represents no selection (such as
  `"(none)"`).
- **Native constraint validation:** The submitted value lives in a
  single-option `<select>` laid transparently over the trigger (out of Tab
  order and hidden from assistive tech until focused by validation). Unlike a
  hidden input, it participates in native browser validation so `Required`
  blocks submission with the browser's message at the trigger (`aria-invalid`).
  The search box is not a form field and Enter in it never submits. Form resets
  restore `Selected`, and an unlisted `Selected` value is preserved as-is.
- **Attributes & sizing:** `ID` (default `Name`) names the trigger for
  `<label for>`, and the popover uses `ID-popover` (anchoring its width with
  `anchor-size(width)`). Caller classes size the root; `disabled`, `required`,
  and `form` apply to the underlying `<select>`; passing an `id` attribute is
  an error (use `ID`); other attributes go to the trigger. `Placeholder`,
  `SearchPlaceholder`, and `Empty` default to `Labels.FormChooseOption`,
  `ComboboxSearch`, and `ComboboxEmpty`. Reflected forms render it for
  `form:"widget=combobox"` (see `FieldDecider`).

### Calendar

`Calendar(month, selected, …)` and `CalendarWith(opts, month, selected, …)`
generate a month grid server-side with Go's `time` package. The zero-value
`CalendarOptions` renders identically to `Calendar`.

- **Display & localization:** Static calendars render days as text with ISO
  8601 screen-reader names; select mode renders buttons in a `role="grid"` with
  `aria-selected` on selected gridcells. Today and selected days format with
  `Labels.CalendarToday` / `Labels.CalendarSelected`, and month buttons use
  `Labels.CalendarPrevious` / `CalendarNext`. `NumberOfMonths` shows multiple
  months side by side. `CalendarOptions` provides Go hooks for locales and
  booking rules (`WeekStart`, `WeekdayName`, `WeekdayLabel`, `MonthLabel`,
  `MonthName`, `DayLabel`, `Disabled`, `Today`, `StartMonth`, `EndMonth`).
- **Month navigation:** Without `MonthURL`, Previous/Next are plain buttons you
  wire yourself (`html.HRef`, `hx.Get`). With `MonthURL func(time.Time) string`,
  Previous/Next, PageUp/PageDown (Shift for a year), edge arrow keys, and
  `CaptionLayout` month/year `<select>` dropdowns fetch the target month and
  swap the calendar in place while restoring focus and carrying over selected
  days. Other months are never rendered client-side (since label and `Disabled`
  hooks are Go functions), so the server route renders the calendar with the
  same options; htmx is not required (`htmx.process` runs if htmx is present).
- **Select mode:** Setting `Name` enables selection with a hidden `2006-01-02`
  input, firing `input`/`change`, closing any enclosing popover, and updating
  `CalendarText(name, …)` or any `<input data-calendar-text>`. `Mode:
  CalendarRange` picks a range (with `EndName`, `RangeEnd`, and
  `ExcludeDisabled` to keep a range off disabled days); `Mode:
  CalendarMultiple` picks multiple days (one hidden input per day, seeded from
  `Selected`). `calendarPick(name, date, label)` selects a day from external
  controls. Always validate submitted dates server-side (`Disabled`,
  `StartMonth`, and `EndMonth` are UI constraints only).
- **Chart** — `Chart(kind, data, opts, …)` with `ChartBar`, `ChartLine`,
  `ChartArea`, `ChartPie` (a donut with `Donut`), `ChartRadar` and
  `ChartRadial`; pie and radial draw their first series, a slice or ring per
  category colored through `ChartData.CategoryColors` or the theme. Upstream's Chart is a theming layer over Recharts, which
  draws its SVG in the browser; here the SVG is drawn in Go, so a chart is
  plain server-rendered markup with no script. `ChartData` holds the
  categories and the `ChartSeries` (a `Key` naming the `--color-<key>`
  variable, as upstream's ChartConfig does, a `Label`, a `Color` defaulting
  to the theme's `--chart-1…5`, and one value per category). `ChartOptions`
  sets the value of a full ring (`RadialMax`, 100 for percentages), stacks
  the bars or areas, picks the curve (`ChartCurveLinear`,
  `ChartCurveMonotone` — Recharts' "monotone", without overshoot —
  `ChartCurveStep`), adds dots and a legend, hides the grid or an axis,
  and formats values and category labels. The value axis takes round steps
  as d3 picks them. The SVG scales through its `viewBox` (Recharts'
  ResponsiveContainer re-expressed) inside an `aspect-video` container;
  each point carries a native `<title>` as its tooltip, or with `Tooltip`
  upstream's ChartTooltip card shows on hovering a category, with CSS alone.
  `math.NaN()` in `ChartSeries.Values` marks a missing value, so the chart
  shows a gap instead of 0 and the category keeps its place: a bar is left
  out, a line or area is interrupted, a radar outline opens and loses its
  fill (in lines, areas and radars, a lone value with no neighbor becomes a
  dot), a radial ring's place stays empty, and a pie has no slice. Stacks
  close up, so a stack with a gap is as high as the values that are there.
  The tooltip card shows "–" and the data table an empty cell. Infinities are
  an error.
  The SVG is hidden from assistive technology, which reads a visually hidden
  table of the same data.
- **Carousel** — `Carousel` / `CarouselContent` / `CarouselItem` /
  `CarouselPrevious` / `CarouselNext`. A native CSS `scroll-snap` track —
  drag, swipe and keyboard scrolling are free; the Previous/Next buttons
  scroll one viewport via a tiny inline onclick. Embla's autoplay, looping
  and vertical orientation are not ported.
- **Resizable** — `ResizablePanelGroup(direction, …)` / `ResizablePanel` /
  `ResizableHandle`. Flex panels; one shared `resizeStart` pointer-drag
  script adjusts the adjacent panels' `flex-basis`. `direction` is
  `ResizeHorizontal` or `ResizeVertical`.
- **Toast (Sonner & Base UI)** — `Toaster(…)`, rendered once per page: a
  fixed bottom-right region plus one script defining a global
  `toast(msg, {description, duration})` to call from any `onclick`. Toasts
  auto-dismiss (default 4000ms). For declarative or server-pushed toasts
  (such as an HTMX out-of-band swap), compose:
  - `ToastViewport(…)` — fixed bottom-right flex column container.
  - `Toast(…)` — one toast card (`role="status"`, overridable).
  - `ToastContent(…)` — horizontal flex layout inside a `Toast`.
  - `ToastIcon(kind ToastKind, …)` — status icon for `ToastSuccess`,
    `ToastInfo`, `ToastWarning`, `ToastError`, or `ToastLoading` (unknown or
    empty kind renders an empty `<span>`; pass custom children to override).
  - `ToastTitle(…)` / `ToastDescription(…)` — heading and supporting text.
  - `ToastAction(…)` — outline small button (`<button type="button">`, or an
    `<a>` when `html.HRef` is passed).
  - `ToastClose(…)` — ghost icon-sm dismiss button; its `aria-label` comes
    from `Labels.DialogClose`, and its default
    `onclick="this.closest('[data-slot=toast]')?.remove()"` is skipped if you
    pass a custom `html.OnClick` or any `hx-*` attribute.

  ```go
  shadcn.ToastViewport(html.ID("toasts"),
      shadcn.Toast(
          shadcn.ToastContent(
              shadcn.ToastIcon(shadcn.ToastSuccess),
              html.Div(html.Class("flex-1"),
                  shadcn.ToastTitle("Saved"),
                  shadcn.ToastDescription("Your changes are live."),
              ),
              shadcn.ToastAction(html.HRef("/history"), "View"),
              shadcn.ToastClose(),
          ),
      ),
  )
  ```

  Sonner's swipe-to-dismiss and stacking offsets are not reproduced.
- **Sidebar** — `SidebarProvider` / `Sidebar` / `SidebarTrigger` /
  `SidebarRail` / `SidebarInput` / `SidebarInset` / `SidebarHeader` /
  `SidebarContent` / `SidebarFooter` / `SidebarGroup*` (including
  `SidebarGroupAction`) / `SidebarMenu*` (including `SidebarMenuAction` and
  `SidebarMenuSkeleton`) / `SidebarSeparator` (~23 parts). The
  expand ↔ icon-collapse state lives in a `data-state` on the wrapper;
  `SidebarTrigger` and `SidebarRail` toggle their enclosing `SidebarProvider`,
  and one shared `sidebarToggle` script persists each provider's state to its
  own cookie (`sidebar_state_<id>` when the provider has an `id`,
  `sidebar_state` for the first unnamed provider, or `sidebar_state_<idx>` for
  extra unnamed providers), restores every provider on load via
  `window.sidebarRestore` (including additional or HTMX-swapped providers), and
  binds Cmd/Ctrl+B. `SidebarRail` adds an interactive
  edge rail along the sidebar border (localizable via `Labels.SidebarTrigger`);
  `SidebarInput` renders a compact search `<input>`; `SidebarMenuButton`,
  `SidebarGroupAction`, and `SidebarMenuAction(showOnHover, …)` render as
  `<button type="button">` by default or `<a>` when given `html.HRef` (the
  Go equivalent of upstream's `asChild`/`render` prop); `SidebarMenuSkeleton(showIcon, …)`
  renders a deterministic `[--skeleton-width:70%]` placeholder row without
  inline `style` (override with `html.Class("[--skeleton-width:60%]")` to stay
  CSP-safe). The floating/inset variants and the mobile-becomes-Sheet behavior
  are not reproduced.

## Post-restructure components (July 2026)

In July 2026 shadcn/ui moved most utility classes out of its component
sources into named style sheets (`cn-*` classes) and froze `new-york-v4`.
The components below were originally the first sourced by reconstructing
their full class strings per part from `bases/base/ui` + `style-vega.css`;
all earlier components were later re-ported to the same `vega` source so
every component in the package shares one look (see "Upstream restructure
(July 2026)" and "Upstream sync" in `TODOS.md`):

- **Field** — the form-field layout system that replaced the Form parts
  upstream: `Field(orientation, …)` / `FieldGroup` / `FieldSet` /
  `FieldLegend(variant, …)` / `FieldContent` / `FieldLabel` (+
  `FieldLabelFor`) / `FieldTitle` / `FieldDescription` / `FieldSeparator` /
  `FieldError`. Orientations `FieldVertical` (default), `FieldHorizontal`
  and `FieldResponsive` (container-queries the enclosing `FieldGroup`).
  Field carries no state: mark an errored field with
  `html.DataAttr("invalid", "true")` on the `Field` and render a
  `FieldError` with the message; mark a disabled one with
  `html.DataAttr("disabled", "true")`. A `FieldLabel` wrapping a whole
  `Field` becomes a selectable card that highlights via native
  `has-checked:` when the control inside is checked, tints on hover and
  takes over the control's focus ring (the `Checkbox`, `RadioGroupItem` or
  `Switch` inside drops its own, so the ring is drawn once). Two of these
  classes deliberately diverge from upstream's `style-vega.css`, which has
  them wrong: there the controls' `group-has-[:focus-visible]/field-label:`
  overrides never win over their own `focus-visible:` ring and also strip
  the focus border of a control labelled inline, and the hover tint hides a
  checked card's selected tint. The port scopes the overrides to the card
  (`group-has-[>[data-slot=field]_:focus-visible]/field-label:`) and adds
  `not-has-checked:` to the hover. If upstream fixes them, the next sync
  returns to its classes.
- **Kbd** — `Kbd` / `KbdGroup` for keyboard keys and shortcuts. Both render
  a `<kbd>` element, like upstream.
- **Spinner** — `Spinner(…)`. The lucide loader-circle icon inlined as SVG
  (`icons.go` pattern) with `role="status"` and `aria-label="Loading"`;
  `animate-spin` is the entire behavior. Resize with a caller class, e.g.
  `html.Class("size-6")`.
- **Empty** — `Empty` / `EmptyHeader` / `EmptyMedia(variant, …)` /
  `EmptyTitle` / `EmptyDescription` / `EmptyContent` for empty states.
  `EmptyMediaIcon` frames an icon in a muted square; the media part's
  `data-slot` is `empty-icon`, matching upstream.
- **Item** — `Item(variant, size, …)` / `ItemGroup` / `ItemSeparator` /
  `ItemMedia(variant, …)` / `ItemContent` / `ItemTitle` / `ItemDescription`
  / `ItemActions` / `ItemHeader` / `ItemFooter`. A generic media-object row;
  variants `ItemDefault` / `ItemOutline` / `ItemMuted`, sizes
  `ItemSizeDefault` / `ItemSizeSM` / `ItemSizeXS`. Upstream's React `render`
  prop is Go composition here: Item always renders a `<div>`.
- **ButtonGroup** — `ButtonGroup(orientation, …)` / `ButtonGroupText` /
  `ButtonGroupSeparator(orientation, …)`. Visually joins its direct children
  through their `data-slot` attributes (which every component here emits); works
  with `Button`, `Input`, `Select`, …. `ButtonGroupClasses(orientation)` mirrors
  `ButtonClasses`. The separator defaults to vertical — the opposite of
  `Separator` — since a horizontal group needs a vertical rule.
- **InputGroup** — `InputGroup` / `InputGroupAddon(align, …)` /
  `InputGroupButton(variant, size, …)` / `InputGroupText` /
  `InputGroupInput` / `InputGroupTextarea`. The group wrapper draws the
  border and focus ring; the control inside must be an `InputGroupInput` or
  `InputGroupTextarea` (borderless `Input`/`Textarea` variants tagged
  `data-slot="input-group-control"`, which the group's `has-[…]:` state
  classes key off). Addons align `inline-start` (default) / `inline-end` /
  `block-start` / `block-end`; clicking an addon focuses the input (pass
  your own `html.OnClick` to replace that). `InputGroupButton` has its own
  size scale (`InputGroupButtonXS` default, `SM`, `IconXS`, `IconSM`) and
  defaults to the ghost variant.
- **NativeSelect** — `NativeSelect(size, …)` / `NativeSelectOption(value,
  …)` / `NativeSelectOptGroup(label, …)`. A plain `appearance-none`
  `<select>` with a chevron drawn over it, in a wrapper `<div>`. It
  complements `Select` rather than replacing it: `Select` styles the open
  picker too, through `appearance: base-select`, but only in browsers that
  support it, while `NativeSelect` styles only the closed control and looks
  the same everywhere; the open list is the platform's own. As upstream does
  with `className`, a caller class goes to the wrapper (which sizes the
  control), every other attribute — `id`, `name`, `html.Disabled`,
  `aria-invalid` — to the `<select>`.
- **Questionnaire** — `Questionnaire` / `QuestionnaireProgress(current,
  total, …)` / `QuestionnaireItem(name, …)` / `QuestionnaireTitle` /
  `QuestionnaireDescription` / `QuestionnaireChoices(shortcuts, …)` /
  `QuestionnaireChoice(type, name, value, …)` /
  `QuestionnaireChoiceDescription` / `QuestionnaireInput` /
  `QuestionnaireError` / `QuestionnaireActions` /
  `QuestionnairePrevious(variant, size, …)` /
  `QuestionnaireSkip(variant, size, …)` /
  `QuestionnaireNext(variant, size, …)` /
  `QuestionnaireSubmit(variant, size, …)`: one question at a time. Upstream
  keeps every item, the step, and the answers in a headless React primitive;
  here each step is a server round trip (working with `hx.Post` + `outerHTML`
  swap or plain form posts). The `<form>` posts the active item's answers plus
  `questionnaire-item` and `questionnaire-action` (`previous`, `next`, `skip`,
  `submit`), and the server responds with the same item plus
  `QuestionnaireError` or the next item. Choice cards stretch native radios or
  checkboxes over the card (`has-[>input:checked]:`), errors mark controls
  invalid and wire `aria-describedby`, and one small script handles Enter (Next
  or Submit) and `QuestionnaireShortcutsLetters`/`Numbers`. Captions are
  children, not built-in English. Unlike upstream, a typed "other" answer does
  not clear the checked choice — both are posted, so give the input its own
  name.

### Chat and agent UIs

Upstream's "AI elements": the pieces of a chat or agent transcript, which a
go-mx app streams in over `mx.SSEResponse` or htmx swaps. All are markup
apart from two small behaviors noted below. Two things upstream's versions
use are not Tailwind but `@utility` rules of shadcn's own `tailwind.css`:
the `shimmer` text effect (a running trace step, an uploading attachment)
and the `scroll-fade-*` edge masks. By default this package emits Tailwind
classes only, so the shimmer is `animate-pulse` and the fades are dropped.
`shadcn.UtilitiesCSS` holds upstream's rules: add it to the app's Tailwind
input and set `shadcn.UseUtilities` during initialization, and the
components emit upstream's classes. Where upstream's React
`render` prop chooses the element (`Marker`, `BubbleContent`,
`AttachmentTrigger`), the attributes do: an `href` renders an `<a>`, a
`type` a `<button>`.

- **Message** — `MessageGroup` / `Message(align, …)` / `MessageAvatar` /
  `MessageContent` / `MessageHeader` / `MessageFooter`: one chat turn, an
  avatar beside a column of bubbles. `ChatAlignEnd` mirrors the row for the
  user's own messages; one `ChatAlign` type serves `Message`, `Bubble` and
  `BubbleReactions`.
- **Bubble** — `BubbleGroup` / `Bubble(variant, align, …)` /
  `BubbleContent` / `BubbleReactions(side, align, …)`. Seven variants
  (`BubbleDefault`, `Secondary`, `Muted`, `Tinted`, `Outline`, `Ghost` — the
  full-width look of an assistant's reply — and `Destructive`). The
  variants color the bubble's direct `BubbleContent`; give that a
  `html.Type("button")` for a suggested reply the user can click.
- **Marker** — `Marker(variant, …)` / `MarkerIcon` / `MarkerContent`: a
  labelled status or divider row ("Worked for 42s"), plain,
  `MarkerSeparator` (rules on both sides) or `MarkerBorder` (a rule below).
- **Attachment** — `Attachment(state, size, orientation, …)` /
  `AttachmentGroup` / `AttachmentMedia(variant, …)` / `AttachmentContent` /
  `AttachmentTitle` / `AttachmentDescription` / `AttachmentActions` /
  `AttachmentAction(variant, size, …)` / `AttachmentTrigger`. A file card
  with upload states (`AttachmentIdle`, `Uploading`, `Processing`, `Error`,
  `Done`); `AttachmentTrigger` overlays the card to make it clickable (an
  `<a>` with an `href`, for a download) and needs an `aria-label`.
- **Trace** — `Trace` / `TraceLine(status, …)` / `TraceIcon` /
  `TraceTitle` / `TraceDescription` / `TraceCollapsible` /
  `TraceCollapsibleTrigger` / `TraceCollapsibleContent`: an agent's steps
  and tool calls. The collapsible rows are this package's `<details>`
  `Collapsible`; the chevron turns with the `<details>` directly around
  it, so nested steps do not turn their parent's.
- **CodeBlock** — `CodeBlock(variant, size, …)` / `CodeBlockHeader` /
  `CodeBlockTitle` / `CodeBlockActions` / `CodeBlockCopyButton(value, …)` /
  `CodeBlockContent` / `CodeBlockLine(variant, …)` / `CodeBlockFooter`, with
  the `CodeBlockWrap`, `CodeBlockLineNumbers` and `CodeBlockStartLine(n)`
  attributes on the content. CodeBlock does not highlight: pass
  highlighted markup as the content's children, for Go the tokens of the
  `highlight` package plus its theme stylesheet —
  `shadcn.CodeBlockContent(highlight.Default.Components(highlight.TokenizeGo(src)))`,
  or, for line numbers and line marks, one `CodeBlockLine` per line of
  `highlight.Default.Lines(tokens)`, which cuts a token spanning lines into
  one span per line.
  `highlight` depends only on `mx` and `html` so that it fits any markup,
  so the dependency points from the caller to both, never from `shadcn` to
  `highlight`. Line numbers need one `CodeBlockLine` per line; a single
  plain-text child is split for you. The copy button is the one scripted
  part: it copies its value, or with `""` the code's text, and shows a
  check and "Copied" for two seconds.
- **MessageScroller** — `MessageScroller` / `MessageScrollerViewport` /
  `MessageScrollerContent` / `MessageScrollerItem` /
  `MessageScrollerButton(variant, size, …)`: the scrolling frame of a
  transcript. The viewport always carries `StickToBottom`, so it follows
  new messages while the reader is at the bottom; the button back to the
  latest message shows from `StickToBottom`'s `data-stuck` attribute with
  CSS alone, and leaves the tab order once it has faded out. With
  `MessageScrollerStart` it is upstream's scroll-to-start button, shown from
  StickToBottom's `data-at-start`. Give the `MessageScroller` a height.

## Tailwind CSS v4 is required

These components emit Tailwind v4 utility classes and nothing else. The
consuming application **must run Tailwind v4** over both its own Go source and
the `shadcn` package in the Go module cache (via `@source`, since Tailwind does
not scan the module cache automatically) — or load `@tailwindcss/browser` for
development — otherwise the components render unstyled. See
[Set up Tailwind v4 for production](../docs/shadcn/how-to.md#set-up-tailwind-v4-for-production).
