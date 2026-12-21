package shadcn

import (
	"slices"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// menuScript is the once-emitted client function for menu keyboard nav and
// open-focus. menuKeyNav is wired via onkeydown on each menu Content; menuOpen
// via ontoggle. The script handles:
//
//   - ArrowDown / ArrowUp: roving focus through [role^=menuitem] items.
//   - Home / End: jump to first / last item.
//   - Letter / digit keys: typeahead (focus first item whose text starts).
//   - Escape: close the containing popover.
//   - ArrowRight on a submenu trigger: open its popover, focus first item.
//   - ArrowLeft inside a submenu (data-submenu="true"): close, refocus parent.
//   - On popover open: focus the first menuitem.
const menuScript = /*js*/ `if(!window.menuKeyNav){window.menuKeyNav=function(ev){var menu=ev.currentTarget;var items=Array.prototype.slice.call(menu.querySelectorAll('[role^="menuitem"]:not([aria-disabled="true"])'));if(!items.length)return;var active=document.activeElement;var idx=items.indexOf(active);var key=ev.key;if(key==='ArrowDown'){ev.preventDefault();items[(idx+1)%items.length].focus();}else if(key==='ArrowUp'){ev.preventDefault();items[(idx-1+items.length)%items.length].focus();}else if(key==='Home'){ev.preventDefault();items[0].focus();}else if(key==='End'){ev.preventDefault();items[items.length-1].focus();}else if(key==='Escape'){ev.preventDefault();var p=menu.closest('[popover]');if(p)try{p.hidePopover();}catch(e){}}else if(key==='ArrowRight'&&active&&active.hasAttribute('popovertarget')){ev.preventDefault();var sub=document.getElementById(active.getAttribute('popovertarget'));if(sub){try{sub.showPopover();}catch(e){}setTimeout(function(){var f=sub.querySelector('[role^="menuitem"]:not([aria-disabled="true"])');if(f)f.focus();},0);}}else if(key==='ArrowLeft'){var pop=menu.closest('[popover]');if(pop&&pop.getAttribute('data-submenu')==='true'){ev.preventDefault();try{pop.hidePopover();}catch(e){}var t=document.querySelector('[popovertarget="'+pop.id+'"]');if(t)t.focus();}}else if(key.length===1&&/^[a-zA-Z0-9]$/.test(key)){var k=key.toLowerCase();var start=(idx+1)%items.length;for(var i=0;i<items.length;i++){var c=items[(start+i)%items.length];if((c.textContent||'').trim().toLowerCase().startsWith(k)){c.focus();break;}}}};window.menuOpen=function(ev){var p=ev.currentTarget;var open=ev.newState==='open';var trig=document.querySelector('[popovertarget="'+p.id+'"]');if(trig)trig.setAttribute('aria-expanded',open?'true':'false');if(open){var i=p.querySelector('[role^="menuitem"]:not([aria-disabled="true"])');if(i)i.focus();}};}`

// menuContentClasses is the shared shadcn menu content class set
// (bases/base/ui/{dropdown-menu,context-menu,menubar}.tsx + style-vega.css).
// Positioning-library z-50, max-h/origin custom-property, and animation
// classes are dropped (top-layer + CSS anchor positioning handle them).
// cn-menu-translucent is a CLI opt-in hook, not expanded in default vega.
const menuContentClasses = "ring-foreground/10 bg-popover text-popover-foreground min-w-32 overflow-x-hidden overflow-y-auto rounded-md p-1 shadow-md ring-1 outline-none"

// menuItemClasses styles a menu item. data-[disabled]:* / data-[inset]:* /
// data-[variant=destructive]:* target caller-supplied attributes.
const menuItemClasses = "focus:bg-accent focus:text-accent-foreground data-[variant=destructive]:text-destructive data-[variant=destructive]:focus:bg-destructive/10 dark:data-[variant=destructive]:focus:bg-destructive/20 data-[variant=destructive]:focus:text-destructive data-[variant=destructive]:*:[svg]:text-destructive not-data-[variant=destructive]:focus:**:text-accent-foreground relative flex cursor-default items-center gap-2 rounded-sm px-2 py-1.5 text-sm outline-hidden select-none data-[inset]:pl-8 data-[disabled]:pointer-events-none data-[disabled]:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4"

// menuSubTriggerClasses styles a submenu trigger item. Base UI's data-open:*
// and data-popup-open:* are rewritten to aria-expanded:* (flipped by menuOpen).
const menuSubTriggerClasses = "focus:bg-accent focus:text-accent-foreground aria-expanded:bg-accent aria-expanded:text-accent-foreground not-data-[variant=destructive]:focus:**:text-accent-foreground flex cursor-default items-center gap-2 rounded-sm px-2 py-1.5 text-sm outline-hidden select-none data-[inset]:pl-8 data-[disabled]:pointer-events-none data-[disabled]:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4"

// menuCheckRadioItemClasses styles dropdown/context checkbox & radio items
// (indicator on the right in vega).
const menuCheckRadioItemClasses = "focus:bg-accent focus:text-accent-foreground focus:**:text-accent-foreground relative flex cursor-default items-center gap-2 rounded-sm py-1.5 pr-8 pl-2 text-sm outline-hidden select-none data-[inset]:pl-8 data-[disabled]:pointer-events-none data-[disabled]:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4"

// menubarCheckRadioItemClasses styles menubar checkbox & radio items
// (indicator stays on the left in vega).
const menubarCheckRadioItemClasses = "focus:bg-accent focus:text-accent-foreground focus:**:text-accent-foreground relative flex cursor-default items-center gap-2 rounded-md py-1.5 pr-2 pl-8 text-sm outline-hidden select-none data-[inset]:pl-8 data-[disabled]:pointer-events-none data-[disabled]:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4"

// menuLabelClasses styles a dropdown/context menu label heading.
const menuLabelClasses = "text-muted-foreground px-2 py-1.5 text-xs font-medium data-[inset]:pl-8"

// menubarLabelClasses styles a menubar label heading.
const menubarLabelClasses = "px-2 py-1.5 text-sm font-medium data-[inset]:pl-8"

// menuSeparatorClasses styles a menu separator line.
const menuSeparatorClasses = "bg-border -mx-1 my-1 h-px"

// menuShortcutClasses styles a keyboard-shortcut hint on the right of an item.
const menuShortcutClasses = "text-muted-foreground ml-auto text-xs tracking-widest"

// menuFamily holds the slot names and static Tailwind class literals for one
// menu family (DropdownMenu, ContextMenu, Menubar). Keeping every utility
// class as a complete static literal ensures Tailwind v4's source scanner
// emits the group/* and group-focus/* rules without dynamic concatenation.
type menuFamily struct {
	contentSlot              string
	subContentSlot           string
	contentExtra             string
	itemSlot                 string
	itemGroupClass           string
	shortcutSlot             string
	shortcutGroupFocusClass  string
	checkboxSlot             string
	radioSlot                string
	checkRadioItemClasses    string
	checkboxIndicatorClasses string
	radioIndicatorClasses    string
	labelSlot                string
	labelClasses             string
	separatorSlot            string
	groupSlot                string
	radioGroupSlot           string
	subTriggerSlot           string
}

var (
	dropdownMenu = menuFamily{
		contentSlot:              "dropdown-menu-content",
		subContentSlot:           "dropdown-menu-sub-content",
		itemSlot:                 "dropdown-menu-item",
		itemGroupClass:           "group/dropdown-menu-item",
		shortcutSlot:             "dropdown-menu-shortcut",
		shortcutGroupFocusClass:  "group-focus/dropdown-menu-item:text-accent-foreground",
		checkboxSlot:             "dropdown-menu-checkbox-item",
		radioSlot:                "dropdown-menu-radio-item",
		checkRadioItemClasses:    menuCheckRadioItemClasses,
		checkboxIndicatorClasses: "pointer-events-none absolute right-2 flex items-center justify-center",
		radioIndicatorClasses:    "pointer-events-none absolute right-2 flex items-center justify-center [&>svg]:size-2",
		labelSlot:                "dropdown-menu-label",
		labelClasses:             menuLabelClasses,
		separatorSlot:            "dropdown-menu-separator",
		groupSlot:                "dropdown-menu-group",
		radioGroupSlot:           "dropdown-menu-radio-group",
		subTriggerSlot:           "dropdown-menu-sub-trigger",
	}
	contextMenu = menuFamily{
		contentSlot:              "context-menu-content",
		subContentSlot:           "context-menu-sub-content",
		contentExtra:             "min-w-36",
		itemSlot:                 "context-menu-item",
		itemGroupClass:           "group/context-menu-item",
		shortcutSlot:             "context-menu-shortcut",
		shortcutGroupFocusClass:  "group-focus/context-menu-item:text-accent-foreground",
		checkboxSlot:             "context-menu-checkbox-item",
		radioSlot:                "context-menu-radio-item",
		checkRadioItemClasses:    menuCheckRadioItemClasses,
		checkboxIndicatorClasses: "pointer-events-none absolute right-2 flex items-center justify-center",
		radioIndicatorClasses:    "pointer-events-none absolute right-2 flex items-center justify-center [&>svg]:size-2",
		labelSlot:                "context-menu-label",
		labelClasses:             menuLabelClasses,
		separatorSlot:            "context-menu-separator",
		groupSlot:                "context-menu-group",
		radioGroupSlot:           "context-menu-radio-group",
		subTriggerSlot:           "context-menu-sub-trigger",
	}
	menubar = menuFamily{
		contentSlot:              "menubar-content",
		subContentSlot:           "menubar-sub-content",
		contentExtra:             "min-w-36",
		itemSlot:                 "menubar-item",
		itemGroupClass:           "group/menubar-item",
		shortcutSlot:             "menubar-shortcut",
		shortcutGroupFocusClass:  "group-focus/menubar-item:text-accent-foreground",
		checkboxSlot:             "menubar-checkbox-item",
		radioSlot:                "menubar-radio-item",
		checkRadioItemClasses:    menubarCheckRadioItemClasses,
		checkboxIndicatorClasses: "pointer-events-none absolute left-2 flex size-4 items-center justify-center [&_svg:not([class*='size-'])]:size-4",
		radioIndicatorClasses:    "pointer-events-none absolute left-2 flex size-4 items-center justify-center [&>svg]:size-2",
		labelSlot:                "menubar-label",
		labelClasses:             menubarLabelClasses,
		separatorSlot:            "menubar-separator",
		groupSlot:                "menubar-group",
		radioGroupSlot:           "menubar-radio-group",
		subTriggerSlot:           "menubar-sub-trigger",
	}
)

// content builds the popover content <div> shared by DropdownMenuContent,
// ContextMenuContent, MenubarContent and the *SubContent variants.
// anchored=true wires CSS anchor positioning (used by dropdown / menubar /
// sub-menus); anchored=false skips it so the script can pixel-position at the
// cursor (used by [ContextMenu]). submenu marks this as a sub-popover (the
// menuKeyNav ArrowLeft handler then closes it and refocuses the parent trigger).
func (f menuFamily) content(popoverID string, side PopoverSide, anchored, submenu bool, attribsChildren ...any) *mx.Element {
	if err := validateID(popoverID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(append(slices.Clip(attribsChildren), html.ScriptJS(menuScript))...)
	if e.AttribIndex("id") < 0 {
		e.Attribs = append(e.Attribs, html.ID(popoverID))
	}
	if e.AttribIndex("popover") < 0 {
		e.Attribs = append(e.Attribs, html.PopoverAuto)
	}
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("menu"))
	}
	if e.AttribIndex("tabindex") < 0 {
		e.Attribs = append(e.Attribs, html.TabIndex(-1))
	}
	if e.AttribIndex("onkeydown") < 0 {
		e.Attribs = append(e.Attribs, html.OnKeyDown("menuKeyNav(event)"))
	}
	if e.AttribIndex("ontoggle") < 0 {
		e.Attribs = append(e.Attribs, html.OnToggle("menuOpen(event)"))
	}
	if submenu {
		e.Attribs = append(e.Attribs, html.DataAttr("submenu", "true"))
	}
	if anchored {
		mergeStyle(e, popoverContentStyle(popoverID, side))
	}
	slot := f.contentSlot
	cls := menuContentClasses
	if submenu {
		slot = f.subContentSlot
		cls = Cn(cls, "shadow-lg")
	} else if f.contentExtra != "" {
		cls = Cn(cls, f.contentExtra)
	}
	return StyleSlot(e, slot, cls)
}

// item builds a generic menu item <div role=menuitem tabindex=-1>.
func (f menuFamily) item(attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("menuitem"))
	}
	if e.AttribIndex("tabindex") < 0 {
		e.Attribs = append(e.Attribs, html.TabIndex(-1))
	}
	return StyleSlot(e, f.itemSlot, f.itemGroupClass+" "+menuItemClasses)
}

// checkboxItem builds a checkbox-style menu item. checked drives aria-checked
// and whether the iconCheck indicator is rendered.
func (f menuFamily) checkboxItem(checked bool, attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("menuitemcheckbox"))
	}
	if e.AttribIndex("aria-checked") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-checked", boolStr(checked)))
	}
	if e.AttribIndex("tabindex") < 0 {
		e.Attribs = append(e.Attribs, html.TabIndex(-1))
	}
	indicator := html.SpanClass(f.checkboxIndicatorClasses)
	if checked {
		indicator.Children = mx.Components{iconCheck()}
	}
	e.Children = append(mx.Components{indicator}, e.Children...)
	return StyleSlot(e, f.checkboxSlot, f.checkRadioItemClasses)
}

// radioItem builds a radio-style menu item. name + value identify the item
// within a radio group; selected drives aria-checked and the iconCircle
// indicator. The caller's onclick (or hx-*) handles the actual state change.
func (f menuFamily) radioItem(name, value string, selected bool, attribsChildren ...any) *mx.Element {
	if err := validateID(name); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("menuitemradio"))
	}
	if e.AttribIndex("aria-checked") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-checked", boolStr(selected)))
	}
	if e.AttribIndex("tabindex") < 0 {
		e.Attribs = append(e.Attribs, html.TabIndex(-1))
	}
	e.Attribs = append(e.Attribs,
		html.DataAttr("radio-group", name),
		html.DataAttr("value", value),
	)
	indicator := html.SpanClass(f.radioIndicatorClasses)
	if selected {
		indicator.Children = mx.Components{iconCircle()}
	}
	e.Children = append(mx.Components{indicator}, e.Children...)
	return StyleSlot(e, f.radioSlot, f.checkRadioItemClasses)
}

// label renders a non-interactive label inside a menu.
func (f menuFamily) label(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), f.labelSlot, f.labelClasses)
}

// separator renders a horizontal divider between menu sections.
func (f menuFamily) separator(attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("separator"))
	}
	return StyleSlot(e, f.separatorSlot, menuSeparatorClasses)
}

// group renders a logical group of menu items (role="group").
func (f menuFamily) group(attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("group"))
	}
	return StyleSlot(e, f.groupSlot, "")
}

// radioGroup renders a group of radio items sharing one name.
func (f menuFamily) radioGroup(name string, attribsChildren ...any) *mx.Element {
	if err := validateID(name); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("group"))
	}
	if e.AttribIndex("data-radio-group") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("radio-group", name))
	}
	return StyleSlot(e, f.radioGroupSlot, "")
}

// shortcut renders a keyboard-shortcut hint floated to the right of an item.
func (f menuFamily) shortcut(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Span(attribsChildren...), f.shortcutSlot, menuShortcutClasses+" "+f.shortcutGroupFocusClass)
}

// subTrigger builds a menu item that opens a sub-popover. It uses
// popoverButton-equivalent attribs plus the menuitem role and a chevron-right
// indicator on the right.
func (f menuFamily) subTrigger(popoverID string, attribsChildren ...any) *mx.Element {
	if err := validateID(popoverID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("menuitem"))
	}
	if e.AttribIndex("tabindex") < 0 {
		e.Attribs = append(e.Attribs, html.TabIndex(-1))
	}
	if e.AttribIndex("popovertarget") < 0 {
		e.Attribs = append(e.Attribs, html.PopoverTarget(popoverID))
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
	mergeStyle(e, popoverAnchorStyle(popoverID))
	e.Children = append(e.Children, html.SpanClass("ml-auto", iconChevronRight()))
	return StyleSlot(e, f.subTriggerSlot, menuSubTriggerClasses)
}
