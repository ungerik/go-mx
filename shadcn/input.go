package shadcn

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// inputClasses is shadcn/ui's input class string reconstructed from
// bases/base/ui/input.tsx + style-vega.css.
const inputClasses = "dark:bg-input/30 border-input focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 h-9 rounded-md border bg-transparent px-2.5 py-1 text-base shadow-xs transition-[color,box-shadow] file:h-7 file:text-sm file:font-medium focus-visible:ring-3 aria-invalid:ring-3 md:text-sm w-full min-w-0 outline-none file:inline-flex file:border-0 file:bg-transparent file:text-foreground placeholder:text-muted-foreground disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50"

// Input renders a shadcn/ui text input as a styled void <input> element. Pass
// the input type the normal way, e.g. html.Type("email"); with no type the
// browser defaults to text.
func Input(attribs ...mx.Attrib) *mx.Element {
	return StyleSlot(
		html.VoidElement("input", attribs...),
		"input",
		inputClasses,
	)
}

// InputID renders an [Input] with the given id, to link a [Label] or [LabelFor],
// as a shortcut for Input(html.ID(id), attribs...).
func InputID(id string, attribs ...mx.Attrib) *mx.Element {
	return Input(append([]mx.Attrib{html.ID(id)}, attribs...)...)
}
