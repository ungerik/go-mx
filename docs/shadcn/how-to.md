---
title: shadcn how-to guides
---

# shadcn how-to guides

Task-oriented recipes. Each assumes you've done the
[tutorial](tutorial.html) or are already comfortable rendering a go-mx page.

- [Set up Tailwind v4 for production](#set-up-tailwind-v4-for-production)
- [Override or extend a component's classes](#override-or-extend-a-components-classes)
- [Wire a component to htmx](#wire-a-component-to-htmx)
- [Build a confirm dialog](#build-a-confirm-dialog)
- [Give a non-button the button look](#give-a-non-button-the-button-look)
- [Serve the built-in labels in another language](#serve-the-built-in-labels-in-another-language)
- [Export a page to static HTML](#export-a-page-to-static-html)

---

## Set up Tailwind v4 for production

The CDN build from the tutorial recompiles in the browser on every load. For
production, compile a static CSS file once with the Tailwind v4 CLI. This is the
single most common "my components are unstyled" fix.

### Prerequisites

- Node.js (only to run the Tailwind CLI; your app stays pure Go)
- A `theme.css` with the shadcn tokens (see the tutorial)

### Steps

1. Create `input.css`:

   ```css
   @import "tailwindcss";
   @import "./theme.css";
   ```

2. Compile, scanning your project for the classes the Go components emit:

   ```bash
   npx @tailwindcss/cli@4 -i input.css -o public/app.css --minify
   ```

   Tailwind v4 auto-detects source files in the project (including your `.go`
   files), so the class names baked into the components are discovered.

3. Link the compiled stylesheet from your document instead of the CDN script:

   ```go
   page := &html.Document{
       Title:        "My app",
       Stylesheets:  []string{"/app.css"},
       BodyChildren: mx.Components{body},
   }
   ```

   Serve `public/` as static files (`http.FileServer`).

### Verification

Load a page with a `shadcn.Button` on it. It should be fully styled with **no**
flash of unstyled content (the CSS is precompiled, not compiled in the browser).

### Troubleshooting

- **Still unstyled:** the CLI didn't see your classes. Make sure you run it from
  the project root so it scans your `.go` files, and re-run it after adding new
  components (it's a build step, not a watcher, unless you pass `--watch`).
- **Colors look wrong / missing:** `theme.css` isn't imported. The components
  reference `--background`, `--primary`, etc.; without the tokens they fall back
  to nothing.

---

## Override or extend a component's classes

Every component carries its own base classes. To add or override, pass
`html.Class("…")` alongside the children — go-mx merges all `class` values into
one, and **your classes win** any Tailwind conflict.

```go
// Add layout classes:
shadcn.Button(shadcn.ButtonDefault, shadcn.SizeDefault, html.Class("w-full"), "Save")

// Override a base class — your rounded-none beats the component's rounded-md:
shadcn.Input(html.Class("rounded-none"), html.Type("text"))
```

For computed or conditional classes (go-mx attributes have no `clsx`-style object
form), build the string yourself with `Cn` and pass the result:

```go
cls := shadcn.Cn(
    "transition-colors",
    map[string]bool{"bg-destructive text-white": hasError},
)
shadcn.Card(html.Class(cls), /* … */)
```

`Cn` flattens its arguments and resolves Tailwind conflicts (later wins), exactly
like shadcn/ui's `cn`.

### Verification

Inspect the rendered element: there is exactly **one** `class` attribute, and
your override appears in place of the base class it conflicts with.

---

## Wire a component to htmx

`Toggle`, `TabsTrigger`, and `ToggleGroupItem` ship a default inline `onclick`
that flips their state client-side. If you pass **any** `hx-*` attribute, the
component drops that default and lets [htmx](https://htmx.org) drive instead — the
signature is unchanged.

### Steps

1. Load htmx in your document `<head>` (CDN or self-hosted).
2. Pass `hx.*` attributes from `github.com/ungerik/go-mx/hx`:

   ```go
   import "github.com/ungerik/go-mx/hx"

   // Server returns the re-rendered button with aria-pressed flipped.
   shadcn.Toggle("", "",
       hx.Post("/toggle-bold"), hx.Swap("outerHTML"),
       "Bold",
   )
   ```

3. On the server, handle the route and return the re-rendered component.

### Verification

Click the toggle with htmx loaded: a network request fires to your endpoint and
the swapped-in markup replaces the button. Without any `hx-*` attribute, the same
`Toggle` flips `aria-pressed` purely client-side.

### Troubleshooting

- **Both the default onclick *and* htmx fire:** you passed the `hx-*` attribute as
  a raw string the component doesn't recognize as `hx-*`. Use the `hx` package
  helpers so the opt-out detection (`hasHX`) sees them.

---

## Build a confirm dialog

`AlertDialog` uses the native HTML `<dialog>` element — no JavaScript framework.
The trigger and content are linked by a developer-chosen id string, not by DOM
nesting.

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

### Verification

Click the trigger: a centered modal opens in the browser's top layer with a dimmed
backdrop. `Cancel` and `Continue` both close it (they're submit buttons inside a
`<form method="dialog">`) and set `dialog.returnValue` to `"cancel"` / `"confirm"`.

### Troubleshooting

- **Panic at startup:** the `dialogID` must be a non-empty string of letters,
  digits, `-`, and `_`. Pass a constant id, never user input — it's interpolated
  into an `onclick` and an `id`.
- **`Continue` doesn't do anything server-side:** by default it only closes the
  dialog. Add `html.Attrib("formaction", "/url")` + `html.FormMethodPOST`, or
  attach `html.OnClick`.

---

## Give a non-button the button look

`ButtonClasses(variant, size)` returns just the merged class string — the
equivalent of shadcn/ui's exported `buttonVariants`. Use it to style any element
like a button (a link, an `AlertDialogTrigger`) without nesting a real
`<button>`.

```go
html.A(html.HRef("/dashboard"),
    html.Class(shadcn.ButtonClasses(shadcn.ButtonDefault, shadcn.SizeDefault)),
    "Open dashboard",
)
```

`BadgeClasses(variant)` and `ToggleClasses(variant, size)` do the same for badges
and toggles.

### Verification

The `<a>` renders with the full button styling but is still a link
(right-click → open in new tab works), and there's no invalid `<button>`-inside-a
control.

---

## Serve the built-in labels in another language

A few components render text the caller never passes: the close button inside
`DialogContent` / `SheetContent`, the `PaginationPrevious` / `PaginationNext`
captions, the breadcrumb and pagination ellipsis screen-reader text, the
`MessageScrollerButton` text (also of the scroll-to-start button), the
`Calendar` day names for today and a selected day, and the default
`aria-label`s of `Breadcrumb`,
`NavigationMenu`, `Pagination`, the `Calendar` month buttons and caption
dropdowns,
`CarouselPrevious`, `CarouselNext`, `CodeBlockCopyButton` (with its "Copied"
state), `SidebarTrigger` and `Spinner`. A `Combobox` adds its "Search…"
placeholder, its "No results found." text and, with nothing picked, the
"Choose…" of its trigger. Reflected forms add the clear checkbox on a nullable or optional
sensitive field, the "Pick a date" placeholder of a `widget=datepicker` field,
the upload progress bar of a file input, the note under stored text an input
cannot show unchanged, the
disabled placeholder a select shows when the current value is not in its option
list and the note below it where saving removes that value, the "Choose…" and "(none)" options on a select (or a `widget=combobox` field) with no empty choice, the
note an enum-set shows when stored members are hidden by the current list, and
the "Expected format:" hint under a date or time field whose stored text the
picker cannot show ("Not in the expected format:" when that text is invalid).

Those strings live in `shadcn.Labels` and are read **from the render context**,
so the language is chosen per request — not per call site.

### Steps

1. Write the translation once, as a package-level value:

   ```go
   var germanLabels = shadcn.Labels{
       BreadcrumbNav:                  "Brotkrümelnavigation",
       BreadcrumbEllipsis:             "Mehr Einträge",
       CalendarPrevious:               "Zum vorherigen Monat",
       CalendarNext:                   "Zum nächsten Monat",
       CarouselPrevious:               "Vorheriges Bild",
       CarouselNext:                   "Nächstes Bild",
       ComboboxSearch:                 "Suchen…",
       ComboboxEmpty:                  "Keine Treffer.",
       CodeBlockCopy:                  "Kopieren",
       CodeBlockCopied:                "Kopiert",
       DialogClose:                    "Schließen",
       MessageScrollerButton:          "Zum Ende scrollen",
       NavigationMenuNav:              "Hauptnavigation",
       PaginationNav:                  "Seitennummerierung",
       PaginationPrevious:             "Zurück",
       PaginationNext:                 "Weiter",
       PaginationPreviousPage:         "Zur vorherigen Seite",
       PaginationNextPage:             "Zur nächsten Seite",
       PaginationEllipsis:             "Mehr Seiten",
       SidebarTrigger:                 "Seitenleiste umschalten",
       Spinner:                        "Lädt",
       FormClear:                      "leeren",
       FormClearField:                 "%s leeren",
       FormValueNotAvailable:          "(aktueller Wert nicht verfügbar)",
       FormValueRemovedOnSave:         "Der aktuelle Wert wird beim Speichern entfernt.",
       FormChooseOption:               "Auswählen…",
       FormNoSelection:                "(keine)",
       FormValuesNotAvailable:         "(einige aktuelle Werte sind nicht verfügbar und werden beim Speichern entfernt)",
       FormValuesNotAvailableReadonly: "(einige aktuelle Werte sind nicht verfügbar)",
       FormExpectedFormat:             "Erwartetes Format:",
       FormInvalidFormat:              "Nicht im erwarteten Format:",
   }
   ```

   A field you leave empty falls back to the matching `shadcn.DefaultLabels`
   field and then to the package's built-in English, so a partial translation
   renders a default rather than an empty label — an empty `aria-label` would
   strip the accessible name off the control. Translate the whole struct to
   avoid mixed-language output.

2. Install it per request in a middleware:

   ```go
   func withLabels(next http.Handler) http.Handler {
       return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
           labels := shadcn.DefaultLabels
           if strings.HasPrefix(r.URL.Path, "/de/") {
               labels = germanLabels
           }
           ctx := shadcn.ContextWithLabels(r.Context(), labels)
           if strings.HasPrefix(r.URL.Path, "/de/") {
               // The reflected form's own texts (submit caption,
               // generic error, row buttons) come from the core package.
               ctx = mx.ContextWithFormTexts(ctx, mx.FormTexts{
                   Submit:          "Speichern",
                   Error:           "Das Formular konnte nicht gespeichert werden.",
                   RetypeSensitive: "Ein verborgener Wert wird nicht erneut angezeigt: bitte vor dem Speichern noch einmal eingeben.",
                   AddRow:          "Zeile hinzufügen",
                   RemoveRow:       "Entfernen",
                   NoRows:          "Keine",
               })
           }
           next.ServeHTTP(w, r.WithContext(ctx))
       })
   }
   ```

3. Set the matching `lang` on the page so assistive tech and search engines
   agree with the labels (WCAG 3.1.1):

   ```go
   html.Document{Lang: "de", /* … */}
   ```

No component call site changes. If your whole app is single-language, skip the
middleware and assign `shadcn.DefaultLabels = germanLabels` at startup instead,
and `mx.DefaultFormTexts` for a reflected form's own texts —
do it during initialization, before the first render, and a partial assignment
is safe because unset fields still fall through to the built-in English.

### Verification

Render a `shadcn.DialogContent("dlg")` with the German context and check the
output contains `<span class="sr-only">Schließen</span>`. Render the *same*
element with a plain `context.Background()` and it is `Close` again — proof the
language is resolved at render time, not at construction.

### Troubleshooting

**A label still renders in English.** That field of your `Labels` is unset and
fell back to `shadcn.DefaultLabels`. Fill it in.

**A form's submit button or row buttons are still English.** Those are not
`Labels` but `mx.FormTexts`, installed with `mx.ContextWithFormTexts` (step 2).
A field's validation messages, such as "required", are not translatable yet.

**`Calendar` is still English.** Weekday and month names need locale data Go's
`time` package does not carry, so they are not part of `Labels`. Use
`shadcn.CalendarWith(shadcn.CalendarOptions{WeekStart: time.Monday,
WeekdayName: …, WeekdayLabel: …, MonthLabel: …, MonthName: …, DayLabel: …},
month, selected)` instead (`MonthName` names the months of the caption
dropdowns).

**One control needs a name the translation cannot know.** Pass your own
`html.Attrib("aria-label", …)`; a caller-supplied attribute still wins over the
context label.

---

## Export a page to static HTML

Any `Component` or `*html.Document` renders to a string or file — useful for
static-site output, snapshots, or email.

```go
var buf strings.Builder
w := mx.NewCheckedWriter(&buf).WithIndent("", "  ")
if err := page.Render(context.Background(), w); err != nil {
    log.Fatal(err)
}
os.WriteFile("index.html", []byte(buf.String()), 0o644)
```

For a whole site, the `cmd/shadcn-gallery` command does exactly this with its
`-out` flag — see
[its source](https://github.com/ungerik/go-mx/tree/main/cmd/shadcn-gallery) for a
worked example, whose pages link to each other relatively, so they work under
any URL sub-path (like GitHub Pages project pages) and opened from disk.

### Verification

Open the written `index.html` directly in a browser (or serve the directory). The
markup matches what the server would send, because it's the same `Render` call.
