package shadcn

import (
	"slices"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// Sidebar is a Go port of shadcn/ui's Sidebar — the most composite component in
// the set. shadcn drives its open/collapsed state with React context, a cookie
// and a keyboard shortcut, and swaps to a Sheet on mobile. This port keeps the
// markup and the expand/icon-collapse behavior natively:
//
//   - [SidebarProvider] is the flex wrapper carrying the --sidebar-width CSS
//     variables and a data-state ("expanded" | "collapsed") that the rest read
//     via the group/sidebar-wrapper group-data variant.
//   - One shared sidebarScript toggles data-state, persists it to the
//     `sidebar_state` cookie, restores it on load, and binds Cmd/Ctrl+B — the
//     native equivalent of shadcn's context + cookie + shortcut.
//   - Collapsing shrinks the sidebar to --sidebar-width-icon; labels clip
//     (overflow-hidden) leaving the leading icons, group labels fade, and
//     sub-menus hide.
//
// shadcn's floating/inset variants and the mobile-becomes-Sheet behavior are
// not reproduced; the offcanvas/icon collapse and the full part set are.
const (
	sidebarWidth     = "16rem"
	sidebarWidthIcon = "3rem"
)

// sidebarScript keeps its variables in a function scope: inline scripts share
// the page's global scope, where a top-level w or m would overwrite another
// script's.
const sidebarScript = /*js*/ `if(!window.sidebarToggle){(function(){var k=function(w){var id=w.id&&w.id.replace(/[^A-Za-z0-9_-]/g,'');if(id)return 'sidebar_state_'+id;var all=document.querySelectorAll('[data-slot=sidebar-wrapper]');var idx=Array.prototype.indexOf.call(all,w);return idx>0?'sidebar_state_'+idx:'sidebar_state';};window.sidebarToggle=function(el){var w=(el&&el.closest&&el.closest('[data-slot=sidebar-wrapper]'))||document.querySelector('[data-slot=sidebar-wrapper]');if(!w)return;var c=w.dataset.state==='collapsed';w.dataset.state=c?'expanded':'collapsed';document.cookie=k(w)+'='+c+';path=/;max-age=604800';};window.sidebarRestore=function(w){var list=w?[w]:document.querySelectorAll('[data-slot=sidebar-wrapper]');list.forEach(function(el){var m=document.cookie.match(new RegExp('(?:^|;\\s*)'+k(el)+'=(true|false)'));if(m)el.dataset.state=m[1]==='false'?'collapsed':'expanded';});};document.addEventListener('keydown',function(e){if((e.metaKey||e.ctrlKey)&&(e.key==='b'||e.key==='B')){e.preventDefault();window.sidebarToggle(document.activeElement);}});})();}window.sidebarRestore(document.currentScript&&document.currentScript.closest('[data-slot=sidebar-wrapper]'));`

// SidebarProvider is the flex wrapper around the [Sidebar] and [SidebarInset].
// It defaults to data-state="expanded" and sets the sidebar width variables.
func SidebarProvider(attribsChildren ...any) *mx.Element {
	e := html.Div(append(slices.Clip(attribsChildren), html.ScriptJS(sidebarScript))...)
	if e.AttribIndex("data-state") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("state", "expanded"))
	}
	if e.AttribIndex("style") < 0 {
		e.Attribs = append(e.Attribs, html.Style("--sidebar-width: "+sidebarWidth+"; --sidebar-width-icon: "+sidebarWidthIcon))
	}
	return StyleSlot(e, "sidebar-wrapper", "group/sidebar-wrapper flex min-h-svh w-full has-data-[variant=inset]:bg-sidebar")
}

// Sidebar is the collapsible sidebar column.
func Sidebar(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Aside(attribsChildren...), "sidebar",
		"bg-sidebar text-sidebar-foreground relative flex h-full flex-col overflow-hidden border-r transition-[width] duration-200 ease-linear w-[var(--sidebar-width)] group-data-[state=collapsed]/sidebar-wrapper:w-[var(--sidebar-width-icon)]")
}

// SidebarTrigger toggles the sidebar between expanded and collapsed. Its
// aria-label is localizable via [Labels].
func SidebarTrigger(attribsChildren ...any) *mx.Element {
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("onclick") < 0 {
		e.Attribs = append(e.Attribs, html.OnClick("sidebarToggle(this)"))
	}
	if e.AttribIndex("aria-label") < 0 {
		e.Attribs = append(e.Attribs, labelAriaLabel(func(l Labels) string { return l.SidebarTrigger }))
	}
	if len(e.Children) == 0 {
		e.Children = mx.Components{iconPanelLeft()}
	}
	return StyleSlot(e, "sidebar-trigger", ButtonClasses(ButtonGhost, SizeIconSM))
}

// SidebarRail renders an interactive edge rail along the sidebar border that
// toggles the sidebar between expanded and collapsed when clicked. Its
// aria-label and title are localizable via [Labels].SidebarTrigger.
func SidebarRail(attribsChildren ...any) *mx.Element {
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("tabindex") < 0 {
		e.Attribs = append(e.Attribs, html.TabIndex(-1))
	}
	if e.AttribIndex("onclick") < 0 {
		e.Attribs = append(e.Attribs, html.OnClick("sidebarToggle(this)"))
	}
	if e.AttribIndex("aria-label") < 0 {
		e.Attribs = append(e.Attribs, labelAriaLabel(func(l Labels) string { return l.SidebarTrigger }))
	}
	if e.AttribIndex("title") < 0 {
		e.Attribs = append(e.Attribs, labelAttrib{name: "title", get: func(l Labels) string { return l.SidebarTrigger }})
	}
	if e.AttribIndex("data-sidebar") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("sidebar", "rail"))
	}
	return StyleSlot(e, "sidebar-rail",
		"hover:after:bg-sidebar-border absolute inset-y-0 right-0 z-20 hidden w-4 cursor-w-resize transition-all ease-linear after:absolute after:inset-y-0 after:right-0 after:w-[2px] group-data-[state=collapsed]/sidebar-wrapper:cursor-e-resize sm:flex")
}

// SidebarInput renders a compact [Input] styled for search or filtering inside
// a [SidebarHeader] or [SidebarContent].
func SidebarInput(attribs ...mx.Attrib) *mx.Element {
	e := html.VoidElement("input", slices.Clip(attribs)...)
	if e.AttribIndex("data-sidebar") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("sidebar", "input"))
	}
	return StyleSlot(e, "sidebar-input", Cn(inputClasses, "bg-background h-8 w-full shadow-none"))
}

// SidebarInset is the main content area beside the sidebar.
func SidebarInset(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Main(attribsChildren...), "sidebar-inset",
		"bg-background relative flex flex-1 flex-col overflow-auto")
}

// SidebarHeader is the top section of the sidebar.
func SidebarHeader(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "sidebar-header", "flex flex-col gap-2 p-2")
}

// SidebarContent is the scrollable middle of the sidebar.
func SidebarContent(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "sidebar-content",
		"flex min-h-0 flex-1 flex-col gap-2 overflow-auto p-2")
}

// SidebarFooter is the bottom section of the sidebar.
func SidebarFooter(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "sidebar-footer", "flex flex-col gap-2 p-2")
}

// SidebarSeparator is a divider sized to the sidebar's inner padding.
func SidebarSeparator(attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("separator"))
	}
	return StyleSlot(e, "sidebar-separator", "bg-sidebar-border mx-2 h-px w-auto shrink-0")
}

// SidebarGroup is one labeled section within [SidebarContent].
func SidebarGroup(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "sidebar-group", "relative flex w-full min-w-0 flex-col p-2")
}

// SidebarGroupLabel labels a [SidebarGroup]; it fades out when collapsed.
func SidebarGroupLabel(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "sidebar-group-label",
		"text-sidebar-foreground/70 ring-sidebar-ring flex h-8 shrink-0 items-center rounded-md px-2 text-xs font-medium outline-hidden transition-[margin,opacity] duration-200 ease-linear focus-visible:ring-2 [&>svg]:size-4 [&>svg]:shrink-0 group-data-[state=collapsed]/sidebar-wrapper:opacity-0")
}

// SidebarGroupAction renders an icon action button pinned to the top-right of
// a [SidebarGroup]; hidden when collapsed. Given an href it renders an <a>.
func SidebarGroupAction(attribsChildren ...any) *mx.Element {
	e := buttonOrLink(attribsChildren...)
	if e.AttribIndex("data-sidebar") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("sidebar", "group-action"))
	}
	return StyleSlot(e, "sidebar-group-action",
		"text-sidebar-foreground ring-sidebar-ring hover:bg-sidebar-accent hover:text-sidebar-accent-foreground absolute top-3.5 right-3 flex aspect-square w-5 items-center justify-center rounded-md p-0 outline-hidden transition-transform focus-visible:ring-2 group-data-[state=collapsed]/sidebar-wrapper:hidden after:absolute after:-inset-2 md:after:hidden [&>svg]:size-4 [&>svg]:shrink-0")
}

// SidebarGroupContent wraps a group's menu.
func SidebarGroupContent(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "sidebar-group-content", "w-full text-sm")
}

// SidebarMenu is the <ul> of menu items.
func SidebarMenu(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Element("ul", attribsChildren...), "sidebar-menu", "flex w-full min-w-0 flex-col gap-1")
}

// SidebarMenuItem is one <li> in a [SidebarMenu].
func SidebarMenuItem(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Element("li", attribsChildren...), "sidebar-menu-item", "group/menu-item relative")
}

// SidebarMenuButton is the clickable nav button. Given an href it is a link,
// the <a> upstream renders with asChild for a navigation item. Mark the
// current item active with html.DataAttr("active", "true") (and
// aria-current="page" on a link). A leading icon stays visible when the
// sidebar collapses; the label clips.
func SidebarMenuButton(attribsChildren ...any) *mx.Element {
	e := buttonOrLink(attribsChildren...)
	return StyleSlot(e, "sidebar-menu-button",
		"peer/menu-button group/menu-button ring-sidebar-ring flex h-8 w-full items-center gap-2 overflow-hidden rounded-md p-2 text-left text-sm outline-hidden transition-[width,height,padding] group-has-data-[sidebar=menu-action]/menu-item:pr-8 hover:bg-sidebar-accent hover:text-sidebar-accent-foreground active:bg-sidebar-accent active:text-sidebar-accent-foreground focus-visible:ring-2 disabled:pointer-events-none disabled:opacity-50 aria-disabled:pointer-events-none aria-disabled:opacity-50 data-[active=true]:bg-sidebar-accent data-[active=true]:text-sidebar-accent-foreground data-[active=true]:font-medium [&>span:last-child]:truncate [&_svg]:size-4 [&_svg]:shrink-0 group-data-[state=collapsed]/sidebar-wrapper:justify-center group-data-[state=collapsed]/sidebar-wrapper:[&>span]:hidden")
}

// SidebarMenuAction renders an action button pinned to the right edge of a
// [SidebarMenuItem]; hidden when collapsed. When showOnHover is true, the
// button fades in on row hover, focus-within, or aria-expanded on md+ screens.
// Given an href it renders an <a>.
func SidebarMenuAction(showOnHover bool, attribsChildren ...any) *mx.Element {
	e := buttonOrLink(attribsChildren...)
	if e.AttribIndex("data-sidebar") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("sidebar", "menu-action"))
	}
	cls := "text-sidebar-foreground ring-sidebar-ring hover:bg-sidebar-accent hover:text-sidebar-accent-foreground peer-hover/menu-button:text-sidebar-accent-foreground absolute top-1.5 right-1 flex aspect-square w-5 items-center justify-center rounded-md p-0 outline-hidden transition-transform focus-visible:ring-2 group-data-[state=collapsed]/sidebar-wrapper:hidden after:absolute after:-inset-2 md:after:hidden [&>svg]:size-4 [&>svg]:shrink-0"
	if showOnHover {
		cls += " group-focus-within/menu-item:opacity-100 group-hover/menu-item:opacity-100 peer-data-[active=true]/menu-button:text-sidebar-accent-foreground aria-expanded:opacity-100 md:opacity-0"
	}
	return StyleSlot(e, "sidebar-menu-action", cls)
}

// SidebarMenuBadge is a count/indicator pinned to the right of a menu item.
func SidebarMenuBadge(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Span(attribsChildren...), "sidebar-menu-badge",
		"text-sidebar-foreground peer-hover/menu-button:text-sidebar-accent-foreground peer-data-[active=true]/menu-button:text-sidebar-accent-foreground pointer-events-none absolute top-1.5 right-1 flex h-5 min-w-5 items-center justify-center rounded-md px-1 text-xs font-medium tabular-nums select-none group-data-[state=collapsed]/sidebar-wrapper:hidden")
}

// SidebarMenuSkeleton renders a loading placeholder row inside a
// [SidebarMenuItem]. When showIcon is true, a leading square icon skeleton is
// rendered ahead of the label bar. The label width defaults deterministically
// to 70% via [--skeleton-width:70%] (upstream uses Math.random); override via
// html.Class("[--skeleton-width:60%]") or html.Style("--skeleton-width: 60%").
func SidebarMenuSkeleton(showIcon bool, attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("data-sidebar") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("sidebar", "menu-skeleton"))
	}
	var bars mx.Components
	if showIcon {
		bars = append(bars, Skeleton(html.DataAttr("sidebar", "menu-skeleton-icon"), html.Class("size-4 rounded-md")))
	}
	bars = append(bars, Skeleton(html.DataAttr("sidebar", "menu-skeleton-text"), html.Class("h-4 max-w-(--skeleton-width) flex-1")))
	e.Children = append(bars, e.Children...)
	return StyleSlot(e, "sidebar-menu-skeleton", "[--skeleton-width:70%] h-8 gap-2 rounded-md px-2 flex items-center")
}

// SidebarMenuSub is the nested <ul> of sub-items; hidden when collapsed.
func SidebarMenuSub(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Element("ul", attribsChildren...), "sidebar-menu-sub",
		"border-sidebar-border mx-3.5 flex min-w-0 translate-x-px flex-col gap-1 border-l px-2.5 py-0.5 group-data-[state=collapsed]/sidebar-wrapper:hidden")
}

// SidebarMenuSubItem is one <li> in a [SidebarMenuSub].
func SidebarMenuSubItem(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Element("li", attribsChildren...), "sidebar-menu-sub-item", "group/menu-sub-item relative")
}

// SidebarMenuSubButton is a sub-item link. Mark the active one with
// html.DataAttr("active", "true").
func SidebarMenuSubButton(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.A(attribsChildren...), "sidebar-menu-sub-button",
		"text-sidebar-foreground ring-sidebar-ring flex h-7 min-w-0 -translate-x-px items-center gap-2 overflow-hidden rounded-md px-2 text-sm outline-hidden hover:bg-sidebar-accent hover:text-sidebar-accent-foreground active:bg-sidebar-accent active:text-sidebar-accent-foreground focus-visible:ring-2 disabled:pointer-events-none disabled:opacity-50 aria-disabled:pointer-events-none aria-disabled:opacity-50 data-[active=true]:bg-sidebar-accent data-[active=true]:text-sidebar-accent-foreground data-[active=true]:font-medium [&>span:last-child]:truncate [&>svg]:size-4 [&>svg]:shrink-0 [&>svg]:text-sidebar-accent-foreground")
}
