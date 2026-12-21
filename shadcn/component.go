package shadcn

import (
	"context"
	"strings"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// StyleSlot completes a shadcn component element. It merges the component's
// base classes with any caller-supplied class attributes via [Cn], guarantees
// a single data-slot attribute, and rebuilds the element's attributes in a
// stable order.
//
// The go-mx CheckedWriter rejects a duplicate attribute name on one element,
// so a component that carries base classes and also accepts a caller-supplied
// class must merge them into one class attribute itself. StyleSlot is that
// merge step, shared by every component in this package and exported for
// add-on packages built on it, such as shadcn/magicui.
//
// Caller attributes are deduplicated by name (last value wins) so an
// accidental duplicate never causes a render error. A caller-supplied
// data-slot is dropped: the slot identifies the component and is not
// caller-configurable.
func StyleSlot(e *mx.Element, slot, baseClasses string) *mx.Element {
	var (
		callerClasses []string
		other         = make([]mx.Attrib, 0, len(e.Attribs))
		index         = make(map[string]int, len(e.Attribs))
	)

	for _, a := range e.Attribs {
		if mx.IsNilAttrib(a) {
			// Kept without calling its methods, so Element.Render
			// refuses it with an error instead of a panic here.
			other = append(other, a)
			continue
		}
		switch name := a.AttribName(); name {
		case "class":
			value, err := a.AttribValue(context.Background())
			if err != nil {
				return mx.NewErrElement(err)
			}
			callerClasses = append(callerClasses, value)
		case "data-slot":
			// Component identity, not caller-configurable.
		default:
			if i, ok := index[name]; ok {
				other[i] = a // last occurrence wins
			} else {
				index[name] = len(other)
				other = append(other, a)
			}
		}
	}

	merged := Cn(baseClasses, callerClasses)

	attribs := make([]mx.Attrib, 0, len(other)+2)
	attribs = append(attribs, mx.NewAttrib("data-slot", slot))
	attribs = append(attribs, other...)
	if merged != "" {
		attribs = append(attribs, mx.NewAttrib("class", merged))
	}
	e.Attribs = attribs
	return e
}

// boolStr renders b as the literal "true" / "false" — the canonical form for
// ARIA string attributes (aria-expanded, aria-selected, aria-pressed, etc.)
// and the value the inline scripts in this package set with setAttribute.
func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// hasHX reports whether e carries any htmx attribute (one whose name starts
// with "hx-"). Stateful components in this package (Toggle, TabsTrigger,
// ToggleGroupItem) use it to skip the default inline onclick when the caller
// wired htmx, so that hx.Post/hx.Get drives the interaction instead. Same
// API for both paths: pass htmx attribs from the unger.software/go-mx/hx
// package alongside the other attribs.
func hasHX(e *mx.Element) bool {
	for _, a := range e.Attribs {
		if !mx.IsNilAttrib(a) && strings.HasPrefix(a.AttribName(), "hx-") {
			return true
		}
	}
	return false
}

// renderTag returns the element name for a part that upstream lets the caller
// render as another element through React's render prop (Marker,
// BubbleContent, AttachmentTrigger): "a" when e carries an href, "button"
// when it carries a type, otherwise fallback. Both attributes are invalid on
// the fallback <div>, so they cannot be meant for it.
func renderTag(e *mx.Element, fallback string) string {
	switch {
	case e.AttribIndex("href") >= 0:
		return "a"
	case e.AttribIndex("type") >= 0:
		return "button"
	}
	return fallback
}

// buttonOrLink builds a <button> by default (defaulting type="button") or an
// <a> when attribsChildren includes an href attribute — the Go equivalent of
// upstream's button-with-render/asChild pattern used by [SidebarGroupAction],
// [SidebarMenuButton], [SidebarMenuAction], and [ToastAction].
func buttonOrLink(attribsChildren ...any) *mx.Element {
	e := html.Button(attribsChildren...)
	e.Name = renderTag(e, "button")
	if e.Name == "button" && e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	return e
}

// takeClassAttribs removes the class attributes from e and returns them, for a
// component whose caller class belongs on another element than the rest of
// its attributes, like NativeSelect's wrapper <div>.
func takeClassAttribs(e *mx.Element) []any {
	var classes []any
	kept := e.Attribs[:0]
	for _, a := range e.Attribs {
		if !mx.IsNilAttrib(a) && a.AttribName() == "class" {
			classes = append(classes, a)
		} else {
			kept = append(kept, a)
		}
	}
	e.Attribs = kept
	return classes
}
