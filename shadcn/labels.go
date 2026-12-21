package shadcn

import (
	"cmp"
	"context"
	"strings"

	"unger.software/go-mx"
)

// Labels holds every user-visible string that a component of this package
// renders on its own, without the caller passing it: the screen-reader text of
// the built-in dialog/sheet close button, the pagination captions, the
// ellipsis "more" texts, and the default aria-labels of the landmark <nav>s and
// the icon-only buttons.
//
// The strings are resolved from the render context, not baked into the element
// at construction time, so one process can serve several languages
// concurrently: install the request's Labels with [ContextWithLabels] and every
// component rendered with that context picks them up, with no change to any
// call site. [DefaultLabels] is used when a context carries none.
//
// Like [CalendarOptions] this ships the hooks, not the translations: the
// package carries the English defaults only and stays free of any locale
// database.
//
// Fields may be left empty: each one falls back to the corresponding
// [DefaultLabels] field and then to the package's built-in English, so a
// partial translation renders a default for the strings it does not cover
// instead of an empty label.
//
// The texts [mx.ReflectFormHandler] renders itself, such as the submit
// caption and a repeatable field's row buttons, are [mx.FormTexts], installed
// with [mx.ContextWithFormTexts].
type Labels struct {
	// BreadcrumbNav is the aria-label of the [Breadcrumb] <nav> landmark.
	BreadcrumbNav string
	// BreadcrumbEllipsis is the screen-reader text inside [BreadcrumbEllipsis].
	BreadcrumbEllipsis string

	// CalendarPrevious and CalendarNext are the aria-labels of the
	// icon-only previous- and next-month buttons of a [Calendar].
	CalendarPrevious string
	CalendarNext     string
	// CalendarMonth and CalendarYear are the aria-labels of the month and
	// year dropdowns of a [CalendarOptions].CaptionLayout.
	CalendarMonth string
	CalendarYear  string
	// CalendarToday is the accessible name of today's day button, and
	// CalendarSelected that of a selected day in a calendar with a
	// [CalendarOptions].Name, each with %s standing for the day's DayLabel:
	// "Today, %s" gives "Today, 2026-06-10", and both apply to a selected
	// today.
	CalendarToday    string
	CalendarSelected string

	// CarouselPrevious and CarouselNext are the aria-labels of the
	// icon-only [CarouselPrevious] and [CarouselNext] buttons.
	CarouselPrevious string
	CarouselNext     string

	// ComboboxSearch is the placeholder of a [Combobox]'s search box, and
	// ComboboxEmpty the text shown when the search matches no option.
	ComboboxSearch string
	ComboboxEmpty  string

	// CodeBlockCopy is the aria-label of the icon-only
	// [CodeBlockCopyButton], and CodeBlockCopied replaces it, and is
	// announced, for two seconds after a copy.
	CodeBlockCopy   string
	CodeBlockCopied string

	// DialogClose is the screen-reader text of the built-in top-right close
	// button rendered by [DialogContent] and [SheetContent], and the
	// aria-label of [ToastClose].
	DialogClose string

	// NavigationMenuNav is the aria-label of the [NavigationMenu] <nav>
	// landmark.
	NavigationMenuNav string

	// MessageScrollerButton is the screen-reader text of the icon-only
	// [MessageScrollerButton].
	MessageScrollerButton string
	// MessageScrollerStartButton is the screen-reader text of a
	// [MessageScrollerButton] with [MessageScrollerStart].
	MessageScrollerStartButton string

	// PaginationNav is the aria-label of the [Pagination] <nav> landmark.
	PaginationNav string
	// PaginationPrevious and PaginationNext are the visible captions of the
	// [PaginationPrevious] and [PaginationNext] links.
	PaginationPrevious string
	PaginationNext     string
	// PaginationPreviousPage and PaginationNextPage are the aria-labels of
	// those same links, which name the destination rather than repeat the
	// caption.
	PaginationPreviousPage string
	PaginationNextPage     string
	// PaginationEllipsis is the screen-reader text inside
	// [PaginationEllipsis].
	PaginationEllipsis string

	// SidebarTrigger is the aria-label of the icon-only [SidebarTrigger]
	// button and the aria-label and title of [SidebarRail].
	SidebarTrigger string

	// Spinner is the aria-label of the [Spinner] status icon.
	Spinner string

	// FormClear is the caption of the checkbox that a reflected form renders
	// for a nullable or optional form:"sensitive" field to clear it (see
	// [FieldDecider]).
	FormClear string
	// FormPickDate is the placeholder of a reflected
	// form:"widget=datepicker" field without a value or a form:"placeholder".
	FormPickDate string
	// FormClearField is the box's aria-label, with %s standing for the
	// field label: "clear %s" gives "clear Token", and a language that puts
	// the verb last writes "%s leeren". It holds FormClear's word, so the
	// accessible name contains the visible caption. Left empty in Labels
	// that set FormClear, it is FormClear followed by the field label.
	FormClearField string
	// FormValueNotAvailable is the caption of the disabled placeholder option
	// a reflected select renders when the field's current value is not in the
	// per-request option list. It is deliberately generic — the filtered-out
	// value must not be echoed into the markup — so it carries no data and is
	// safe to translate.
	FormValueNotAvailable string
	// FormValueRemovedOnSave is the note below an optional select showing
	// FormValueNotAvailable: the disabled placeholder submits nothing, so a
	// save clears the value (a required select rejects the blank instead,
	// and a readonly one is never saved).
	FormValueRemovedOnSave string
	// FormChooseOption is the caption of the disabled placeholder a required
	// reflected select renders when the field has no current value, so the
	// browser does not submit the first real option. It is also the
	// trigger text of a [Combobox] with nothing picked and no Placeholder.
	FormChooseOption string
	// FormNoSelection is the caption of the empty option an optional
	// reflected select renders so a blank field stays blank and a chosen
	// value can be cleared.
	FormNoSelection string
	// FormValuesNotAvailable is the note a reflected enum-set renders when
	// stored members are absent from the per-request option list. Those
	// members are not kept on save (the boxes shown are the whole set
	// saved) and are not echoed into the note.
	FormValuesNotAvailable string
	// FormValuesNotAvailableReadonly is that note on a readonly enum-set,
	// which is never saved and so keeps the members.
	FormValuesNotAvailableReadonly string
	// FormExpectedFormat introduces the format, such as YYYY-MM-DD, under a
	// reflected date or time field whose stored text the date picker cannot
	// show, so it renders as a text input instead.
	FormExpectedFormat string
	// FormInvalidFormat replaces FormExpectedFormat when the stored text is
	// not in that format, so saving it unchanged fails: the text says so,
	// not only the destructive color.
	FormInvalidFormat string
	// FormStoredFile is the note next to a reflected file input whose field
	// holds a file name, with %s standing for the name, as the browser labels
	// the input "No file chosen" also while a file is stored.
	FormStoredFile string
	// FormStoredFileUnnamed is that note for a field holding the file's bytes
	// without a name.
	FormStoredFileUnnamed string
	// FormUploadProgress is the aria-label of the progress bar of a
	// reflected file input, which shows how much of an htmx upload is sent.
	FormUploadProgress string
	// FormKeepStoredFile follows FormStoredFile or FormStoredFileUnnamed on an
	// editable file input: an empty submission keeps the stored file.
	FormKeepStoredFile string
	// FormTextNUL, FormTextInvalidUTF8 and FormTextLineBreak are the note
	// under a reflected text input or textarea whose stored database/sql
	// text it cannot show unchanged: holding a NUL character or invalid
	// UTF-8, which it shows as U+FFFD, or a line break, which a one-line
	// input drops. Saving the shown text unchanged keeps the stored text.
	FormTextNUL         string
	FormTextInvalidUTF8 string
	FormTextLineBreak   string
	// FormKeepStoredValue is the note under a reflected form:"sensitive"
	// input while a value is stored: the input never shows it, and a blank
	// keeps it.
	FormKeepStoredValue string
	// FormDateFormat, FormDateTimeFormat and FormTimeFormat are the formats
	// to enter that a reflected date, datetime or time field's text input
	// shows as its placeholder and in its hint, and its errors name, such as
	// "TT.MM.JJJJ" for YYYY-MM-DD. The parser still reads only the input
	// types' own forms; only what the user is shown is translated.
	FormDateFormat     string
	FormDateTimeFormat string
	FormTimeFormat     string
	// FormDateTimeNotInFormat is the error of a submitted date or time that
	// is not in its format, with %s standing for the format.
	FormDateTimeNotInFormat string
	// FormDateTimeTooEarly and FormDateTimeTooLate are the errors of a date
	// or time before its form:"min=…" or after its form:"max=…", with %s
	// standing for the bound.
	FormDateTimeTooEarly string
	FormDateTimeTooLate  string
	// FormDateTimeOutsideRange is the error of a time outside a range that
	// wraps past midnight, with %s standing for min, then max.
	FormDateTimeOutsideRange string
}

// DefaultLabels holds the strings used when the render context carries no
// [Labels]. It is also the per-field fallback for an installed Labels that
// leaves a field empty, and it starts out as the English [englishLabels].
//
// Assign to it to change the built-in labels for the whole program, and use
// [ContextWithLabels] to vary them per request. Assign during initialization,
// before the first render: it is a plain package variable read by every render,
// like [mx.AsComponent] and [mx.AsAttribs], so writing it while requests are in
// flight is a data race. A partial assignment is safe — fields left empty fall
// through to englishLabels rather than rendering empty.
var DefaultLabels = englishLabels

// englishLabels holds the built-in English strings, matching shadcn/ui
// upstream. It is the frozen last resort of the fallback chain, so that a
// partial [DefaultLabels] assignment can never strip a control of its
// accessible name.
var englishLabels = Labels{
	BreadcrumbNav:                  "breadcrumb",
	BreadcrumbEllipsis:             "More",
	CalendarPrevious:               "Go to the previous month",
	CalendarNext:                   "Go to the next month",
	CalendarMonth:                  "Choose the Month",
	CalendarYear:                   "Choose the Year",
	CalendarToday:                  "Today, %s",
	CalendarSelected:               "%s, selected",
	CarouselPrevious:               "Previous slide",
	CarouselNext:                   "Next slide",
	ComboboxSearch:                 "Search…",
	ComboboxEmpty:                  "No results found.",
	CodeBlockCopy:                  "Copy",
	CodeBlockCopied:                "Copied",
	DialogClose:                    "Close",
	NavigationMenuNav:              "Main",
	MessageScrollerButton:          "Scroll to end",
	MessageScrollerStartButton:     "Scroll to start",
	PaginationNav:                  "pagination",
	PaginationPrevious:             "Previous",
	PaginationNext:                 "Next",
	PaginationPreviousPage:         "Go to previous page",
	PaginationNextPage:             "Go to next page",
	PaginationEllipsis:             "More pages",
	SidebarTrigger:                 "Toggle Sidebar",
	Spinner:                        "Loading",
	FormClear:                      "clear",
	FormPickDate:                   "Pick a date",
	FormClearField:                 "clear %s",
	FormValueNotAvailable:          "(current value not available)",
	FormValueRemovedOnSave:         "The current value is removed when you save.",
	FormChooseOption:               "Choose…",
	FormNoSelection:                "(none)",
	FormValuesNotAvailable:         "(some current values are not available and are removed when you save)",
	FormValuesNotAvailableReadonly: "(some current values are not available)",
	FormExpectedFormat:             "Expected format:",
	FormInvalidFormat:              "Not in the expected format:",
	FormStoredFile:                 "Current file: %s",
	FormStoredFileUnnamed:          "A file is stored.",
	FormKeepStoredFile:             "Leave empty to keep it.",
	FormUploadProgress:             "Upload progress",
	FormKeepStoredValue:            "Leave blank to keep the current value.",
	FormTextNUL:                    "The stored text holds a NUL character, shown as \uFFFD; saving it unchanged keeps it.",
	FormTextInvalidUTF8:            "The stored text is not valid UTF-8, shown as \uFFFD; saving it unchanged keeps it.",
	FormTextLineBreak:              "The stored text holds line breaks this input cannot show; saving it unchanged keeps it.",
	FormDateFormat:                 "YYYY-MM-DD",
	FormDateTimeFormat:             "YYYY-MM-DDTHH:MM",
	FormTimeFormat:                 "HH:MM",
	FormDateTimeNotInFormat:        "Not in the format %s",
	FormDateTimeTooEarly:           "Earlier than %s",
	FormDateTimeTooLate:            "Later than %s",
	FormDateTimeOutsideRange:       "Not between %s and %s",
}

// ctxKeyLabels is the unexported render-context key under which
// [ContextWithLabels] stores the active [Labels].
type ctxKeyLabels struct{}

// ContextWithLabels returns a derived context that carries labels, so that the
// components rendered with it use those strings instead of [DefaultLabels].
// Wire it once per request to serve several languages from one process:
//
//	next.ServeHTTP(w, r.WithContext(shadcn.ContextWithLabels(r.Context(), labelsFor(lang))))
func ContextWithLabels(ctx context.Context, labels Labels) context.Context {
	return context.WithValue(ctx, ctxKeyLabels{}, labels)
}

// LabelsFromContext returns the [Labels] installed by [ContextWithLabels] with
// every empty field filled from [DefaultLabels], or DefaultLabels itself if the
// context carries none. Callers therefore always get a complete set, whether
// they render a component of this package or their own.
func LabelsFromContext(ctx context.Context) Labels {
	labels, _ := ctx.Value(ctxKeyLabels{}).(Labels)
	return labels.orDefaults()
}

// orDefaults returns l with every empty field replaced by the corresponding
// [DefaultLabels] field, and then by the built-in englishLabels field, so a
// partial translation still renders a label everywhere. The zero Labels — what
// the type assertion in [LabelsFromContext] yields for a context without any —
// therefore becomes DefaultLabels.
//
// The englishLabels step is what makes a partial DefaultLabels assignment safe:
// without it, assigning DefaultLabels a struct that sets only some fields would
// make every other field fall back to that same empty field, and controls whose
// only accessible name is an aria-label would render aria-label="".
//
// Written out field by field rather than by reflection because this runs for
// every built-in label of every render; TestLabelsOrDefaultsCoversAllFields
// fails if a new field is not added here.
func (l Labels) orDefaults() Labels {
	return Labels{
		BreadcrumbNav:                  cmp.Or(l.BreadcrumbNav, DefaultLabels.BreadcrumbNav, englishLabels.BreadcrumbNav),
		BreadcrumbEllipsis:             cmp.Or(l.BreadcrumbEllipsis, DefaultLabels.BreadcrumbEllipsis, englishLabels.BreadcrumbEllipsis),
		CalendarPrevious:               cmp.Or(l.CalendarPrevious, DefaultLabels.CalendarPrevious, englishLabels.CalendarPrevious),
		CalendarNext:                   cmp.Or(l.CalendarNext, DefaultLabels.CalendarNext, englishLabels.CalendarNext),
		CalendarMonth:                  cmp.Or(l.CalendarMonth, DefaultLabels.CalendarMonth, englishLabels.CalendarMonth),
		CalendarYear:                   cmp.Or(l.CalendarYear, DefaultLabels.CalendarYear, englishLabels.CalendarYear),
		CalendarToday:                  cmp.Or(l.CalendarToday, DefaultLabels.CalendarToday, englishLabels.CalendarToday),
		CalendarSelected:               cmp.Or(l.CalendarSelected, DefaultLabels.CalendarSelected, englishLabels.CalendarSelected),
		CarouselPrevious:               cmp.Or(l.CarouselPrevious, DefaultLabels.CarouselPrevious, englishLabels.CarouselPrevious),
		CarouselNext:                   cmp.Or(l.CarouselNext, DefaultLabels.CarouselNext, englishLabels.CarouselNext),
		ComboboxSearch:                 cmp.Or(l.ComboboxSearch, DefaultLabels.ComboboxSearch, englishLabels.ComboboxSearch),
		ComboboxEmpty:                  cmp.Or(l.ComboboxEmpty, DefaultLabels.ComboboxEmpty, englishLabels.ComboboxEmpty),
		CodeBlockCopy:                  cmp.Or(l.CodeBlockCopy, DefaultLabels.CodeBlockCopy, englishLabels.CodeBlockCopy),
		CodeBlockCopied:                cmp.Or(l.CodeBlockCopied, DefaultLabels.CodeBlockCopied, englishLabels.CodeBlockCopied),
		DialogClose:                    cmp.Or(l.DialogClose, DefaultLabels.DialogClose, englishLabels.DialogClose),
		NavigationMenuNav:              cmp.Or(l.NavigationMenuNav, DefaultLabels.NavigationMenuNav, englishLabels.NavigationMenuNav),
		MessageScrollerButton:          cmp.Or(l.MessageScrollerButton, DefaultLabels.MessageScrollerButton, englishLabels.MessageScrollerButton),
		MessageScrollerStartButton:     cmp.Or(l.MessageScrollerStartButton, DefaultLabels.MessageScrollerStartButton, englishLabels.MessageScrollerStartButton),
		PaginationNav:                  cmp.Or(l.PaginationNav, DefaultLabels.PaginationNav, englishLabels.PaginationNav),
		PaginationPrevious:             cmp.Or(l.PaginationPrevious, DefaultLabels.PaginationPrevious, englishLabels.PaginationPrevious),
		PaginationNext:                 cmp.Or(l.PaginationNext, DefaultLabels.PaginationNext, englishLabels.PaginationNext),
		PaginationPreviousPage:         cmp.Or(l.PaginationPreviousPage, DefaultLabels.PaginationPreviousPage, englishLabels.PaginationPreviousPage),
		PaginationNextPage:             cmp.Or(l.PaginationNextPage, DefaultLabels.PaginationNextPage, englishLabels.PaginationNextPage),
		PaginationEllipsis:             cmp.Or(l.PaginationEllipsis, DefaultLabels.PaginationEllipsis, englishLabels.PaginationEllipsis),
		SidebarTrigger:                 cmp.Or(l.SidebarTrigger, DefaultLabels.SidebarTrigger, englishLabels.SidebarTrigger),
		Spinner:                        cmp.Or(l.Spinner, DefaultLabels.Spinner, englishLabels.Spinner),
		FormClear:                      cmp.Or(l.FormClear, DefaultLabels.FormClear, englishLabels.FormClear),
		FormPickDate:                   cmp.Or(l.FormPickDate, DefaultLabels.FormPickDate, englishLabels.FormPickDate),
		FormClearField:                 clearFieldLabel(l),
		FormValueNotAvailable:          cmp.Or(l.FormValueNotAvailable, DefaultLabels.FormValueNotAvailable, englishLabels.FormValueNotAvailable),
		FormValueRemovedOnSave:         cmp.Or(l.FormValueRemovedOnSave, DefaultLabels.FormValueRemovedOnSave, englishLabels.FormValueRemovedOnSave),
		FormChooseOption:               cmp.Or(l.FormChooseOption, DefaultLabels.FormChooseOption, englishLabels.FormChooseOption),
		FormNoSelection:                cmp.Or(l.FormNoSelection, DefaultLabels.FormNoSelection, englishLabels.FormNoSelection),
		FormValuesNotAvailable:         cmp.Or(l.FormValuesNotAvailable, DefaultLabels.FormValuesNotAvailable, englishLabels.FormValuesNotAvailable),
		FormValuesNotAvailableReadonly: cmp.Or(l.FormValuesNotAvailableReadonly, DefaultLabels.FormValuesNotAvailableReadonly, englishLabels.FormValuesNotAvailableReadonly),
		FormExpectedFormat:             cmp.Or(l.FormExpectedFormat, DefaultLabels.FormExpectedFormat, englishLabels.FormExpectedFormat),
		FormInvalidFormat:              cmp.Or(l.FormInvalidFormat, DefaultLabels.FormInvalidFormat, englishLabels.FormInvalidFormat),
		FormStoredFile:                 cmp.Or(l.FormStoredFile, DefaultLabels.FormStoredFile, englishLabels.FormStoredFile),
		FormStoredFileUnnamed:          cmp.Or(l.FormStoredFileUnnamed, DefaultLabels.FormStoredFileUnnamed, englishLabels.FormStoredFileUnnamed),
		FormKeepStoredFile:             cmp.Or(l.FormKeepStoredFile, DefaultLabels.FormKeepStoredFile, englishLabels.FormKeepStoredFile),
		FormUploadProgress:             cmp.Or(l.FormUploadProgress, DefaultLabels.FormUploadProgress, englishLabels.FormUploadProgress),
		FormKeepStoredValue:            cmp.Or(l.FormKeepStoredValue, DefaultLabels.FormKeepStoredValue, englishLabels.FormKeepStoredValue),
		FormTextNUL:                    cmp.Or(l.FormTextNUL, DefaultLabels.FormTextNUL, englishLabels.FormTextNUL),
		FormTextInvalidUTF8:            cmp.Or(l.FormTextInvalidUTF8, DefaultLabels.FormTextInvalidUTF8, englishLabels.FormTextInvalidUTF8),
		FormTextLineBreak:              cmp.Or(l.FormTextLineBreak, DefaultLabels.FormTextLineBreak, englishLabels.FormTextLineBreak),
		FormDateFormat:                 cmp.Or(l.FormDateFormat, DefaultLabels.FormDateFormat, englishLabels.FormDateFormat),
		FormDateTimeFormat:             cmp.Or(l.FormDateTimeFormat, DefaultLabels.FormDateTimeFormat, englishLabels.FormDateTimeFormat),
		FormTimeFormat:                 cmp.Or(l.FormTimeFormat, DefaultLabels.FormTimeFormat, englishLabels.FormTimeFormat),
		FormDateTimeNotInFormat:        cmp.Or(l.FormDateTimeNotInFormat, DefaultLabels.FormDateTimeNotInFormat, englishLabels.FormDateTimeNotInFormat),
		FormDateTimeTooEarly:           cmp.Or(l.FormDateTimeTooEarly, DefaultLabels.FormDateTimeTooEarly, englishLabels.FormDateTimeTooEarly),
		FormDateTimeTooLate:            cmp.Or(l.FormDateTimeTooLate, DefaultLabels.FormDateTimeTooLate, englishLabels.FormDateTimeTooLate),
		FormDateTimeOutsideRange:       cmp.Or(l.FormDateTimeOutsideRange, DefaultLabels.FormDateTimeOutsideRange, englishLabels.FormDateTimeOutsideRange),
	}
}

// clearFieldLabel resolves FormClearField from the first of l, DefaultLabels
// and the English labels that sets it or FormClear: one that sets only the
// caption gets FormClear followed by the field label, so the box's
// accessible name keeps the caption's language and contains it.
func clearFieldLabel(l Labels) string {
	for _, src := range []Labels{l, DefaultLabels, englishLabels} {
		switch {
		case src.FormClearField != "":
			return src.FormClearField
		case src.FormClear != "":
			return src.FormClear + " %s"
		}
	}
	return ""
}

// textProblem returns the note for problem, the reason a text input cannot
// show its stored text unchanged.
func (l Labels) textProblem(problem mx.TextProblem) string {
	switch problem {
	case mx.TextProblemNUL:
		return l.FormTextNUL
	case mx.TextProblemInvalidUTF8:
		return l.FormTextInvalidUTF8
	}
	return l.FormTextLineBreak
}

// dateTimeFormat returns the translation of format, the format to enter of
// a date, datetime or time input ([mx.DateTimeInputSpec].Format).
func (l Labels) dateTimeFormat(format string) string {
	switch format {
	case "YYYY-MM-DD":
		return l.FormDateFormat
	case "YYYY-MM-DDTHH:MM":
		return l.FormDateTimeFormat
	case "HH:MM":
		return l.FormTimeFormat
	}
	return format
}

// dateTimeError returns the translation of e, the error of a submitted date
// or time. It names the problem and the format or bounds, not the submitted
// text, which a translated sentence could not place in every language.
func (l Labels) dateTimeError(e *mx.DateTimeError) string {
	switch e.Problem {
	case mx.DateTimeTooEarly:
		return strings.Replace(l.FormDateTimeTooEarly, "%s", e.Min, 1)
	case mx.DateTimeTooLate:
		return strings.Replace(l.FormDateTimeTooLate, "%s", e.Max, 1)
	case mx.DateTimeOutsideRange:
		return strings.Replace(strings.Replace(l.FormDateTimeOutsideRange, "%s", e.Min, 1), "%s", e.Max, 1)
	}
	return strings.Replace(l.FormDateTimeNotInFormat, "%s", l.dateTimeFormat(e.Format), 1)
}

// labelText returns a [mx.Component] that renders the Labels field selected by
// get as escaped text, resolved from the render context.
func labelText(get func(Labels) string) mx.Component {
	return mx.ComponentFunc(func(ctx context.Context, w mx.Writer) error {
		return w.EscapeText(get(LabelsFromContext(ctx)))
	})
}

// labelAttrib is an [mx.Attrib] whose value is the Labels field selected by get,
// resolved from the render context. This is what mx.Attrib.AttribValue's
// context parameter exists for.
type labelAttrib struct {
	name string
	get  func(Labels) string
}

var _ mx.Attrib = labelAttrib{}

// AttribName returns the static attribute name.
func (a labelAttrib) AttribName() string { return a.name }

// AttribValue returns the label for the context's [Labels] and a nil error.
func (a labelAttrib) AttribValue(ctx context.Context) (string, error) {
	return a.get(LabelsFromContext(ctx)), nil
}

// labelAriaLabel returns an aria-label [mx.Attrib] resolved from the render
// context's [Labels].
func labelAriaLabel(get func(Labels) string) mx.Attrib {
	return labelAttrib{name: "aria-label", get: get}
}
