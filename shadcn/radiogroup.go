package shadcn

import (
	"slices"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// RadioGroup renders a shadcn/ui radio group as a <div role="radiogroup">. The
// group's name is a leading parameter so it can be validated and so the doc
// comment can flag the contract: a [RadioGroupItem] in this group must be
// passed the same name. The link is by attribute, not DOM nesting (the
// AlertDialog precedent), so any well-known go-mx composition pattern works.
//
// name must contain only letters, digits, '-' and '_'; an empty or invalid name
// is reported per [PanicOnInvalidID] (panics by default, otherwise deferred to
// render as an error), since it is interpolated into each item's name attribute
// and addressed by browsers as the radios' exclusive-selection group.
func RadioGroup(name string, attribsChildren ...any) *mx.Element {
	if err := validateID(name); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("radiogroup"))
	}
	if e.AttribIndex("data-name") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("name", name))
	}
	return StyleSlot(e, "radio-group", "grid gap-3 w-full")
}

// radioGroupItemClasses is shadcn/ui's RadioGroupItem class set
// (bases/base/ui/radio-group.tsx + style-vega.css) adapted to a styled void
// <input type="radio">. A native radio is a void element and cannot hold
// upstream's child Indicator dot, so the dot is drawn with a before:
// pseudo-element on the appearance-none input — a deliberate divergence,
// mirroring the Switch thumb. Base UI's data-checked:* and aria-checked:*
// selectors are rewritten to checked:* throughout; in vega the checked radio
// fills with bg-primary and draws a primary-foreground dot that scales 0→100
// on :checked. The group-has-[>[data-slot=field]_:focus-visible]/field-label:
// classes adapt style-vega.css: inside a [FieldLabel] choice card (a
// FieldLabel wrapping a [Field]) the card draws the focus ring, so the radio
// drops its own. They deliberately diverge from upstream's
// group-has-[:focus-visible]/field-label: prefix, which never wins over the
// radio's own focus-visible: classes and also matches an inline label; see
// fieldLabelClasses in field.go.
const radioGroupItemClasses = "group/radio-group-item peer relative aspect-square size-4 shrink-0 appearance-none rounded-full border border-input bg-transparent outline-none inline-flex items-center justify-center after:absolute after:-inset-x-3 after:-inset-y-2 focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-3 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 aria-invalid:ring-3 aria-invalid:checked:border-primary dark:bg-input/30 checked:bg-primary checked:text-primary-foreground dark:checked:bg-primary checked:border-primary" +
	" before:content-[''] before:block before:size-2 before:rounded-full before:bg-primary-foreground before:scale-0 checked:before:scale-100 before:transition-transform" +
	" group-has-[>[data-slot=field]_:focus-visible]/field-label:ring-0 group-has-[>[data-slot=field]_:focus-visible]/field-label:not-checked:border-input group-has-[>[data-slot=field]_:focus-visible]/field-label:checked:border-primary"

// RadioGroupItem renders one option in a [RadioGroup] as a styled void
// <input type="radio">. Both name and value are typed leading parameters
// because both are load-bearing (browsers group radios by name and submit the
// chosen value). name must match the [RadioGroup]'s name.
//
// Pass html.Checked to start selected, html.Disabled to disable, html.ID to
// link a [Label]. Caller-supplied type, name or value is left untouched.
func RadioGroupItem(name, value string, attribs ...mx.Attrib) *mx.Element {
	if err := validateID(name); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.VoidElement("input", slices.Clip(attribs)...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("radio"))
	}
	if e.AttribIndex("name") < 0 {
		e.Attribs = append(e.Attribs, html.Name(name))
	}
	if e.AttribIndex("value") < 0 {
		e.Attribs = append(e.Attribs, html.Value(value))
	}
	return StyleSlot(e, "radio-group-item", radioGroupItemClasses)
}
