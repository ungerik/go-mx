package shadcn

import (
	"context"
	"slices"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// linkDialogLabels copies just the path to each title or description that
// needs an id. A header may be reused across dialogs. Never evaluate dynamic
// attributes outside their render context or descend into another dialog.
func linkDialogLabels(dialog *mx.Element, id, family string) {
	for _, part := range []struct{ slot, aria string }{{"title", "aria-labelledby"}, {"description", "aria-describedby"}} {
		if dialog.AttribIndex(part.aria) >= 0 || (part.slot == "title" && dialog.AttribIndex("aria-label") >= 0) {
			continue
		}
		children, ref := dialogLabel(dialog.Children, family+"-"+part.slot, id+"-"+part.slot)
		if ref != "" {
			dialog.Children = children
			dialog.Attribs = append(dialog.Attribs, html.Attrib(part.aria, ref))
		}
	}
}

func dialogLabel(children mx.Components, slot, id string) (mx.Components, string) {
	for i, c := range children {
		e, ok := c.(*mx.Element)
		if !ok || e == nil || e.Name == "dialog" {
			continue
		}
		copyEl := *e
		if staticAttribValue(e, "data-slot") == slot {
			if e.AttribIndex("id") >= 0 {
				return children, staticAttribValue(e, "id")
			}
			copyEl.Attribs = append(slices.Clip(e.Attribs), html.ID(id))
		} else {
			nested, ref := dialogLabel(e.Children, slot, id)
			if ref == "" {
				continue
			}
			copyEl.Children = nested
			id = ref
		}
		result := slices.Clone(children)
		result[i] = &copyEl
		return result, id
	}
	return children, ""
}

// staticAttribValue returns the value of e's attribute name when it is fixed
// at construction (an [mx.Attribute] or [mx.ConstAttrib]), else "".
func staticAttribValue(e *mx.Element, name string) string {
	j := e.AttribIndex(name)
	if j < 0 {
		return ""
	}
	switch a := e.Attribs[j].(type) {
	case mx.Attribute:
		return a.Value
	case mx.ConstAttrib:
		if v, err := a.AttribValue(context.Background()); err == nil {
			return v
		}
	}
	return ""
}
