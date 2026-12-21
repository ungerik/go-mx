package shadcn

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// switchClasses is shadcn/ui's Switch class set (bases/base/ui/switch.tsx +
// style-vega.css, root + thumb) collapsed onto a single styled void <input>.
// A native <input> cannot hold a child Thumb element, so the thumb is drawn
// with a before: pseudo-element on the appearance-none input — a deliberate
// divergence from shadcn's two-element Root/Thumb structure. Pseudo-elements
// render on checkbox/radio inputs once appearance is removed and act as flex
// items inside inline-flex items-center.
//
// Base UI rewrites: data-checked:bg-primary → checked:bg-primary;
// data-unchecked:bg-input is the unprefixed base; data-disabled: → disabled:;
// the thumb's data-checked:translate-x-[calc(100%-2px)] becomes
// checked:before:translate-x-[calc(100%-2px)]. The
// group-has-[>[data-slot=field]_:focus-visible]/field-label:
// classes adapt style-vega.css: inside a [FieldLabel] choice card (a
// FieldLabel wrapping a [Field]) the card draws the focus ring, so the switch
// drops its own. They deliberately diverge from upstream's
// group-has-[:focus-visible]/field-label: prefix, which never wins over the
// switch's own focus-visible: classes and also matches an inline label; see
// fieldLabelClasses in field.go.
const switchClasses = "peer group/switch relative inline-flex h-[18.4px] w-[32px] data-[size=sm]:h-[14px] data-[size=sm]:w-[24px] shrink-0 appearance-none items-center rounded-full border border-transparent bg-input shadow-xs transition-all outline-none after:absolute after:-inset-x-3 after:-inset-y-2 focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-3 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 aria-invalid:ring-3 disabled:cursor-not-allowed disabled:opacity-50 checked:bg-primary dark:bg-input/80" +
	" before:content-[''] before:pointer-events-none before:block before:size-4 data-[size=sm]:before:size-3 before:rounded-full before:bg-background before:ring-0 before:transition-transform before:translate-x-0 checked:before:translate-x-[calc(100%-2px)] dark:before:bg-foreground dark:checked:before:bg-primary-foreground" +
	" group-has-[>[data-slot=field]_:focus-visible]/field-label:ring-0 group-has-[>[data-slot=field]_:focus-visible]/field-label:border-transparent"

// Switch renders a shadcn/ui switch as a styled void
// <input type="checkbox" role="switch">. The track is the input itself; the
// thumb is drawn with a CSS before: pseudo-element.
//
// Pass html.Checked to start in the on state, html.Name/html.Value for form
// submission, html.Disabled to disable, html.DataAttr("size", "sm") for the
// compact size (data-size defaults to "default"). Caller-supplied type, role,
// data-size or onchange is left untouched.
func Switch(attribs ...mx.Attrib) *mx.Element {
	e := html.VoidElement("input", attribs...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("checkbox"))
	}
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("switch"))
	}
	if e.AttribIndex("data-size") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("size", "default"))
	}
	return StyleSlot(e, "switch", switchClasses)
}

// SwitchID renders a [Switch] with the given id, to link a [Label] or
// [LabelFor], as a shortcut for Switch(html.ID(id), attribs...).
func SwitchID(id string, attribs ...mx.Attrib) *mx.Element {
	return Switch(append([]mx.Attrib{html.ID(id)}, attribs...)...)
}
