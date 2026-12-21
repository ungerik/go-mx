package shadcn

import (
	"slices"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// checkboxCheckURL is the lucide check icon as a URL-encoded inline-SVG data
// URL, used as a CSS background-image on the appearance-none input when
// checked. The stroke color is baked to white because background-image does
// not inherit currentColor (matches the default primary-foreground theme).
const checkboxCheckURL = "data:image/svg+xml;utf8," +
	"%3Csvg%20xmlns='http://www.w3.org/2000/svg'%20viewBox='0%200%2024%2024'%3E" +
	"%3Cpath%20d='M20%206%209%2017l-5-5'%20stroke='white'%20stroke-width='3'%20fill='none'%20stroke-linecap='round'%20stroke-linejoin='round'/%3E" +
	"%3C/svg%3E"

// checkboxClasses is shadcn/ui's Checkbox class set (bases/base/ui/
// checkbox.tsx + style-vega.css) adapted to a styled void
// <input type="checkbox">. A native checkbox is a void element and cannot hold
// upstream's child <CheckIcon> indicator; the check is drawn with a CSS
// background-image data URL on the appearance-none input — a deliberate
// divergence, mirroring the Switch thumb / RadioGroup dot. Base UI's
// data-checked:* and aria-checked:* selectors become checked:* on a native
// input. The trailing group-has-[>[data-slot=field]_:focus-visible]/field-label:
// classes adapt style-vega.css: inside a [FieldLabel] choice card (a
// FieldLabel wrapping a [Field]) the card draws the focus ring, so the checkbox
// drops its own. They deliberately diverge from upstream's
// group-has-[:focus-visible]/field-label: prefix, which never wins over the
// checkbox's own focus-visible: classes and also matches an inline label; see
// fieldLabelClasses in field.go.
var checkboxClasses = "peer relative flex size-4 shrink-0 appearance-none items-center justify-center rounded-[4px] border border-input bg-transparent shadow-xs transition-shadow outline-none after:absolute after:-inset-x-3 after:-inset-y-2 focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-3 disabled:cursor-not-allowed disabled:opacity-50 group-has-disabled/field:opacity-50 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 aria-invalid:ring-3 aria-invalid:checked:border-primary dark:bg-input/30 checked:bg-primary checked:text-primary-foreground checked:border-primary dark:checked:bg-primary bg-no-repeat bg-center bg-[length:0.75rem_0.75rem] checked:bg-[url(\"" + checkboxCheckURL + "\")]" +
	" group-has-[>[data-slot=field]_:focus-visible]/field-label:ring-0 group-has-[>[data-slot=field]_:focus-visible]/field-label:not-checked:border-input group-has-[>[data-slot=field]_:focus-visible]/field-label:checked:border-primary"

// Checkbox renders a shadcn/ui checkbox as a styled void <input type="checkbox">.
// Pass html.Checked to start in the checked state, html.Name/html.Value for
// form submission, html.Disabled to disable, html.ID to link a [Label].
//
// Indeterminate is a JavaScript-only DOM property — HTML has no indeterminate
// attribute — so this component cannot start indeterminate from markup alone.
// Use [CheckboxIndeterminateScript] to emit a one-line script that flips the
// property after the page loads.
func Checkbox(attribs ...mx.Attrib) *mx.Element {
	e := html.VoidElement("input", slices.Clip(attribs)...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("checkbox"))
	}
	return StyleSlot(e, "checkbox", checkboxClasses)
}

// CheckboxID renders a [Checkbox] with the given id, to link a [Label] or
// [LabelFor], as a shortcut for Checkbox(html.ID(id), attribs...).
func CheckboxID(id string, attribs ...mx.Attrib) *mx.Element {
	return Checkbox(append([]mx.Attrib{html.ID(id)}, attribs...)...)
}

// CheckboxIndeterminateScript returns a <script> that flips the indeterminate
// DOM property on the checkbox with the given id. Place it after the checkbox
// in the document (and re-run it after any change that should reset the
// indeterminate visual). id is validated with the shared validateID rules.
//
// HTML has no indeterminate attribute; this script bridges that gap.
func CheckboxIndeterminateScript(id string) *mx.Element {
	if err := validateID(id); err != nil {
		return mx.NewErrElement(err)
	}
	return html.ScriptJS("document.getElementById('" + id + "').indeterminate=true")
}
