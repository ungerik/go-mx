package shadcn

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// Breadcrumb renders a shadcn/ui breadcrumb navigation landmark as a <nav>
// with aria-label="breadcrumb" (localizable via [Labels]). Compose it with
// [BreadcrumbList] and the other breadcrumb parts.
func Breadcrumb(attribsChildren ...any) *mx.Element {
	e := html.Nav(attribsChildren...)
	if e.AttribIndex("aria-label") < 0 {
		e.Attribs = append(e.Attribs, labelAriaLabel(func(l Labels) string { return l.BreadcrumbNav }))
	}
	return StyleSlot(e, "breadcrumb", "")
}

// BreadcrumbList renders the breadcrumb's <ol> of items.
func BreadcrumbList(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.OL(attribsChildren...), "breadcrumb-list",
		"text-muted-foreground gap-1.5 text-sm sm:gap-2.5 flex flex-wrap items-center wrap-break-word")
}

// BreadcrumbItem renders one <li> in a [BreadcrumbList].
func BreadcrumbItem(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.LI(attribsChildren...), "breadcrumb-item", "inline-flex items-center gap-1.5")
}

// BreadcrumbLink renders a breadcrumb hyperlink as an <a>. Pass html.HRef for
// the target.
func BreadcrumbLink(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.A(attribsChildren...), "breadcrumb-link", "hover:text-foreground transition-colors")
}

// BreadcrumbPage renders the current page in a breadcrumb: a non-link <span>
// marked with aria-current="page".
func BreadcrumbPage(attribsChildren ...any) *mx.Element {
	e := html.Span(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("link"))
	}
	if e.AttribIndex("aria-disabled") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-disabled", "true"))
	}
	if e.AttribIndex("aria-current") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-current", "page"))
	}
	return StyleSlot(e, "breadcrumb-page", "text-foreground font-normal")
}

// BreadcrumbSeparator renders the separator <li> between breadcrumb items; it
// is hidden from assistive technology. With no children it defaults to a
// lucide chevron-right icon — pass children to use a different separator.
func BreadcrumbSeparator(attribsChildren ...any) *mx.Element {
	e := html.LI(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("presentation"))
	}
	if e.AttribIndex("aria-hidden") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-hidden", "true"))
	}
	if len(e.Children) == 0 {
		e.Children = mx.Components{iconChevronRight()}
	}
	return StyleSlot(e, "breadcrumb-separator", "[&>svg]:size-3.5")
}

// BreadcrumbEllipsis renders a collapsed-items indicator as a <span>. With no
// children it defaults to a lucide ellipsis icon plus screen-reader text
// (localizable via [Labels]).
func BreadcrumbEllipsis(attribsChildren ...any) *mx.Element {
	e := html.Span(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("presentation"))
	}
	if e.AttribIndex("aria-hidden") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-hidden", "true"))
	}
	if len(e.Children) == 0 {
		e.Children = mx.Components{
			iconEllipsis("size-4"),
			html.SpanClass("sr-only", labelText(func(l Labels) string { return l.BreadcrumbEllipsis })),
		}
	}
	return StyleSlot(e, "breadcrumb-ellipsis", "size-5 [&>svg]:size-4 flex items-center justify-center")
}
