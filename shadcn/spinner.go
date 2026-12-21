package shadcn

import (
	"unger.software/go-mx"
	"unger.software/go-mx/svg"
)

// Spinner renders a spinning loading indicator — the lucide loader-circle
// icon (inlined like the other icons in icons.go, since go-mx has no icon
// dependency) with role="status" and aria-label="Loading" for screen
// readers (localizable via [Labels]). Size it with a caller class, e.g.
// html.Class("size-6").
func Spinner(attribs ...mx.Attrib) *mx.Element {
	e := iconLoaderCircle("")
	e.Attribs = append(e.Attribs, attribs...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, svg.Role("status"))
	}
	if e.AttribIndex("aria-label") < 0 {
		e.Attribs = append(e.Attribs, labelAriaLabel(func(l Labels) string { return l.Spinner }))
	}
	return StyleSlot(e, "spinner", "size-4 animate-spin")
}
