package shadcn

import (
	"slices"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// contextMenuScript positions a popover at the cursor on right-click and
// opens it. CSS anchor positioning is element-relative, not cursor-relative,
// so the script sets inline position via clientX/clientY. Also resets the
// popover's default margin: auto and any position-anchor that might be set.
const contextMenuScript = /*js*/ `'use strict';
if(!window.contextMenuOpen){
  function show(t,id,x,y,opener=t) {
    const p=document.getElementById(id);
    if(!p || !t.isConnected)return;
    clearTimeout(t.mxPress);
    if(t.mxTouch)t.mxTouch.opened=p;
    p.mxOpener=opener;
    Object.assign(p.style,{position:'fixed',inset:'auto',margin:'0',positionAnchor:'none',
      maxWidth:'100vw',maxHeight:'100vh',overflow:'auto'});
    if(!p.matches(':popover-open'))p.showPopover({source:opener});
    p.style.left=Math.max(0,Math.min(x,innerWidth-p.offsetWidth))+'px';
    p.style.top=Math.max(0,Math.min(y,innerHeight-p.offsetHeight))+'px';
  }
  window.contextMenuOpen=function(e,id){
    if(e.defaultPrevented)return;
    e.preventDefault();
    show(e.currentTarget,id,e.clientX,e.clientY);
  };
  window.mxContextKey=function(e,id){
    if(e.defaultPrevented || !(e.key==='ContextMenu'||(e.shiftKey&&e.key==='F10')))return;
    e.preventDefault();
    const t=e.currentTarget, r=t.getBoundingClientRect();
    show(t,id,r.left,r.bottom,e.target);
    // Some platforms dispatch contextmenu on keyup, after focus moves.
    // A new physical pointer gesture always takes precedence.
    const p=document.getElementById(id);
    if(!p?.matches(':popover-open'))return;
    const controller=new AbortController(), options={capture:true,signal:controller.signal};
    const stop=()=>controller.abort();
    document.addEventListener('contextmenu',ev=>{
      if(p.matches(':popover-open') && (p.contains(ev.target)||t.contains(ev.target)))ev.preventDefault();
      stop();
    },options);
    document.addEventListener('pointerdown',stop,options);
    document.addEventListener('keyup',ev=>{
      if(ev.key===e.key)setTimeout(stop,0);
    },options);
    p.addEventListener('beforetoggle',stop,options);
    window.addEventListener('blur',stop,{signal:controller.signal});
  };
  window.mxContextPress=function(e,id){
    if(e.pointerType!=='touch')return;
    const t=e.currentTarget,x=e.clientX,y=e.clientY;
    if(e.type==='pointerdown'){
      clearTimeout(t.mxPress);
      t.mxTouch=null;
      if(!e.isPrimary || e.defaultPrevented)return;
      const popup=document.getElementById(id);
      t.mxTouch={x,y,pointer:e.pointerId};
      t.mxPress=setTimeout(()=>{
        if(popup && document.getElementById(id)===popup)show(t,id,x,y);
      },500);
      return;
    }
    const touch=t.mxTouch;
    if(!touch || touch.pointer!==e.pointerId)return;
    if(e.type==='pointermove' && Math.hypot(x-touch.x,y-touch.y)<=10)return;
    clearTimeout(t.mxPress);
    t.mxTouch=null;
    const p=touch.opened;
    if(e.type!=='pointerup' || !p?.matches(':popover-open'))return;
    // The press began outside the popup. Its release can light-dismiss
    // the popup and generate a click on whatever is now under the finger.
    const controller=new AbortController(), options={capture:true,signal:controller.signal};
    const stop=()=>controller.abort();
    document.addEventListener('pointerdown',stop,options);
    const restore=()=>{
      if(p===document.getElementById(id) && !p.matches(':popover-open'))show(t,id,touch.x,touch.y);
    };
    document.addEventListener('click',ev=>{
      if(ev.pointerId!==touch.pointer && ev.pointerType!=='touch')return;
      ev.preventDefault();
      ev.stopPropagation();
      restore();
      stop();
    },options);
    setTimeout(stop,500);
    setTimeout(restore,0);
  };
}`

// ContextMenu wraps a right-click trigger area and its popover menu. It is
// purely structural; the trigger and content are linked by the menuID passed
// to [ContextMenuTrigger] and [ContextMenuContent].
//
// shadcn/ui's ContextMenu is Radix-driven (Provider + Root + Trigger + Portal
// + Content). This port replaces all of that with a native [popover] content
// element plus a tiny inline script that prevents the browser's native
// context menu, positions the popover at the cursor, and shows it. Keyboard
// navigation reuses the same menuKeyNav script as [DropdownMenu].
func ContextMenu(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "context-menu", "")
}

// ContextMenuTrigger renders the wrapping area whose right-click opens the
// menu. It is a <div> (not a button) so any content — a card, a list item, a
// canvas — can serve as the trigger zone. menuID is validated.
//
// Defaults: oncontextmenu="contextMenuOpen(event,'{menuID}')". The script is
// emitted once per document. Providing a pointerdown, pointerup, pointermove
// or pointercancel handler takes over the entire long-press gesture.
func ContextMenuTrigger(menuID string, attribsChildren ...any) *mx.Element {
	if err := validateID(menuID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(append(slices.Clip(attribsChildren), html.ScriptJSOnce(contextMenuScript))...)
	if e.AttribIndex("oncontextmenu") < 0 {
		e.Attribs = append(e.Attribs, html.OnContextMenu("contextMenuOpen(event,'"+menuID+"')"))
	}
	if e.AttribIndex("tabindex") < 0 {
		e.Attribs = append(e.Attribs, html.TabIndex(0))
	}
	if e.AttribIndex("onkeydown") < 0 {
		e.Attribs = append(e.Attribs, html.OnKeyDown("mxContextKey(event,'"+menuID+"')"))
	}
	// The timer and its cancellation handlers must be installed together.
	press := []string{"onpointerdown", "onpointerup", "onpointercancel", "onpointermove"}
	if !slices.ContainsFunc(press, func(name string) bool { return e.AttribIndex(name) >= 0 }) {
		for _, name := range press {
			e.Attribs = append(e.Attribs, html.Attrib(name, "mxContextPress(event,'"+menuID+"')"))
		}
	}
	return StyleSlot(e, "context-menu-trigger", "select-none")
}

// ContextMenuContent renders the popover menu body. Unlike
// [DropdownMenuContent] it carries no CSS anchor positioning — the
// contextMenuOpen script sets top/left from the cursor at click time.
func ContextMenuContent(menuID string, attribsChildren ...any) *mx.Element {
	return contextMenu.content(menuID, "", false, false, attribsChildren...)
}

// ContextMenuItem renders one selectable item; same shape as [DropdownMenuItem].
func ContextMenuItem(attribsChildren ...any) *mx.Element {
	return contextMenu.item(attribsChildren...)
}

// ContextMenuLabel renders a non-interactive section heading.
func ContextMenuLabel(attribsChildren ...any) *mx.Element {
	return contextMenu.label(attribsChildren...)
}

// ContextMenuSeparator renders a horizontal divider.
func ContextMenuSeparator(attribsChildren ...any) *mx.Element {
	return contextMenu.separator(attribsChildren...)
}

// ContextMenuGroup groups related items (role="group").
func ContextMenuGroup(attribsChildren ...any) *mx.Element {
	return contextMenu.group(attribsChildren...)
}

// ContextMenuShortcut renders a keyboard-shortcut hint floated to the right.
func ContextMenuShortcut(attribsChildren ...any) *mx.Element {
	return contextMenu.shortcut(attribsChildren...)
}

// ContextMenuCheckboxItem renders a checkbox-style item; checked drives the
// indicator.
func ContextMenuCheckboxItem(checked bool, attribsChildren ...any) *mx.Element {
	return contextMenu.checkboxItem(checked, attribsChildren...)
}

// ContextMenuRadioGroup groups a set of [ContextMenuRadioItem]s.
func ContextMenuRadioGroup(name string, attribsChildren ...any) *mx.Element {
	return contextMenu.radioGroup(name, attribsChildren...)
}

// ContextMenuRadioItem renders one radio-style item.
func ContextMenuRadioItem(name, value string, selected bool, attribsChildren ...any) *mx.Element {
	return contextMenu.radioItem(name, value, selected, attribsChildren...)
}

// ContextMenuSub wraps a sub-menu trigger and its sub-popover.
func ContextMenuSub(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "context-menu-sub", "")
}

// ContextMenuSubTrigger renders a menu item that opens its sub-popover.
func ContextMenuSubTrigger(subID string, attribsChildren ...any) *mx.Element {
	return contextMenu.subTrigger(subID, attribsChildren...)
}

// ContextMenuSubContent renders the sub-menu body, anchored to its trigger
// (the parent ContextMenu's content is positioned at the cursor, but the
// sub-menu is anchored to its parent SubTrigger like a normal sub-popover).
func ContextMenuSubContent(subID string, attribsChildren ...any) *mx.Element {
	return contextMenu.content(subID, PopoverRight, true, true, attribsChildren...)
}
