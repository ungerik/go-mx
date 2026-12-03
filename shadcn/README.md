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
wire a merging concatenator in once with `cva.DefineConfig`.
`Button` and `Alert` declare their variants this way.

## Component model — how a React component maps to Go

| shadcn/ui (React)            | this package (Go)                        |
|------------------------------|------------------------------------------|
| `<Alert variant="..." />`    | `Alert(variant, attribsChildren...)`     |
| `className` prop             | `html.Class("...")` in the variadic args |
| `cn(variants(), className)`  | the shared `StyleSlot` helper            |
| `data-slot="..."`            | always emitted by the component          |
| children / `...props`        | the rest of the variadic `...any`        |

Every component function takes go-mx's variadic `...any` of mixed attributes
and children, with any typed variant as a leading parameter. A caller supplies
extra classes the normal go-mx way, by passing `html.Class("...")`.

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
| `FormField`, `FormItem`, `FormControl`, `FormLabel`, `FormDescription`, `FormMessage` (react-hook-form with zod) | `Form` is a native `<form>`; fields use the [Field system](#post-restructure-components-july-2026); validation runs on the server, through `mx.ReflectFormHandler` and `shadcn.FieldDecider` for reflected forms | react-hook-form keeps form state in the browser; here the server renders it |
| `DatePicker`, `DataTable` as components | [gallery](https://ungerik.github.io/go-mx/shadcn/gallery/) recipes | upstream ships them as copy-paste recipes too, not as components |
| Base UI's Combobox parts (`ComboboxInput`, `ComboboxChips`, `ComboboxClear`, …) | `Combobox(ComboboxOptions{…})`, one form field | upstream's parts style the Base UI Combobox runtime; here the Popover + Command recipe is the component, with the form value added |

### Behavior not reproduced

| Component | Not reproduced | Why |
|-----------|----------------|-----|
| Command | cmdk's fuzzy ranking: the filter matches substrings and the matches keep their order | ranking means a scoring function and reordering the list in the DOM; substring matching covers a command palette's short labels |
| Collapsible, Accordion | the open/close height animation | a native `<details>` snaps open and closed; CSS can animate it (`::details-content` with `interpolate-size`), but this package does not emit that yet |
| Drawer | Vaul's snap points, momentum, background scaling, and drawers on the top, left or right edge | each is more drag physics in the drawer's script; `Sheet` covers the other edges |
| Toast (Sonner) | swipe to dismiss, stacking offsets, expanding the stack on hover | gesture and layout handling that would multiply the toaster's script |
| Carousel | Embla's autoplay, looping, vertical orientation and its `setApi` handle | CSS scroll snapping, which carries the carousel, has no looping; vertical orientation needs a new parameter, which waits for the decision on how components take variants (`TODOS.md`, "How do `shadcn` components take variants and state?") |
| NavigationMenu | the shared `NavigationMenuViewport` and the `NavigationMenuIndicator` arrow | each item's content is its own popover; a shared viewport that morphs between items needs measuring and animating in script |
| Sidebar | the `floating` and `inset` variants, and turning into a Sheet on mobile | not ported yet; the offcanvas and icon collapse and the full part set are |
| MessageScroller | the autoscrolling and pending-scroll states and anchored turns of upstream's primitive | the viewport follows the stream with `StickToBottom` instead |
| Dialog, AlertDialog, Sheet, Drawer | wiring `aria-labelledby` and `aria-describedby` to the title and description | Radix shares the ids through context; here the title does not know its dialog's id, so pass the attributes yourself |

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

- **One look.** Components carry the classic `new-york-v4` classes, frozen
  upstream since July 2026, and components added after that are reconstructed
  from the `vega` style. The other named styles (`nova`, `maia`, `lyra`,
  `mira`, `luma`, `rhea`, `sera`) are not offered: each would be another full
  set of class strings per component. Caller classes still override anything
  through `Cn`.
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

A handful of components render a user-visible string the caller never passes:
the screen-reader text of the built-in dialog/sheet close button, the
pagination captions, the ellipsis "more" texts, the reflected-form clear
checkbox, select placeholders, the search placeholder and no-match text of a
`Combobox`, the notes on values a save removes and the
date and time format hint, and the default `aria-label`s of the
landmark `<nav>`s and the icon-only buttons. Those strings live in the
`Labels` struct and are resolved **from the render context**, not baked into
the element at construction time, so one process can serve several languages
concurrently:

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
| `DialogClose`                                   | `DialogContent` / `SheetContent` close |
| `MessageScrollerButton`                         | `MessageScrollerButton` sr-only text   |
| `MessageScrollerStartButton`                    | the scroll-to-start button's text      |
| `NavigationMenuNav`                             | `NavigationMenu` `aria-label`          |
| `PaginationNav`                                 | `Pagination` `aria-label`              |
| `PaginationPrevious` / `PaginationNext`         | pagination link captions               |
| `PaginationPreviousPage` / `PaginationNextPage` | pagination link `aria-label`s          |
| `PaginationEllipsis`                            | `PaginationEllipsis` sr-only text      |
| `SidebarTrigger`                                | `SidebarTrigger` `aria-label`          |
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

`Alert(variant AlertVariant, attribsChildren ...any)` with `AlertTitle` and
`AlertDescription`. Variants: `AlertDefault`, `AlertDestructive`. `Alert` adds
`role="alert"` unless the caller supplies a role.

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
  the `::backdrop` pseudo-element. The overlay's `bg-black/50` is reproduced
  with the Tailwind v4 `backdrop:` variant (`backdrop:bg-black/50`) on the
  `<dialog>`.
- **Opening.** `AlertDialogTrigger(dialogID, ...)` renders a button whose
  `onclick` calls `document.getElementById(dialogID).showModal()`.
- **Closing.** `AlertDialogContent` wraps its children in a
  `<form method="dialog">`. Any submit button inside it closes the dialog.
  `AlertDialogAction` and `AlertDialogCancel` are such buttons; they also set
  `dialog.returnValue` (default `"confirm"` / `"cancel"`) so the caller can
  tell which was used.
- **Dropped classes.** shadcn's content `class` includes Radix-only pieces:
  `fixed top-[50%] left-[50%] translate-x/y` (replaced by `m-auto` — see
  below), `z-50` (the top layer is above everything), and
  `data-[state=open|closed]:animate-*` (a native `<dialog>` has no
  `data-state`). These are dropped; the box, sizing and layout classes are
  kept, the backdrop keeps its `backdrop:bg-black/50` color and fades through
  its opacity, and the animations become CSS transitions (see below).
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
string, not by DOM nesting. The `AlertDialog` wrapper is purely structural.

### `dialogID` is not sanitized

`dialogID` is interpolated into an `onclick` handler and an `id` attribute.
`AlertDialogTrigger` and `AlertDialogContent` call `validateID`, which **panics**
unless the id is a non-empty string of letters, digits, `-` and `_`. Pass a
constant, developer-chosen id — never user input.

### Open and close animations

Upstream animates its overlays with keyframes on Radix's
`data-state="open"`/`"closed"`. A native `<dialog>` has no such attribute, so
`AlertDialog`, `Dialog`, `Sheet` and `Drawer` animate with CSS transitions
between the dialog's closed and `[open]` styles instead, with the same
movements and durations as upstream: the centered dialogs fade and zoom
(200ms), a `Sheet` slides in from its edge (500ms in, 300ms out), a `Drawer`
slides up with Vaul's curve (500ms), and the backdrop fades.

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
  `backdrop:bg-black/50` in every state, so a caller's `backdrop:bg-*` class
  replaces it; the fade runs on the backdrop's opacity.
- A `Drawer` drag moves the drawer with an inline `translate` and turns the
  transitions off; on release both are cleared, so the classes slide the
  drawer back into place or, past the threshold, out as it closes.

### Known limitations

- The `<dialog>` does not get `aria-labelledby` / `aria-describedby`
  automatically (Radix wires these). Pass them yourself with `html.Attrib`.
- `AlertDialogAction` only closes the dialog by default. For a server-side
  action, add `html.Attrib("formaction", "/url")` plus `html.FormMethodPOST`,
  or attach `html.OnClick` for a client-side action.

## Tier 1 components

A set of structural and styled-markup components that port ~1:1 from
shadcn/ui. Each follows the model above — a leading typed variant where one
exists, then `attribsChildren ...any`, returning a single `data-slot`-tagged
element — and transcribes the new-york-v4 Tailwind classes verbatim.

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
  (`BadgeDefault`, `BadgeSecondary`, `BadgeDestructive`, `BadgeOutline`).
  `BadgeClasses(variant)` returns just the class string, mirroring
  `ButtonClasses`.
- **Card** — `Card` / `CardHeader` / `CardTitle` / `CardDescription` /
  `CardAction` / `CardContent` / `CardFooter`, all `<div>`s.
- **Table** — `Table` / `TableHeader` / `TableBody` / `TableFooter` /
  `TableRow` / `TableHead` / `TableCell` / `TableCaption`. `Table` renders a
  `<table>` inside an overflow-scrolling `data-slot="table-container"` `<div>`;
  caller attributes land on the inner `<table>`.
- **Breadcrumb** — `Breadcrumb` / `BreadcrumbList` / `BreadcrumbItem` /
  `BreadcrumbLink` / `BreadcrumbPage` / `BreadcrumbSeparator` /
  `BreadcrumbEllipsis`. The separator and ellipsis default to inline lucide
  SVG icons; pass children to override them.
- **Avatar** — `Avatar` / `AvatarImage` / `AvatarFallback`. See the note
  below.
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
returning a single `data-slot`-tagged element — and transcribes the shadcn/ui
new-york-v4 Tailwind classes verbatim, with Radix's `data-[state=*]` selectors
rewritten to native equivalents:

| Radix selector                  | Native rewrite                         |
|---------------------------------|----------------------------------------|
| `data-[state=checked]:` (input) | `checked:`                             |
| `data-[state=on]:` (button)     | `aria-pressed:`                        |
| `data-[state=active]:` (button) | `aria-selected:`                       |
| `data-[state=open]:` (details)  | `group-open:` (with `group` on parent) |

- **Progress** — `Progress(value, …)`. Track + indicator with an inline
  `transform: translateX(-N%)`; the value is known server-side. Clamped to
  `[0, 100]`; sets `role="progressbar"` and `aria-valuemin/max/now`.
- **Switch** — `Switch(…)`. A single styled void `<input type="checkbox"
  role="switch">`; the thumb is drawn with a `before:` pseudo-element on the
  `appearance-none` input (the native equivalent of Radix's child `Thumb`).
- **Toggle** — `Toggle(variant, size, …)` plus `ToggleClasses(variant, size)`
  (the `toggleVariants` equivalent). Variants `ToggleDefault`, `ToggleOutline`;
  sizes `ToggleSizeDefault`, `ToggleSizeSM`, `ToggleSizeLG`. A `<button
  aria-pressed>`; a default inline `onclick` flips `aria-pressed` (see
  [HTMX integration](#htmx-integration) below).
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
  active, …)` / `TabsContent(tabsID, value, active, …)`. Faithful
  `role="tablist"`/`role="tab"`/`role="tabpanel"` markup; one short
  `tabsSelect` script is emitted once per `Tabs` instance (guarded with
  `if(!window.tabsSelect)`).
- **ToggleGroup** — `ToggleGroup(groupType, variant, size, id, …)` +
  `ToggleGroupItem(groupID, value, variant, size, …)`. `groupType` is
  `ToggleGroupSingle` or `ToggleGroupMultiple`. Items are styled with
  `ToggleClasses` plus join classes; one `toggleGroupClick` script reads the
  parent's `data-type` at click time to handle both modes.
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
  `sliderClamp` script that keeps the fill in sync). Any other length panics.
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
guarded with `if(!window.fn)`. The
script is the native replacement for the React reducer / Radix context that
shadcn relies on. Inline `<script>` bodies are emitted with `html.Script(mx.Raw(...))`
— the same pattern `html.StyleElem` uses for CSS. The `Toggle` default
`onclick` is one inline expression (no `<script>` element); same for
`TabsTrigger` and `ToggleGroupItem`.

### HTMX integration

Toggle, TabsTrigger and ToggleGroupItem all check whether the caller passed
any `hx-*` attribute (the `hasHX` helper in `component.go`). When one is
present, the component **skips** its default `onclick` — htmx is in charge.
The signature is unchanged; opt in by passing `hx.Post(…)` / `hx.Get(…)` /
`hx.Swap(…)` / `hx.Target(…)` from `unger.software/go-mx/hx` alongside the
other attribs:

```go
// Toggle posting its state to the server. The server returns the re-rendered
// button with aria-pressed flipped.
shadcn.Toggle("", "",
    hx.Post("/toggle-bold"), hx.Swap("outerHTML"),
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

The shared `tabsSelect` / `toggleGroupClick` scripts are still emitted by the
root (they are tiny and harmless if no trigger calls them).

### Open / close animations

shadcn's Radix-driven open/close height animations on `CollapsibleContent` and
`AccordionContent` are not reproduced: a native `<details>` snaps open and
closed. They can be brought back in plain CSS with `@starting-style` and
`transition-behavior: allow-discrete`; this package does not emit that CSS.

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
| `:popover-open` pseudo-class   | Radix `data-[state=open]:`              |
| `position-anchor` + `position-area` | Radix Popper / Floating UI positioning |
| `<details name="…">` (Phase 2) | (in nav scenarios where one-open-at-a-time fits without JS) |

Radix `data-[state=*]` selectors are rewritten:

| Native element           | Radix selector             | Native rewrite             |
|--------------------------|----------------------------|----------------------------|
| `[popover]`              | `data-[state=open]:`       | `[&:popover-open]:` or `:popover-open:` (Tailwind v4 variant) |
| popover trigger button   | `data-[state=open]:`       | `aria-expanded:` (`PopoverContent`'s `ontoggle`, or the `menuOpen` script, flips it on toggle) |

- **Popover** — `Popover` / `PopoverTrigger(id, …)` / `PopoverContent(id, side, …)`.
  The shared building block; everything else in Tier 3 reuses its anchor /
  position style helpers. Sides: `PopoverTop`, `PopoverRight`, `PopoverBottom`
  (default), `PopoverLeft`. Empty `""` selects the default. The content's
  default `ontoggle` keeps the trigger's `aria-expanded` in step.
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
  `Sub` / `SubTrigger(subID)` / `SubContent(subID)`. A shared `menuKeyNav`
  inline script handles ArrowUp/Down/Home/End/typeahead/Escape and
  ArrowRight/Left to open/close sub-menus. `menuOpen` (also shared) auto-focuses
  the first item on open and flips the trigger's `aria-expanded` for the
  open-state look.
- **ContextMenu** — same item parts as DropdownMenu, but the Trigger is a
  `<div>` wrapper with `oncontextmenu="contextMenuOpen(event, '{id}')"` and a
  shared `contextMenuOpen` script that prevents the browser's native context
  menu, pixel-positions the popover at the cursor (`top` / `left` in clientX /
  clientY), and shows it. ContextMenuContent carries **no** anchor-positioning
  — see "Cursor-positioned popovers" below.
- **Menubar** — `Menubar` / `MenubarMenu` / `MenubarTrigger(id)` /
  `MenubarContent(id, side)` plus all the item parts. A shared `menubarHover`
  script implements the OS-menubar click-to-switch-without-clicking idiom:
  hovering a trigger while a sibling menu is open closes it and opens this one.
- **NavigationMenu** — `NavigationMenu` / `List` / `Item` / `Trigger(id)` /
  `Content(id, side)` / `Link(active, …)`. The trigger appends a chevron-down
  icon that rotates when the popover opens. shadcn's `NavigationMenuViewport`
  (a shared content area shared across items) and `NavigationMenuIndicator`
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
`position-anchor` / `position-area` style); the shared `contextMenuOpen`
script sets `position: fixed; top: {clientY}px; left: {clientX}px; margin: 0;
position-anchor: none` on the popover before calling `showPopover()`. This
works in every browser that ships the Popover API.

### Inline-script footprint

Each component emits one short `<script>` once per instance, guarded with
`if(!window.fn){…}`. The full list:

| Script               | Components                              | Size  | Wired via |
|----------------------|-----------------------------------------|-------|-----------|
| `tooltipShow/Hide`   | Tooltip                                 | ~2 lines | onmouseover/onmouseout/onfocusin/onfocusout |
| `hoverCardShow/Hide` | HoverCard                               | ~4 lines | same + setTimeout for delays |
| `contextMenuOpen`    | ContextMenu                             | ~2 lines | oncontextmenu |
| `menuKeyNav`         | DropdownMenu / ContextMenu / Menubar / NavigationMenu | ~25 lines | onkeydown on Content |
| `menuOpen`           | same set                                | ~3 lines | ontoggle on Content |
| `menubarHover`       | Menubar                                 | ~8 lines | onmouseenter on Trigger |
| `mxCodeBlockCopy`    | CodeBlockCopyButton                     | ~1 line  | onclick |

All scripts are bundled together with their content via `html.Script(mx.Raw(…))`,
the same pattern `html.StyleElem` uses for raw CSS. None of them are loaded
from a CDN; everything ships inline with the rendered HTML.

### HTMX integration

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
  button (pass your own `DialogClose` children to replace it).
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
- **Command** — `Command` / `CommandInput` / `CommandList` /
  `CommandGroup(heading, …)` / `CommandItem` / `CommandEmpty` /
  `CommandSeparator` / `CommandShortcut`. A filterable command list: one
  shared `commandFilter` script substring-matches each item's text on input,
  hides non-matching items and empty groups, and toggles `CommandEmpty`.
  As in cmdk, one item is selected at a time (`data-selected="true"`, which
  upstream's item classes highlight): the first match after loading and after
  every filter run, then the one moved to with ArrowDown/ArrowUp/Home/End
  (without wrapping) or under the pointer; Enter clicks it, or the first
  link or button inside it. Focus stays in the input, a `combobox` pointing at
  the selected `option` of the `listbox` with `aria-activedescendant`. An item
  with `data-disabled="true"` is dimmed and skipped. As in cmdk, keys are left
  alone during IME composition (`isComposing`, or Safari's `keyCode` 229),
  after an earlier handler's `preventDefault`, and when they come from a link
  or button focused inside an item, which keeps its own activation. Enter in
  the input never submits an enclosing form, also when nothing matches.
  `CommandEmpty` has
  `role="presentation"` and `CommandSeparator` `role="separator"`. Items
  swapped in later (server-side results an htmx swap puts into the
  `CommandList`) are picked up by a `MutationObserver`: a removed selection,
  or one that gets `data-disabled="true"`, moves to the first item, and a
  replaced list is linked to the input again. Enter never activates a
  disabled item. `window.commandFilter.select(item)` selects a visible,
  enabled item from script and scrolls it into view, as cmdk's `value` prop
  does; a `Combobox` selects its picked option with it when the list opens.
  cmdk's fuzzy ranking is not reproduced: the matches keep their order.
- **Combobox** — `Combobox(ComboboxOptions{Name, Options, Selected, …}, …)`.
  Upstream's recipe, a `Popover` whose outline-button trigger
  (`role="combobox"`) shows the picked label and whose content is a
  `Command` of the options with a check on the picked one, made a form
  field. `Options` are `mx.NamedOption`s: the `Value` is submitted under
  `Name`, the `Label()` is listed, searched and shown. A click or Enter
  picks: the trigger label and check move, the popover closes, the focus
  returns to the trigger, and `input`/`change` fire. Opening clears the
  search and selects the picked option; ArrowDown, ArrowUp or a typed
  character on the trigger open it, the character starting the search.
  The value lives in a `<select>` with a single option, laid transparently
  over the trigger, out of the Tab order and hidden from assistive
  technology: unlike a hidden input it takes part in constraint
  validation, so `Required` blocks the submit with the browser's message at
  the trigger, which turns `aria-invalid`. Validation focuses that select,
  which while focused is no longer hidden and takes the trigger's label and
  description; Enter, Space, the arrows or a character open the list from
  there, and Tab reaches the trigger. The search box is no form field: its
  `input`/`change` events stay inside, and Enter in it never submits. A
  form reset returns to `Selected`, a `Selected` the options lack is kept
  as it is, and picking the picked option again unpicks it unless
  `Required`, as in upstream's recipe. An option for `""` stands for no
  selection, such as a "(none)" choice: the trigger shows its label, muted,
  while it is picked, and unpicking picks it. `ID` (default
  `Name`) names the trigger for a `<label for>`, the popover is
  `ID-popover`, so comboboxes with distinct names do not collide. A caller
  class sizes the root (the trigger is full width); a `disabled`, `required`
  or `form` attribute applies to the select that submits the value, an `id`
  attribute is an error (the id is `ID`), and other attributes go to the
  trigger. The popover is as wide as the trigger through
  `anchor-size(width)`. `Placeholder`, `SearchPlaceholder` and `Empty`
  default to `Labels.FormChooseOption`, `ComboboxSearch` and
  `ComboboxEmpty`. In a reflected form, `form:"widget=combobox"` on an
  option field renders it (see `FieldDecider`).
- **Calendar** — `Calendar(month, selected, …)` and the configurable
  `CalendarWith(opts, month, selected, …)`. A single-month grid generated
  server-side with Go's `time` package. A static calendar's days are text,
  as react-day-picker renders them without a mode: the number, and the
  day's ISO 8601 name as screen-reader text, in a table named by its month.
  In select mode (below) they are buttons named by it, in a `role="grid"`
  whose selected gridcells carry `aria-selected`. Either way today's name is
  wrapped in `Labels.CalendarToday` ("Today, %s") and a selected day's in
  `Labels.CalendarSelected` ("%s, selected"), the selected day carries
  `data-selected` for its look, and the month buttons their `aria-label`s
  from `Labels.CalendarPrevious`/`CalendarNext`; days of the adjacent months
  are muted, and only disabled days are faded. `NumberOfMonths` shows months
  side by side, sharing the buttons, the selection and the keys, without the
  adjacent months' days.
  `CalendarOptions` supplies the localization and booking hooks (Go's `time`
  has no locale, and the core module deliberately avoids
  `golang.org/x/text`): `WeekStart` (default `time.Sunday`; set
  `time.Monday` for the ISO/European week), `WeekdayName`, `WeekdayLabel`
  (the full name a screen reader announces for a column), `MonthLabel`,
  `MonthName`, `DayLabel`, and `Disabled` (grey out unavailable/past dates —
  a disabled day is never marked selected). `Today` marks a day with the
  accent background and `aria-current="date"` (an option, not `time.Now()`,
  so the caller picks the zone and the output stays deterministic), and
  `StartMonth`/`EndMonth` disable Previous/Next at the limits.
  **Month navigation.** Without `MonthURL`, Previous/Next are plain buttons
  for the caller to wire (`html.HRef("?month=…")`, `hx.Get`). With
  `MonthURL func(time.Time) string` the calendar loads other months itself:
  Previous/Next, PageUp/PageDown (Shift for a year) and an arrow key past
  the edge of the grid fetch the URL of that month and replace the calendar with the first
  calendar of the response, putting the focus back on the button or on the
  day the keys moved to. The other months render client-side in no way — the
  label and `Disabled` hooks are Go functions — so the handler behind the
  URL renders the calendar with the same options; it need not know the
  picked days, which the script carries over. No htmx is needed (a new
  calendar is `htmx.process`ed when htmx is there). `CaptionLayout`
  (`CalendarCaptionDropdown`, `…DropdownMonths`, `…DropdownYears`) puts
  native month and year `<select>`s in the caption, bounded by
  `StartMonth`/`EndMonth` (react-day-picker's defaults otherwise: from 100
  years back to the end of the current year), each option loading its month
  through `MonthURL`.
  **Select mode.** `Name` turns on react-day-picker's selection modes,
  re-expressed with one small shared script: a hidden input of that name
  carries the picked day as `2006-01-02`, a click or Enter picks a day and
  fires `input`/`change` on that input, the arrow keys and Home/End move the
  focus between enabled days with a single Tab stop, a surrounding popover
  closes, and `CalendarText(name, …)` shows the picked day's `DayLabel` —
  the label of a date picker's trigger. `Mode: CalendarRange` picks a range
  (the first click starts it, the second ends it, upstream's
  `range_start`/`range_middle`/`range_end` look, a second hidden input named
  `EndName`, `RangeEnd` for its current end), `Mode: CalendarMultiple` any
  number of days (one hidden input per day, `Selected` for the current
  ones, `ExcludeDisabled` to keep a range off disabled days). The script's
  `calendarPick(name, date, label)` picks a day from outside the calendar,
  such as a typed date or a preset, and an `<input>` carrying
  `data-calendar-text` shows the pick as its value. `Disabled`,
  `StartMonth` and `EndMonth` only shape the grid in the
  browser, so a handler must check a submitted day against the same rules;
  a disabled selected day keeps its date in the hidden input. The zero-value
  `CalendarOptions` renders exactly what `Calendar` renders.
- **Chart** — `Chart(kind, data, opts, …)` with `ChartBar`, `ChartLine`,
  `ChartArea`, `ChartPie` (a donut with `Donut`), `ChartRadar` and
  `ChartRadial`; pie and radial draw their first series, a slice or ring per
  category colored through `ChartData.CategoryColors` or the theme. Upstream's Chart is a theming layer over Recharts, which
  draws its SVG in the browser; here the SVG is drawn in Go, so a chart is
  plain server-rendered markup with no script. `ChartData` holds the
  categories and the `ChartSeries` (a `Key` naming the `--color-<key>`
  variable, as upstream's ChartConfig does, a `Label`, a `Color` defaulting
  to the theme's `--chart-1…5`, and one value per category). `ChartOptions`
  stacks the bars or areas, picks the curve (`ChartCurveLinear`,
  `ChartCurveMonotone` — Recharts' "monotone", without overshoot —
  `ChartCurveStep`), adds dots and a legend, hides the grid or an axis,
  and formats values and category labels. The value axis takes round steps
  as d3 picks them. The SVG scales through its `viewBox` (Recharts'
  ResponsiveContainer re-expressed) inside an `aspect-video` container;
  each point carries a native `<title>` as its tooltip, or with `Tooltip`
  upstream's ChartTooltip card shows on hovering a category, with CSS alone.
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
- **Toast (Sonner)** — `Toaster(…)`, rendered once per page: a fixed
  bottom-right region plus one script defining a global
  `toast(msg, {description, duration})` to call from any `onclick`. Toasts
  auto-dismiss (default 4000ms). For server-pushed toasts, an HTMX
  out-of-band swap into the Toaster region is the alternative. Sonner's
  swipe-to-dismiss and stacking offsets are not reproduced.
- **Sidebar** — `SidebarProvider` / `Sidebar` / `SidebarTrigger` /
  `SidebarInset` / `SidebarHeader` / `SidebarContent` / `SidebarFooter` /
  `SidebarGroup*` / `SidebarMenu*` / `SidebarSeparator` (~18 parts). The
  expand ↔ icon-collapse state lives in a `data-state` on the wrapper; one
  shared `sidebarToggle` script persists it to the `sidebar_state` cookie,
  restores it on load and binds Cmd/Ctrl+B. `SidebarMenuButton` given an
  `href` is an `<a>`, the navigation link upstream renders with `asChild`.
  The floating/inset variants and the mobile-becomes-Sheet behavior are not
  reproduced.

## Post-restructure components (July 2026)

In July 2026 shadcn/ui moved most utility classes out of its component
sources into named style sheets (`cn-*` classes); the registry this package
transcribed its class strings from is frozen upstream. Components ported
since then reconstruct the full class string per part from the new registry
(component skeleton + the `style-vega.css` rules — see "Upstream restructure
(July 2026)" in `TODOS.md` for the porting guide, and "Upstream sync" there
for the upstream refs each port was last compared against). Same conventions, same
self-contained result; these are the first components sourced that way:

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
  `ButtonGroupSeparator`. Visually joins its direct children through their
  `data-slot` attributes (which every component here emits); works with
  `Button`, `Input`, `Select`, …. `ButtonGroupClasses(orientation)` mirrors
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
  `QuestionnaireError` / `QuestionnaireActions` / `QuestionnairePrevious` /
  `QuestionnaireSkip` / `QuestionnaireNext` / `QuestionnaireSubmit`: one
  question at a time. Upstream keeps every item, the step and the answers in
  a headless React primitive; here each step is a round trip. The
  `<form>` posts the active item's answers plus `questionnaire-item` and
  `questionnaire-action` (`previous`, `next`, `skip`, `submit`, the button
  pressed), and the server answers with the questionnaire re-rendered: the
  same item with a `QuestionnaireError`, or the next one. It works over
  `hx.Post` with an `outerHTML` swap or as a plain form post. The choice
  cards are native radios or checkboxes stretched over the card, which reads
  their state through `has-[>input:checked]:`. An error inside an item marks
  it and its controls invalid and joins its `aria-describedby`. One small
  shared script handles the keys: Enter presses Next (or Submit), never the
  first submit button of the form, and with `QuestionnaireShortcutsLetters`
  or `Numbers` a key checks its choice. Captions are children, not built-in
  English. Unlike upstream, a typed "other" answer does not clear the
  checked choice: both are posted, so give the input a name of its own.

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
consuming application **must run Tailwind v4** over its templates and Go source
(so the class names are discovered) or the components render unstyled. This is
the most common "it doesn't work" cause.
