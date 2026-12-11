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

1. Install Tailwind v4 and its CLI (for the build step only):

   ```bash
   npm install --save-dev tailwindcss@4 @tailwindcss/cli@4
   ```

2. Point Tailwind at the `shadcn` package in your Go module cache. Tailwind v4
   auto-detects your project's own `.go` files, **not** dependencies in the Go
   module cache where the component base classes live. Write a generated
   `shadcn-source.css` (do not commit the machine-local path):

   ```bash
   SHADCN_DIR=$(go list -f '{{.Dir}}' unger.software/go-mx/shadcn)
   test -n "$SHADCN_DIR" && printf '@source "%s";\n' "${SHADCN_DIR//\\//}" > shadcn-source.css
   ```

3. Create `input.css` (note that `internal/shadcntheme/theme.css` already begins
   with `@import "tailwindcss";`, so do not repeat it):

   ```css
   @import "./theme.css";
   @import "./shadcn-source.css";
   ```

4. Compile:

   ```bash
   npx @tailwindcss/cli -i input.css -o public/app.css --minify
   ```

5. Link the compiled stylesheet from your document instead of the CDN script:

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

- **Still unstyled:** Tailwind didn't scan the `shadcn` package. Check that
  `shadcn-source.css` points at the current `go list -m -f '{{.Dir}}'
  unger.software/go-mx` directory, regenerate it after upgrading `go-mx`, and
  re-run the CLI after adding new classes (pass `--watch` during development).
- **`Can't resolve 'tailwindcss'`:** `@tailwindcss/cli` needs the `tailwindcss`
  package installed alongside it (step 1).
- **Colors look wrong / missing:** `theme.css` isn't imported. The components
  reference `--background`, `--primary`, etc.; without the tokens they fall back
  to nothing.

---

## Override or extend a component's classes

Every component carries its own base classes. To add or override, pass
`html.Class("…")` alongside the children — the `shadcn` components merge all
`class` values into one, and **your classes win** any Tailwind conflict.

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
2. Pass `hx.*` attributes from `unger.software/go-mx/hx`:

   ```go
   import "unger.software/go-mx/hx"

   // Server returns the re-rendered button with aria-pressed flipped.
   shadcn.Toggle("", "",
       hx.Post("/toggle-bold"), hx.Swap(hx.SwapOuterHTML),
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

- **Panic on invalid `dialogID`:** the id must be a non-empty string of letters,
  digits, `-`, and `_`. Pass a constant id, never user input — it's interpolated
  into an `onclick` and an `id`. By default (`shadcn.PanicOnInvalidID = true`)
  an invalid id panics when the trigger or content is constructed; set
  `shadcn.PanicOnInvalidID = false` to turn it into a deferred render error
  instead.
- **`Continue` doesn't do anything server-side:** by default it only closes the
  dialog. Add `html.FormAction("/url")` + `html.FormMethodPOST`, or attach
  `html.OnClick`.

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

Several components render built-in UI strings the caller never passes:

- **Navigation, dialogs, and controls:** close buttons (`DialogContent`,
  `SheetContent`), pagination captions and landmarks, breadcrumb and pagination
  ellipses, `Calendar` navigation/caption/day labels, `Carousel` arrows,
  `CodeBlockCopyButton` ("Copy" / "Copied"), `MessageScrollerButton`,
  `NavigationMenu`, `SidebarTrigger`, and `Spinner`.
- **`Combobox`:** search placeholder, empty-state text, and default trigger
  text.
- **Reflected forms (`shadcn.FieldDecider`):** clear checkboxes, date-picker
  placeholder, file-upload notes and progress bar, stored-text problem notes,
  sensitive-field hint, select/enum-set availability notices and placeholders, and
  date/time format hints and validation errors.

All 52 strings live in `shadcn.Labels` (see the
[Labels reference](https://github.com/ungerik/go-mx/blob/main/shadcn/README.md#localization--built-in-labels))
and are read **from the render context**, so language is chosen per request —
not per call site.

### Steps

1. Write the translation once, as a package-level value:

   ```go
   var germanLabels = shadcn.Labels{
       BreadcrumbNav:                  "Brotkrümelnavigation",
       BreadcrumbEllipsis:             "Mehr Einträge",
       CalendarPrevious:               "Zum vorherigen Monat",
       CalendarNext:                   "Zum nächsten Monat",
       CalendarMonth:                  "Monat wählen",
       CalendarYear:                   "Jahr wählen",
       CalendarToday:                  "Heute, %s",
       CalendarSelected:               "%s, ausgewählt",
       CarouselPrevious:               "Vorheriges Bild",
       CarouselNext:                   "Nächstes Bild",
       ComboboxSearch:                 "Suchen…",
       ComboboxEmpty:                  "Keine Treffer.",
       CodeBlockCopy:                  "Kopieren",
       CodeBlockCopied:                "Kopiert",
       DialogClose:                    "Schließen",
       NavigationMenuNav:              "Hauptnavigation",
       MessageScrollerButton:          "Zum Ende scrollen",
       MessageScrollerStartButton:     "Zum Anfang scrollen",
       PaginationNav:                  "Seitennummerierung",
       PaginationPrevious:             "Zurück",
       PaginationNext:                 "Weiter",
       PaginationPreviousPage:         "Zur vorherigen Seite",
       PaginationNextPage:             "Zur nächsten Seite",
       PaginationEllipsis:             "Mehr Seiten",
       SidebarTrigger:                 "Seitenleiste umschalten",
       Spinner:                        "Lädt",
       FormClear:                      "leeren",
       FormPickDate:                   "Datum wählen",
       FormClearField:                 "%s leeren",
       FormValueNotAvailable:          "(aktueller Wert nicht verfügbar)",
       FormValueRemovedOnSave:         "Der aktuelle Wert wird beim Speichern entfernt.",
       FormChooseOption:               "Auswählen…",
       FormNoSelection:                "(keine)",
       FormValuesNotAvailable:         "(einige aktuelle Werte sind nicht verfügbar und werden beim Speichern entfernt)",
       FormValuesNotAvailableReadonly: "(einige aktuelle Werte sind nicht verfügbar)",
       FormExpectedFormat:             "Erwartetes Format:",
       FormInvalidFormat:              "Nicht im erwarteten Format:",
       FormStoredFile:                 "Aktuelle Datei: %s",
       FormStoredFileUnnamed:          "Eine Datei ist gespeichert.",
       FormKeepStoredFile:             "Leer lassen, um sie zu behalten.",
       FormUploadProgress:             "Upload-Fortschritt",
       FormKeepStoredValue:            "Leer lassen, um den aktuellen Wert zu behalten.",
       FormTextNUL:                    "Der gespeicherte Text enthält ein NUL-Zeichen (als \uFFFD angezeigt); unverändertes Speichern behält ihn bei.",
       FormTextInvalidUTF8:            "Der gespeicherte Text ist kein gültiges UTF-8 (als \uFFFD angezeigt); unverändertes Speichern behält ihn bei.",
       FormTextLineBreak:              "Der gespeicherte Text enthält Zeilenumbrüche, die dieses Feld nicht anzeigen kann; unverändertes Speichern behält ihn bei.",
       FormDateFormat:                 "JJJJ-MM-TT",
       FormDateTimeFormat:             "JJJJ-MM-TTTHH:MM",
       FormTimeFormat:                 "HH:MM",
       FormDateTimeNotInFormat:        "Nicht im Format %s",
       FormDateTimeTooEarly:           "Früher als %s",
       FormDateTimeTooLate:            "Später als %s",
       FormDateTimeOutsideRange:       "Nicht zwischen %s und %s",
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
Date and time validation errors are translatable via `FormDateTime*` in
`shadcn.Labels`, while core `mx` validation messages (such as `"required"`)
remain English.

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

For a whole site, `cmd/shadcn-gallery` does exactly this with its `-out` flag
(see [its source](https://github.com/ungerik/go-mx/tree/main/cmd/shadcn-gallery)).
Its pages use relative links, so the output works under any URL sub-path (such
as GitHub Pages project sites) and when opened directly from disk.

### Verification

Open the written `index.html` directly in a browser (or serve the directory). The
markup matches what the server would send, because it's the same `Render` call.
