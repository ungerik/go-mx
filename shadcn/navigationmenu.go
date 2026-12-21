package shadcn

import (
	"slices"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/svg"
)

// navigationMenuTriggerClasses is shadcn/ui's NavigationMenuTrigger class set
// (bases/base/ui/navigation-menu.tsx + style-vega.css) with Base UI's
// data-open:* / data-popup-open:* rewritten to aria-expanded:* (flipped by
// menuOpen when the popover toggles).
const navigationMenuTriggerClasses = "hover:bg-muted focus:bg-muted aria-expanded:hover:bg-muted aria-expanded:focus:bg-muted aria-expanded:bg-muted/50 focus-visible:ring-ring/50 rounded-md px-4 py-2 text-sm font-medium transition-all focus-visible:ring-3 focus-visible:outline-1 disabled:opacity-50 group/navigation-menu-trigger group inline-flex h-9 w-max items-center justify-center outline-none disabled:pointer-events-none"

// navigationMenuContentClasses is the popover content panel — wider than a
// regular menu since NavigationMenu content tends to be rich (grids of links,
// previews).
const navigationMenuContentClasses = "bg-popover text-popover-foreground ring-foreground/10 w-auto min-w-[15rem] rounded-lg p-2 pr-2.5 shadow ring-1 outline-hidden **:data-[slot=navigation-menu-link]:focus:ring-0 **:data-[slot=navigation-menu-link]:focus:outline-none"

// navigationMenuLinkClasses is shadcn/ui's NavigationMenuLink class set
// (bases/base/ui/navigation-menu.tsx + style-vega.css). data-active drives the
// "current page" look — controlled by the active bool on [NavigationMenuLink].
const navigationMenuLinkClasses = "data-[active=true]:focus:bg-muted data-[active=true]:hover:bg-muted data-[active=true]:bg-muted/50 focus-visible:ring-ring/50 hover:bg-muted focus:bg-muted flex items-center gap-1.5 rounded-md p-2 text-sm transition-all outline-none focus-visible:ring-3 focus-visible:outline-1 [&_svg:not([class*='size-'])]:size-4 in-data-[slot=navigation-menu-content]:rounded-sm"

// NavigationMenu renders a site-navigation landmark as a <nav>. Place a
// [NavigationMenuList] inside it. shadcn/ui's NavigationMenuViewport (a
// shared content area shared across items) and NavigationMenuIndicator (the
// arrow that tracks the active trigger) are not ported: each item's content
// is its own popover, and active styling is per-link via the active bool on
// [NavigationMenuLink]. The default aria-label is localizable via [Labels].
func NavigationMenu(attribsChildren ...any) *mx.Element {
	e := html.Nav(attribsChildren...)
	if e.AttribIndex("aria-label") < 0 {
		e.Attribs = append(e.Attribs, labelAriaLabel(func(l Labels) string { return l.NavigationMenuNav }))
	}
	return StyleSlot(e, "navigation-menu", "group/navigation-menu relative flex max-w-max flex-1 items-center justify-center")
}

// NavigationMenuList renders the horizontal list of nav items as a <ul>.
func NavigationMenuList(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.UL(attribsChildren...), "navigation-menu-list",
		"group flex flex-1 list-none items-center justify-center gap-0")
}

// NavigationMenuItem renders one nav item as an <li>. Inside it goes either a
// direct [NavigationMenuLink] or a [NavigationMenuTrigger] +
// [NavigationMenuContent] pair for items with a dropdown.
func NavigationMenuItem(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.LI(attribsChildren...), "navigation-menu-item", "relative")
}

// NavigationMenuTrigger renders the button that opens an item's content
// popover. navID is validated; it is the popovertarget and the anchor-name
// for [NavigationMenuContent]. A chevron-down icon is appended that rotates
// when the popover is open (group-aria-expanded:rotate-180).
func NavigationMenuTrigger(navID string, attribsChildren ...any) *mx.Element {
	if err := validateID(navID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("popovertarget") < 0 {
		e.Attribs = append(e.Attribs, html.PopoverTarget(navID))
	}
	if e.AttribIndex("popovertargetaction") < 0 {
		e.Attribs = append(e.Attribs, html.PopoverTargetActionToggle)
	}
	if e.AttribIndex("aria-haspopup") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-haspopup", "menu"))
	}
	if e.AttribIndex("aria-expanded") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-expanded", "false"))
	}
	mergeStyle(e, popoverAnchorStyle(navID))
	chevron := icon("chevron-down",
		"relative top-[1px] ml-1 size-3 transition duration-300 [button[aria-expanded=true]>&]:rotate-180",
		svg.Path(svg.D("m6 9 6 6 6-6")))
	e.Children = append(e.Children, chevron)
	return StyleSlot(e, "navigation-menu-trigger", navigationMenuTriggerClasses)
}

// NavigationMenuContent renders the popover content panel for one nav item.
// side may be "" for the default (bottom). The menuOpen ontoggle handler is
// reused so the trigger's aria-expanded flips for the chevron rotation.
func NavigationMenuContent(navID string, side PopoverSide, attribsChildren ...any) *mx.Element {
	if err := validateID(navID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(append(slices.Clip(attribsChildren), html.ScriptJSOnce(menuScript))...)
	if e.AttribIndex("id") < 0 {
		e.Attribs = append(e.Attribs, html.ID(navID))
	}
	if e.AttribIndex("popover") < 0 {
		e.Attribs = append(e.Attribs, html.PopoverAuto)
	}
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("menu"))
	}
	if e.AttribIndex("onkeydown") < 0 {
		e.Attribs = append(e.Attribs, html.OnKeyDown("menuKeyNav(event)"))
	}
	if e.AttribIndex("ontoggle") < 0 {
		e.Attribs = append(e.Attribs, html.OnToggle("menuOpen(event)"))
	}
	mergeStyle(e, popoverContentStyle(navID, side))
	return StyleSlot(e, "navigation-menu-content", navigationMenuContentClasses)
}

// NavigationMenuLink renders a direct navigation link as an <a>. active marks
// the current page: it sets data-active="true" (for the .data-[active=true]:
// styling) and aria-current="page". Pass html.HRef for the target.
func NavigationMenuLink(active bool, attribsChildren ...any) *mx.Element {
	e := html.A(attribsChildren...)
	if e.AttribIndex("data-active") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("active", boolStr(active)))
	}
	if active && e.AttribIndex("aria-current") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-current", "page"))
	}
	return StyleSlot(e, "navigation-menu-link", navigationMenuLinkClasses)
}
