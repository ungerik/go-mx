package shadcn

import (
	"context"
	"database/sql"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// renderWith renders a component with ctx and a double-quote CheckedWriter,
// failing the test on any render error. It is the [render] variant used to
// prove that the built-in labels are resolved from the render context.
func renderWith(t *testing.T, ctx context.Context, c mx.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(ctx, mx.NewCheckedWriter(&b)); err != nil {
		t.Fatalf("render error: %v\npartial output:\n%s", err, b.String())
	}
	return b.String()
}

// germanLabels is a fully translated [Labels] used to prove that every
// built-in string is reachable. It must stay complete: an unset field would
// silently fall back to the English DefaultLabels instead of failing loudly,
// which is what TestLabelsFieldsAllCovered checks.
var germanLabels = Labels{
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
	MessageScrollerButton:          "Zum Ende scrollen",
	MessageScrollerStartButton:     "Zum Anfang scrollen",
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
	FormTextNUL:                    "Der gespeicherte Text enthält ein NUL-Zeichen.",
	FormTextInvalidUTF8:            "Der gespeicherte Text ist kein gültiges UTF-8.",
	FormTextLineBreak:              "Der gespeicherte Text enthält Zeilenumbrüche.",
	FormDateFormat:                 "JJJJ-MM-TT",
	FormDateTimeFormat:             "JJJJ-MM-TTTHH:MM",
	FormTimeFormat:                 "HH:MM Uhr",
	FormDateTimeNotInFormat:        "Nicht im Format %s",
	FormDateTimeTooEarly:           "Früher als %s",
	FormDateTimeTooLate:            "Später als %s",
	FormDateTimeOutsideRange:       "Nicht zwischen %s und %s",
}

// labelCase pairs a component that renders built-in strings with the exact
// output fragments it must show without configured Labels (english) and with
// [germanLabels] installed (german). The fragments are full attributes or
// text runs rather than bare words so that an assertion cannot be satisfied by
// an unrelated part of the markup such as the data-slot name.
type labelCase struct {
	name    string
	comp    func() mx.Component
	fields  []string // Labels fields this case exercises
	english []string
	german  []string
	// wrapCtx decorates the render context for cases that need more than
	// Labels in it — the reflected select reads its per-request option list
	// from the context too.
	wrapCtx func(context.Context) context.Context
}

// labelCases covers every component of this package that renders a
// user-visible string the caller did not pass. TestLabelsFieldsAllCovered
// fails if a [Labels] field is not listed by any case here.
var labelCases = []labelCase{
	{
		name: "Breadcrumb", comp: func() mx.Component { return Breadcrumb() },
		fields:  []string{"BreadcrumbNav"},
		english: []string{`aria-label="breadcrumb"`},
		german:  []string{`aria-label="Brotkrümelnavigation"`},
	}, {
		name: "BreadcrumbEllipsis", comp: func() mx.Component { return BreadcrumbEllipsis() },
		fields:  []string{"BreadcrumbEllipsis"},
		english: []string{`class="sr-only">More<`},
		german:  []string{`class="sr-only">Mehr Einträge<`},
	}, {
		name: "Calendar", comp: func() mx.Component { return Calendar(time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC), time.Time{}) },
		fields:  []string{"CalendarPrevious", "CalendarNext"},
		english: []string{`aria-label="Go to the previous month"`, `aria-label="Go to the next month"`},
		german:  []string{`aria-label="Zum vorherigen Monat"`, `aria-label="Zum nächsten Monat"`},
	}, {
		name: "CalendarDropdownCaption", comp: func() mx.Component {
			return CalendarWith(CalendarOptions{CaptionLayout: CalendarCaptionDropdown}, time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC), time.Time{})
		},
		fields:  []string{"CalendarMonth", "CalendarYear"},
		english: []string{`aria-label="Choose the Month"`, `aria-label="Choose the Year"`},
		german:  []string{`aria-label="Monat wählen"`, `aria-label="Jahr wählen"`},
	}, {
		name: "CalendarDayNames", comp: func() mx.Component {
			june := func(day int) time.Time { return time.Date(2026, time.June, day, 0, 0, 0, 0, time.UTC) }
			return CalendarWith(CalendarOptions{Name: "due", Today: june(10)}, june(1), june(14))
		},
		fields: []string{"CalendarToday", "CalendarSelected"},
		english: []string{`aria-label="Today, 2026-06-10"`, `aria-label="2026-06-14, selected"`,
			`data-today-label="Today, %s"`, `data-selected-label="%s, selected"`},
		german: []string{`aria-label="Heute, 2026-06-10"`, `aria-label="2026-06-14, ausgewählt"`,
			`data-today-label="Heute, %s"`, `data-selected-label="%s, ausgewählt"`},
	}, {
		name: "CarouselPrevious", comp: func() mx.Component { return CarouselPrevious() },
		fields:  []string{"CarouselPrevious"},
		english: []string{`aria-label="Previous slide"`},
		german:  []string{`aria-label="Vorheriges Bild"`},
	}, {
		name: "CarouselNext", comp: func() mx.Component { return CarouselNext() },
		fields:  []string{"CarouselNext"},
		english: []string{`aria-label="Next slide"`},
		german:  []string{`aria-label="Nächstes Bild"`},
	}, {
		name: "CodeBlockCopyButton", comp: func() mx.Component { return CodeBlockCopyButton("x") },
		fields:  []string{"CodeBlockCopy", "CodeBlockCopied"},
		english: []string{`aria-label="Copy"`, `data-copy-label="Copy"`, `data-copied-label="Copied"`},
		german:  []string{`aria-label="Kopieren"`, `data-copy-label="Kopieren"`, `data-copied-label="Kopiert"`},
	}, {
		name: "Combobox", comp: func() mx.Component { return Combobox(ComboboxOptions{Name: "account"}) },
		fields:  []string{"ComboboxSearch", "ComboboxEmpty", "FormChooseOption"},
		english: []string{`placeholder="Search…"`, `>No results found.</div>`, `data-placeholder="Choose…"`, `>Choose…</span>`},
		german:  []string{`placeholder="Suchen…"`, `>Keine Treffer.</div>`, `data-placeholder="Auswählen…"`, `>Auswählen…</span>`},
	}, {
		name: "DialogContent", comp: func() mx.Component { return DialogContent("dlg") },
		fields:  []string{"DialogClose"},
		english: []string{`class="sr-only">Close<`},
		german:  []string{`class="sr-only">Schließen<`},
	}, {
		name: "SheetContent", comp: func() mx.Component { return SheetContent("sht", SheetRight) },
		fields:  []string{"DialogClose"},
		english: []string{`class="sr-only">Close<`},
		german:  []string{`class="sr-only">Schließen<`},
	}, {
		name: "ToastClose", comp: func() mx.Component { return ToastClose() },
		fields:  []string{"DialogClose"},
		english: []string{`aria-label="Close"`},
		german:  []string{`aria-label="Schließen"`},
	}, {
		name: "MessageScrollerButton", comp: func() mx.Component {
			return mx.Components{MessageScrollerButton("", ""), MessageScrollerButton("", "", MessageScrollerStart)}
		},
		fields:  []string{"MessageScrollerButton", "MessageScrollerStartButton"},
		english: []string{`class="sr-only">Scroll to end<`, `class="sr-only">Scroll to start<`},
		german:  []string{`class="sr-only">Zum Ende scrollen<`, `class="sr-only">Zum Anfang scrollen<`},
	}, {
		name: "NavigationMenu", comp: func() mx.Component { return NavigationMenu() },
		fields:  []string{"NavigationMenuNav"},
		english: []string{`aria-label="Main"`},
		german:  []string{`aria-label="Hauptnavigation"`},
	}, {
		name: "Pagination", comp: func() mx.Component { return Pagination() },
		fields:  []string{"PaginationNav"},
		english: []string{`aria-label="pagination"`},
		german:  []string{`aria-label="Seitennummerierung"`},
	}, {
		name: "PaginationPrevious", comp: func() mx.Component { return PaginationPrevious() },
		fields:  []string{"PaginationPreviousPage", "PaginationPrevious"},
		english: []string{`aria-label="Go to previous page"`, `>Previous<`},
		german:  []string{`aria-label="Zur vorherigen Seite"`, `>Zurück<`},
	}, {
		name: "PaginationNext", comp: func() mx.Component { return PaginationNext() },
		fields:  []string{"PaginationNextPage", "PaginationNext"},
		english: []string{`aria-label="Go to next page"`, `>Next<`},
		german:  []string{`aria-label="Zur nächsten Seite"`, `>Weiter<`},
	}, {
		name: "PaginationEllipsis", comp: func() mx.Component { return PaginationEllipsis() },
		fields:  []string{"PaginationEllipsis"},
		english: []string{`class="sr-only">More pages<`},
		german:  []string{`class="sr-only">Mehr Seiten<`},
	}, {
		name: "SidebarTrigger", comp: func() mx.Component { return SidebarTrigger() },
		fields:  []string{"SidebarTrigger"},
		english: []string{`aria-label="Toggle Sidebar"`},
		german:  []string{`aria-label="Seitenleiste umschalten"`},
	}, {
		name: "SidebarRail", comp: func() mx.Component { return SidebarRail() },
		fields:  []string{"SidebarTrigger"},
		english: []string{`aria-label="Toggle Sidebar"`, `title="Toggle Sidebar"`},
		german:  []string{`aria-label="Seitenleiste umschalten"`, `title="Seitenleiste umschalten"`},
	}, {
		name: "Spinner", comp: func() mx.Component { return Spinner() },
		fields:  []string{"Spinner"},
		english: []string{`aria-label="Loading"`},
		german:  []string{`aria-label="Lädt"`},
	}, {
		// The reflected-form strings are built-in labels too: the caller
		// never passes them, so before Labels they were English-only in an
		// otherwise translated form.
		name: "FormDatePickerPlaceholder", comp: func() mx.Component {
			v := reflect.ValueOf(&datePickerForm{}).Elem()
			field, _ := v.Type().FieldByName("Optional")
			return FieldDecider("Optional", field, v.FieldByName("Optional")).Render("Optional", field, v.FieldByName("Optional"), nil)
		},
		fields:  []string{"FormPickDate"},
		english: []string{`>Pick a date</span>`},
		german:  []string{`>Datum wählen</span>`},
	}, {
		name: "FormTextProblems", comp: func() mx.Component {
			type record struct {
				NUL   sql.NullString
				Bytes sql.Null[[]byte]
				Lines sql.NullString
			}
			r := &record{
				NUL:   sql.NullString{String: "a\x00b", Valid: true},
				Bytes: sql.Null[[]byte]{V: []byte{0xff}, Valid: true},
				Lines: sql.NullString{String: "k1\nk2", Valid: true},
			}
			v := reflect.ValueOf(r).Elem()
			var comps mx.Components
			for _, name := range []string{"NUL", "Bytes", "Lines"} {
				field, _ := v.Type().FieldByName(name)
				comps = append(comps, FieldDecider(mx.FieldPath(name), field, v.FieldByName(name)).Render(mx.FieldPath(name), field, v.FieldByName(name), nil))
			}
			return comps
		},
		fields:  []string{"FormTextNUL", "FormTextInvalidUTF8", "FormTextLineBreak"},
		english: []string{`>The stored text holds a NUL character, shown as`, `>The stored text is not valid UTF-8, shown as`, `>The stored text holds line breaks this input cannot show;`},
		german:  []string{`>Der gespeicherte Text enthält ein NUL-Zeichen.<`, `>Der gespeicherte Text ist kein gültiges UTF-8.<`, `>Der gespeicherte Text enthält Zeilenumbrüche.<`},
	}, {
		name: "FormClearControl", comp: func() mx.Component { return clearControl(mx.FieldPath("Optional"), "Optional", false) },
		fields:  []string{"FormClear", "FormClearField"},
		english: []string{`text-sm">clear<`, `aria-label="clear Optional"`},
		german:  []string{`text-sm">leeren<`, `aria-label="Optional leeren"`},
	}, {
		name: "FormSelectOutOfListPlaceholder", comp: requiredOutOfListSelect,
		fields:  []string{"FormValueNotAvailable"},
		english: []string{`selected="selected">(current value not available)<`},
		german:  []string{`selected="selected">(aktueller Wert nicht verfügbar)<`},
		wrapCtx: func(ctx context.Context) context.Context {
			return context.WithValue(ctx, shadcnPartnersKey{},
				[]mx.NamedOption{{Name: "Partner One", Value: "p1"}})
		},
	}, {
		name: "FormSelectOutOfListRemoved", comp: outOfListSelect,
		fields:  []string{"FormValueRemovedOnSave"},
		english: []string{`>The current value is removed when you save.<`},
		german:  []string{`>Der aktuelle Wert wird beim Speichern entfernt.<`},
		wrapCtx: func(ctx context.Context) context.Context {
			return context.WithValue(ctx, shadcnPartnersKey{},
				[]mx.NamedOption{{Name: "Partner One", Value: "p1"}})
		},
	}, {
		name: "FormChooseOption", comp: requiredEmptySelect,
		fields:  []string{"FormChooseOption"},
		english: []string{`selected="selected">Choose…<`},
		german:  []string{`selected="selected">Auswählen…<`},
		wrapCtx: func(ctx context.Context) context.Context {
			return context.WithValue(ctx, shadcnPartnersKey{},
				[]mx.NamedOption{{Name: "Partner One", Value: "p1"}})
		},
	}, {
		name: "FormNoSelection", comp: optionalEmptySelect,
		fields:  []string{"FormNoSelection"},
		english: []string{`selected="selected">(none)<`},
		german:  []string{`selected="selected">(keine)<`},
		wrapCtx: func(ctx context.Context) context.Context {
			return context.WithValue(ctx, shadcnPartnersKey{},
				[]mx.NamedOption{{Name: "Partner One", Value: "p1"}})
		},
	}, {
		name:    "FormValuesNotAvailable",
		comp:    enumSetWithHiddenMember,
		fields:  []string{"FormValuesNotAvailable"},
		english: []string{">(some current values are not available and are removed when you save)<"},
		german:  []string{">(einige aktuelle Werte sind nicht verfügbar und werden beim Speichern entfernt)<"},
	}, {
		name:    "FormValuesNotAvailableReadonly",
		comp:    readonlyEnumSetWithHiddenMember,
		fields:  []string{"FormValuesNotAvailableReadonly"},
		english: []string{">(some current values are not available)<"},
		german:  []string{">(einige aktuelle Werte sind nicht verfügbar)<"},
	}, {
		name:    "FormExpectedFormat",
		comp:    dateStructWithOwnText,
		fields:  []string{"FormExpectedFormat"},
		english: []string{">Expected format: YYYY-MM-DD<", `placeholder="YYYY-MM-DD"`},
		german:  []string{">Erwartetes Format: JJJJ-MM-TT<", `placeholder="JJJJ-MM-TT"`},
	}, {
		name:    "FormInvalidFormat",
		comp:    dateWithStoredText,
		fields:  []string{"FormInvalidFormat"},
		english: []string{">Not in the expected format: YYYY-MM-DD<"},
		german:  []string{">Nicht im erwarteten Format: JJJJ-MM-TT<"},
	}, {
		name: "FormStoredFile",
		comp: func() mx.Component {
			return shadcnFile(mx.FieldPath("Scan"), reflect.ValueOf("scan.pdf"), mx.FormTag{}, nil)
		},
		fields:  []string{"FormStoredFile", "FormKeepStoredFile", "FormUploadProgress"},
		english: []string{">Current file: scan.pdf Leave empty to keep it.<", `aria-label="Upload progress"`},
		german:  []string{">Aktuelle Datei: scan.pdf Leer lassen, um sie zu behalten.<", `aria-label="Upload-Fortschritt"`},
	}, {
		name: "FormStoredFileUnnamed",
		comp: func() mx.Component {
			return shadcnFile(mx.FieldPath("Scan"), reflect.ValueOf([]byte("%PDF")), mx.FormTag{Readonly: true}, nil)
		},
		fields:  []string{"FormStoredFileUnnamed"},
		english: []string{">A file is stored.<"},
		german:  []string{">Eine Datei ist gespeichert.<"},
	}, {
		name: "FormKeepStoredValue",
		comp: func() mx.Component {
			type form struct {
				Token string `form:"sensitive"`
			}
			f := &form{Token: "secret"}
			v := reflect.ValueOf(f).Elem()
			field := v.Type().Field(0)
			return FieldDecider("Token", field, v.Field(0)).Render("Token", field, v.Field(0), nil)
		},
		fields:  []string{"FormKeepStoredValue"},
		english: []string{">Leave blank to keep the current value.<"},
		german:  []string{">Leer lassen, um den aktuellen Wert zu behalten.<"},
	}, {
		name: "FormDateTimeNotInFormat",
		comp: func() mx.Component {
			return dateTimeErrors(
				mx.DateTimeFormatError(mx.FormTag{Widget: "date"}, "x"),
				mx.DateTimeFormatError(mx.FormTag{Widget: "datetime"}, "x"),
				mx.DateTimeFormatError(mx.FormTag{Widget: "time"}, "x"),
			)
		},
		fields:  []string{"FormDateTimeNotInFormat", "FormDateFormat", "FormDateTimeFormat", "FormTimeFormat"},
		english: []string{">Not in the format YYYY-MM-DD<", ">Not in the format YYYY-MM-DDTHH:MM<", ">Not in the format HH:MM<"},
		german:  []string{">Nicht im Format JJJJ-MM-TT<", ">Nicht im Format JJJJ-MM-TTTHH:MM<", ">Nicht im Format HH:MM Uhr<"},
	}, {
		name: "FormDateTimeRange",
		comp: func() mx.Component {
			day := mx.FormTag{Widget: "date", Min: "2026-01-01", Max: "2026-12-31"}
			night := mx.FormTag{Widget: "time", Min: "22:00", Max: "06:00"}
			return dateTimeErrors(
				mx.CheckDateTimeRange(day, "x", time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)),
				mx.CheckDateTimeRange(day, "x", time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC)),
				mx.CheckDateTimeRange(night, "x", time.Date(0, 1, 1, 12, 0, 0, 0, time.UTC)),
			)
		},
		fields:  []string{"FormDateTimeTooEarly", "FormDateTimeTooLate", "FormDateTimeOutsideRange"},
		english: []string{">Earlier than 2026-01-01<", ">Later than 2026-12-31<", ">Not between 22:00 and 06:00<"},
		german:  []string{">Früher als 2026-01-01<", ">Später als 2026-12-31<", ">Nicht zwischen 22:00 und 06:00<"},
	},
}

// dateTimeErrors renders errs as the errors of a field.
func dateTimeErrors(errs ...error) mx.Component {
	parts, _ := appendFieldErrors(nil, nil, "Due", errs)
	return mx.Components{html.Div(parts...)}
}

// dateStructWithOwnText builds a reflected date field holding a date
// struct whose own text a date input cannot show but which reads it back,
// the way to reach the plain FormExpectedFormat hint.
func dateStructWithOwnText() mx.Component {
	type draftForm struct {
		Due looseDay `form:"widget=date"`
	}
	s := &draftForm{Due: looseDay{2026, 7, 6}}
	v := reflect.ValueOf(s).Elem()
	f, _ := v.Type().FieldByName("Due")
	beh := FieldDecider(mx.FieldPath("Due"), f, v.Field(0))
	return beh.Render(mx.FieldPath("Due"), f, v.Field(0), nil)
}

// dateWithStoredText builds a reflected date field whose stored text a date
// input cannot show and the parser rejects, the way to reach the
// FormInvalidFormat hint.
func dateWithStoredText() mx.Component {
	type draftForm struct {
		Due string `form:"widget=date"`
	}
	s := &draftForm{Due: "06.07.2026"}
	v := reflect.ValueOf(s).Elem()
	f, _ := v.Type().FieldByName("Due")
	beh := FieldDecider(mx.FieldPath("Due"), f, v.Field(0))
	return beh.Render(mx.FieldPath("Due"), f, v.Field(0), nil)
}

// outOfListSelect builds the reflected select whose current value is missing
// from the per-request option list, which is the only way to reach the
// FormValueNotAvailable placeholder.
func outOfListSelect() mx.Component {
	type draftForm struct {
		Partner string `form:"options=test-shadcn-partners"`
	}
	s := &draftForm{Partner: "gone"}
	v := reflect.ValueOf(s).Elem()
	f, _ := v.Type().FieldByName("Partner")
	beh := FieldDecider(mx.FieldPath("Partner"), f, v.Field(0))
	return beh.Render(mx.FieldPath("Partner"), f, v.Field(0), nil)
}

func requiredOutOfListSelect() mx.Component {
	type draftForm struct {
		Partner string `form:"options=test-shadcn-partners,required"`
	}
	s := &draftForm{Partner: "gone"}
	v := reflect.ValueOf(s).Elem()
	f, _ := v.Type().FieldByName("Partner")
	return FieldDecider(mx.FieldPath("Partner"), f, v.Field(0)).
		Render(mx.FieldPath("Partner"), f, v.Field(0), nil)
}

func requiredEmptySelect() mx.Component {
	type draftForm struct {
		Partner string `form:"options=test-shadcn-partners,required"`
	}
	s := &draftForm{}
	v := reflect.ValueOf(s).Elem()
	f, _ := v.Type().FieldByName("Partner")
	return FieldDecider(mx.FieldPath("Partner"), f, v.Field(0)).
		Render(mx.FieldPath("Partner"), f, v.Field(0), nil)
}

func optionalEmptySelect() mx.Component {
	type draftForm struct {
		Partner string `form:"options=test-shadcn-partners"`
	}
	s := &draftForm{}
	v := reflect.ValueOf(s).Elem()
	f, _ := v.Type().FieldByName("Partner")
	return FieldDecider(mx.FieldPath("Partner"), f, v.Field(0)).
		Render(mx.FieldPath("Partner"), f, v.Field(0), nil)
}

func enumSetWithHiddenMember() mx.Component {
	type tagForm struct {
		Tags []string `form:"options=test-shadcn-tags"`
	}
	s := &tagForm{Tags: []string{"kept", "b"}}
	v := reflect.ValueOf(s).Elem()
	f, _ := v.Type().FieldByName("Tags")
	return FieldDecider(mx.FieldPath("Tags"), f, v.Field(0)).
		Render(mx.FieldPath("Tags"), f, v.Field(0), nil)
}

func readonlyEnumSetWithHiddenMember() mx.Component {
	type tagForm struct {
		Tags []string `form:"options=test-shadcn-tags,readonly"`
	}
	s := &tagForm{Tags: []string{"kept", "b"}}
	v := reflect.ValueOf(s).Elem()
	f, _ := v.Type().FieldByName("Tags")
	return FieldDecider(mx.FieldPath("Tags"), f, v.Field(0)).
		Render(mx.FieldPath("Tags"), f, v.Field(0), nil)
}

// TestLabelsLocalize is the point of the whole mechanism: a component built
// without any localization argument renders the context's language, so a
// handler tree serves German by installing German Labels once — no call site
// changes.
func TestLabelsLocalize(t *testing.T) {
	ctx := ContextWithLabels(context.Background(), germanLabels)
	for _, tt := range labelCases {
		t.Run(tt.name, func(t *testing.T) {
			ctx := ctx
			if tt.wrapCtx != nil {
				ctx = tt.wrapCtx(ctx)
			}
			out := renderWith(t, ctx, tt.comp())
			for _, want := range tt.german {
				if !strings.Contains(out, want) {
					t.Errorf("missing German %q in %s", want, out)
				}
			}
			// A surviving English fragment would mean the label is still
			// hardcoded somewhere in the component.
			for _, notWant := range tt.english {
				if strings.Contains(out, notWant) {
					t.Errorf("English %q survived localization in %s", notWant, out)
				}
			}
		})
	}
}

// TestLabelsDefault pins the English defaults: rendering without installed
// Labels must keep producing the upstream shadcn/ui strings, so adding the
// mechanism is not a behavior change for existing callers.
func TestLabelsDefault(t *testing.T) {
	for _, tt := range labelCases {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.wrapCtx != nil {
				ctx = tt.wrapCtx(ctx)
			}
			out := renderWith(t, ctx, tt.comp())
			for _, want := range tt.english {
				if !strings.Contains(out, want) {
					t.Errorf("missing English default %q in %s", want, out)
				}
			}
		})
	}
}

// TestLabelsResolvedAtRenderTime guards the property that makes one process
// able to serve several languages concurrently: the language is not baked into
// the element at construction time, so one built tree renders differently per
// request context.
func TestLabelsResolvedAtRenderTime(t *testing.T) {
	dialog := DialogContent("dlg")

	german := renderWith(t, ContextWithLabels(context.Background(), germanLabels), dialog)
	if !strings.Contains(german, "Schließen") {
		t.Errorf("missing German close label in %s", german)
	}

	english := render(t, dialog)
	if !strings.Contains(english, "Close") {
		t.Errorf("the same element must render English again for a context without Labels: %s", english)
	}
}

// TestLabelsCallerAttribStillWins keeps the per-call-site escape hatch working:
// an aria-label passed by the caller must beat the context label, because a
// single control sometimes needs a name the ambient translation cannot know.
func TestLabelsCallerAttribStillWins(t *testing.T) {
	ctx := ContextWithLabels(context.Background(), germanLabels)
	out := renderWith(t, ctx, Spinner(mx.NewAttrib("aria-label", "Speichert")))
	if !strings.Contains(out, `aria-label="Speichert"`) || strings.Contains(out, "Lädt") {
		t.Errorf("caller aria-label should win over the context label: %s", out)
	}
}

// TestLabelsCallerAttribWinsViaDedup covers the second override mechanism:
// PaginationPrevious/Next put their label attrib FIRST and prepend it to the
// caller's, so the caller only wins through StyleSlot's last-value-wins dedup —
// a different path from the AttribIndex guard the other components use.
func TestLabelsCallerAttribWinsViaDedup(t *testing.T) {
	ctx := ContextWithLabels(context.Background(), germanLabels)
	out := renderWith(t, ctx, PaginationPrevious(mx.NewAttrib("aria-label", "Eine Seite zurück")))
	if !strings.Contains(out, `aria-label="Eine Seite zurück"`) {
		t.Errorf("caller aria-label should win over the context label: %s", out)
	}
	if strings.Contains(out, `aria-label="Zur vorherigen Seite"`) {
		t.Errorf("the context label must not survive as a second aria-label: %s", out)
	}
}

// TestLabelsAreEscaped closes the trust boundary: Labels come from translation
// data, which is content, not markup. A translator writing an ampersand or an
// angle bracket must not be able to inject markup or break out of an attribute
// value. Text labels go through Writer.EscapeText and attribute labels through
// the writer's attribute escaper (checkedwriter.go), so both are covered — this
// test pins that neither path is ever switched to a raw write.
func TestLabelsAreEscaped(t *testing.T) {
	ctx := ContextWithLabels(context.Background(), Labels{
		DialogClose: `Close <b>&</b> "done"`,
		Spinner:     `Loading <img> & "wait"`,
	})

	text := renderWith(t, ctx, DialogContent("dlg"))
	if strings.Contains(text, "<b>") || !strings.Contains(text, "&lt;b&gt;") {
		t.Errorf("text label must be escaped, not written as markup: %s", text)
	}

	attr := renderWith(t, ctx, Spinner())
	// The attribute escaper escapes & < and the quote character, but leaves >
	// alone — a bare > cannot terminate a quoted attribute value, so it needs
	// no escape. What matters is that < can never start a tag.
	if strings.Contains(attr, "<img") || !strings.Contains(attr, "&lt;img") {
		t.Errorf("attribute label must be escaped, not written as markup: %s", attr)
	}
	// An unescaped double quote would close the attribute value early and turn
	// the rest of the label into attributes.
	if !strings.Contains(attr, "&quot;wait&quot;") {
		t.Errorf("double quotes in an attribute label must be escaped: %s", attr)
	}
}

// TestPartialDefaultLabelsNeverRendersEmpty is the regression test for the
// trap in a self-referential fallback: DefaultLabels is both the thing callers
// assign and the thing empty fields fall back to, so a partial assignment would
// make every unset field fall back to its own empty value. A control whose only
// accessible name is an aria-label would then render aria-label="" — the exact
// failure the fallback was added to prevent. englishLabels is the frozen last
// resort that makes a partial assignment safe.
func TestPartialDefaultLabelsNeverRendersEmpty(t *testing.T) {
	saved := DefaultLabels
	t.Cleanup(func() { DefaultLabels = saved })
	DefaultLabels = Labels{DialogClose: "Schließen"} // only one field set

	if out := render(t, Spinner()); !strings.Contains(out, `aria-label="Loading"`) {
		t.Errorf("an unset DefaultLabels field must fall through to English, not render empty: %s", out)
	}
	if out := render(t, DialogContent("dlg")); !strings.Contains(out, `class="sr-only">Schließen<`) {
		t.Errorf("the one field that was set must still win: %s", out)
	}
	// A context Labels still overrides the partial DefaultLabels.
	ctx := ContextWithLabels(context.Background(), Labels{Spinner: "Lädt"})
	if out := renderWith(t, ctx, Spinner()); !strings.Contains(out, `aria-label="Lädt"`) {
		t.Errorf("context Labels must win over DefaultLabels: %s", out)
	}
}

// TestLabelsFieldsAllCovered fails when a Labels field is added without a
// [labelCases] entry, so the "every built-in label is localizable" guarantee
// cannot silently rot.
func TestLabelsFieldsAllCovered(t *testing.T) {
	var covered []string
	for _, tt := range labelCases {
		covered = append(covered, tt.fields...)
	}
	typ := reflect.TypeOf(Labels{})
	for i := range typ.NumField() {
		name := typ.Field(i).Name
		if !slices.Contains(covered, name) {
			t.Errorf("Labels.%s is not exercised by any labelCases entry", name)
		}
		if reflect.ValueOf(DefaultLabels).Field(i).String() == "" {
			t.Errorf("DefaultLabels.%s is unset", name)
		}
		if reflect.ValueOf(germanLabels).Field(i).String() == "" {
			t.Errorf("germanLabels.%s is unset", name)
		}
	}
}

// TestLabelsFromContextFallback documents that a context without Labels
// falls back to DefaultLabels.
func TestLabelsFromContextFallback(t *testing.T) {
	if got := LabelsFromContext(context.Background()); got != DefaultLabels {
		t.Errorf("empty context should yield DefaultLabels, got %+v", got)
	}
}

// TestLabelsOrDefaultsCoversAllFields fails when a [Labels] field is added
// without a cmp.Or line in orDefaults: the new field would stay empty here
// while DefaultLabels has a value for it.
func TestLabelsOrDefaultsCoversAllFields(t *testing.T) {
	if got := (Labels{}).orDefaults(); got != DefaultLabels {
		t.Errorf("a zero Labels must fill every field from DefaultLabels, got %+v", got)
	}
}

// TestLabelsPartialFallsBackPerField is why the fallback exists: a translation
// that covers only part of the struct must render the English default for the
// rest rather than an empty label, which would drop an accessible name
// entirely.
func TestLabelsPartialFallsBackPerField(t *testing.T) {
	ctx := ContextWithLabels(context.Background(), Labels{DialogClose: "Schließen"})

	out := renderWith(t, ctx, DialogContent("dlg"))
	if !strings.Contains(out, `class="sr-only">Schließen<`) {
		t.Errorf("the translated field must win: %s", out)
	}

	out = renderWith(t, ctx, Spinner())
	if !strings.Contains(out, `aria-label="Loading"`) {
		t.Errorf("an untranslated field must fall back to DefaultLabels: %s", out)
	}
}

// A translation that sets only the clear caption keeps the box's accessible
// name in its language and containing the visible caption, rather than the
// English "clear %s" next to "leeren".
func TestLabelsClearFieldFollowsCaption(t *testing.T) {
	ctx := ContextWithLabels(context.Background(), Labels{FormClear: "leeren"})
	out := renderWith(t, ctx, clearControl(mx.FieldPath("Token"), "Token", false))
	if !strings.Contains(out, `text-sm">leeren<`) || !strings.Contains(out, `aria-label="leeren Token"`) {
		t.Errorf("the accessible name must follow the translated caption: %s", out)
	}
	// An explicit FormClearField wins.
	ctx = ContextWithLabels(context.Background(), Labels{FormClear: "leeren", FormClearField: "%s leeren"})
	if out := renderWith(t, ctx, clearControl(mx.FieldPath("Token"), "Token", false)); !strings.Contains(out, `aria-label="Token leeren"`) {
		t.Errorf("FormClearField must win: %s", out)
	}
}

// A program-wide translation in DefaultLabels names the clear box in its
// language too, with no Labels in the context: FormClearField is resolved
// apart from the cmp.Or chain of the other labels, so DefaultLabels must
// stay one of its steps.
func TestLabelsClearFieldFromDefaultLabels(t *testing.T) {
	saved := DefaultLabels
	t.Cleanup(func() { DefaultLabels = saved })
	for _, c := range []struct {
		defaults Labels
		want     string
	}{
		{Labels{FormClear: "leeren", FormClearField: "%s leeren"}, `aria-label="Token leeren"`},
		{Labels{FormClear: "leeren"}, `aria-label="leeren Token"`},
	} {
		DefaultLabels = c.defaults
		out := renderWith(t, context.Background(), clearControl(mx.FieldPath("Token"), "Token", false))
		if !strings.Contains(out, `text-sm">leeren<`) || !strings.Contains(out, c.want) {
			t.Errorf("DefaultLabels %+v: want %s in %s", c.defaults, c.want, out)
		}
	}
}
