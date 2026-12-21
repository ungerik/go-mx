//go:generate go -C ../tools tool go-enum ../shadcn/$GOFILE

package shadcn

import (
	"context"
	"fmt"
	"slices"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// TabsOrientation selects a [Tabs] container's layout and arrow-key axis. It
// implements [mx.Attrib], rendering as data-orientation="…" — pass it directly
// in [Tabs]'s arguments.
type TabsOrientation string //#enum

const (
	// TabsHorizontal lays triggers out in a row above the panel (the default).
	TabsHorizontal TabsOrientation = "horizontal"
	// TabsVertical stacks triggers in a column beside the panel.
	TabsVertical TabsOrientation = "vertical"
)

// Valid indicates if o is any of the valid values for TabsOrientation
func (o TabsOrientation) Valid() bool {
	switch o {
	case
		TabsHorizontal,
		TabsVertical:
		return true
	}
	return false
}

// Validate returns an error if o is none of the valid values for TabsOrientation
func (o TabsOrientation) Validate() error {
	if !o.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.TabsOrientation", o)
	}
	return nil
}

// ValidOr returns o if it is any of the valid values for TabsOrientation, else defaultVal
func (o TabsOrientation) ValidOr(defaultVal TabsOrientation) TabsOrientation {
	if o.Valid() {
		return o
	}
	return defaultVal
}

// Enums returns all valid values for TabsOrientation
func (TabsOrientation) Enums() []TabsOrientation {
	return []TabsOrientation{
		TabsHorizontal,
		TabsVertical,
	}
}

// EnumStrings returns all valid values for TabsOrientation as strings
func (TabsOrientation) EnumStrings() []string {
	return []string{
		"horizontal",
		"vertical",
	}
}

// String implements the fmt.Stringer interface for TabsOrientation
func (o TabsOrientation) String() string {
	return string(o)
}

// AttribName implements [mx.Attrib].
func (TabsOrientation) AttribName() string { return "data-orientation" }

// AttribValue implements [mx.Attrib].
func (o TabsOrientation) AttribValue(context.Context) (string, error) {
	if err := o.Validate(); err != nil {
		return "", err
	}
	return string(o), nil
}

// TabsListVariant selects a [TabsList]'s visual style. It implements
// [mx.Attrib], rendering as data-variant="…" — pass it directly in
// [TabsList]'s arguments.
type TabsListVariant string //#enum

const (
	// TabsListDefault renders the muted pill container (the default).
	TabsListDefault TabsListVariant = "default"
	// TabsListLine renders a transparent bar with an active underline/sideline.
	TabsListLine TabsListVariant = "line"
)

// Valid indicates if v is any of the valid values for TabsListVariant
func (v TabsListVariant) Valid() bool {
	switch v {
	case
		TabsListDefault,
		TabsListLine:
		return true
	}
	return false
}

// Validate returns an error if v is none of the valid values for TabsListVariant
func (v TabsListVariant) Validate() error {
	if !v.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.TabsListVariant", v)
	}
	return nil
}

// ValidOr returns v if it is any of the valid values for TabsListVariant, else defaultVal
func (v TabsListVariant) ValidOr(defaultVal TabsListVariant) TabsListVariant {
	if v.Valid() {
		return v
	}
	return defaultVal
}

// Enums returns all valid values for TabsListVariant
func (TabsListVariant) Enums() []TabsListVariant {
	return []TabsListVariant{
		TabsListDefault,
		TabsListLine,
	}
}

// EnumStrings returns all valid values for TabsListVariant as strings
func (TabsListVariant) EnumStrings() []string {
	return []string{
		"default",
		"line",
	}
}

// String implements the fmt.Stringer interface for TabsListVariant
func (v TabsListVariant) String() string {
	return string(v)
}

// AttribName implements [mx.Attrib].
func (TabsListVariant) AttribName() string { return "data-variant" }

// AttribValue implements [mx.Attrib].
func (v TabsListVariant) AttribValue(context.Context) (string, error) {
	if err := v.Validate(); err != nil {
		return "", err
	}
	return string(v), nil
}

// tabsSelectScript is the once-emitted client script that drives tab
// switching and keyboard navigation.
//
//   - tabsSelect(id, value) scopes to a single Tabs instance by
//     [data-tabs="{id}"] so multiple Tabs can coexist on a page without
//     colliding. Triggers opt out by passing any hx-* attribute (see
//     [TabsTrigger]) — then htmx drives the swap instead.
//   - tabsSelect.key(event) is wired via onkeydown on [TabsList] and
//     implements WAI-ARIA APG tabs keyboard navigation with automatic
//     activation: ArrowRight/ArrowLeft (reversed in RTL, or ArrowDown/ArrowUp
//     when the list carries aria-orientation="vertical" or the list /
//     enclosing Tabs carries data-orientation="vertical") move focus to the
//     next/previous enabled visible trigger with wrap, Home/End jump to the
//     first/last enabled visible trigger, disabled (including fieldset
//     disabled), aria-disabled="true", hidden, and inert triggers are skipped,
//     roving tabindex stays in sync, and the newly focused trigger is clicked
//     so both the default tabsSelect and caller onclick / hx-* handlers run.
//     Modified keys (Ctrl/Alt/Meta), IME composition, and defaultPrevented
//     events are ignored.
const tabsSelectScript = /*js*/ `if(!window.tabsSelect){` +
	`window.tabsSelect=function(id,value){` +
	`var r=document.querySelector('[data-tabs="'+id+'"]');if(!r)return;` +
	`r.querySelectorAll('[data-slot="tabs-trigger"]').forEach(function(t){var on=t.getAttribute('data-tabs-value')===value;t.setAttribute('aria-selected',on);t.setAttribute('tabindex',on?'0':'-1');});` +
	`r.querySelectorAll('[data-slot="tabs-content"]').forEach(function(p){if(p.getAttribute('data-tabs-value')===value)p.removeAttribute('hidden');else p.setAttribute('hidden','');});` +
	`};}` +
	`if(!window.tabsSelect.key){` +
	`window.tabsSelect.key=function(e){` +
	`if(e.defaultPrevented||e.isComposing||e.keyCode===229||e.ctrlKey||e.altKey||e.metaKey)return;` +
	`var l=e.currentTarget,cur=e.target&&e.target.closest?e.target.closest('[data-slot="tabs-trigger"]'):null;if(!cur)return;` +
	`var all=Array.prototype.slice.call(l.querySelectorAll('[data-slot="tabs-trigger"]')),i=all.indexOf(cur);if(i<0)return;` +
	`var o=l.getAttribute('aria-orientation')||l.getAttribute('data-orientation');` +
	`if(!o){var r=l.closest('[data-tabs],[data-slot="tabs"]');if(r)o=r.getAttribute('data-orientation');}` +
	`var v=o==='vertical',k=e.key,d=0,home=k==='Home',end=k==='End';` +
	`if(k===(v?'ArrowDown':'ArrowRight'))d=1;else if(k===(v?'ArrowUp':'ArrowLeft'))d=-1;else if(!home&&!end)return;` +
	`if(!v&&window.getComputedStyle&&getComputedStyle(l).direction==='rtl')d=-d;` +
	`var inrt=function(t){for(var p=t;p;p=p.parentElement){if(p.inert||p.hasAttribute('inert'))return true;if(p.tagName==='DIALOG'&&p.open&&p.matches&&p.matches(':modal'))return false;}return false;};` +
	`var dis=function(t){return t.disabled||t.hidden||t.getAttribute('aria-disabled')==='true'||(t.matches&&t.matches(':disabled'))||inrt(t)||(t.getClientRects&&!t.getClientRects().length)||(window.getComputedStyle&&getComputedStyle(t).visibility==='hidden');};` +
	`var next=null,n=all.length;` +
	`if(home){for(var j=0;j<n;j++)if(!dis(all[j])){next=all[j];break;}}` +
	`else if(end){for(var j=n-1;j>=0;j--)if(!dis(all[j])){next=all[j];break;}}` +
	`else{for(var s=1;s<=n;s++){var c=all[(i+d*s+n)%n];if(!dis(c)){next=c;break;}}}` +
	`if(!next)return;` +
	`e.preventDefault();` +
	`if(next===cur){all.forEach(function(t){t.setAttribute('tabindex',t===next?'0':'-1');});return;}` +
	`next.focus();` +
	`if(document.activeElement!==next)return;` +
	`all.forEach(function(t){t.setAttribute('tabindex',t===next?'0':'-1');});` +
	`next.click();` +
	`};}`

// Tabs renders a shadcn/ui tabs container as a <div>. id is a stable identifier
// that scopes the shared tabsSelect script to this Tabs instance, so several
// Tabs can coexist without coordination; it is validated with the shared
// validateID rules.
//
// shadcn/ui's Tabs is Radix-driven. This port keeps the same accessible
// markup — role="tablist", role="tab", role="tabpanel", aria-selected,
// aria-controls, aria-labelledby — and drives the switching and keyboard
// navigation with one short inline <script> emitted once per Tabs (guarded
// with if(!window.tabsSelect)). Triggers opt into htmx by passing an hx-*
// attribute; see [TabsTrigger].
func Tabs(id string, attribsChildren ...any) *mx.Element {
	if err := validateID(id); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(append(attribsChildren, html.ScriptJS(tabsSelectScript))...)
	if e.AttribIndex("data-tabs") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("tabs", id))
	}
	if e.AttribIndex("data-orientation") < 0 {
		e.Attribs = append(e.Attribs, TabsHorizontal)
	}
	e = StyleSlot(e, "tabs", "group/tabs flex gap-2 data-[orientation=horizontal]:flex-col")
	markVerticalTabsLists(e)
	return e
}

// markVerticalTabsLists gives every [TabsList] child of a vertical [Tabs]
// aria-orientation="vertical" (unless the caller set one), so assistive
// technology announces the vertical tablist that the layout and the arrow-key
// handling already follow. It runs after [StyleSlot] so repeated orientation
// attributes follow last-wins deduplication, and clones each modified element
// (and enclosing mx.Components slices) so caller-owned components are never
// mutated.
func markVerticalTabsLists(tabs *mx.Element) {
	i := tabs.AttribIndex("data-orientation")
	if i < 0 {
		return
	}
	o, err := tabs.Attribs[i].AttribValue(context.Background())
	if err != nil || o != string(TabsVertical) {
		return
	}
	tabs.Children, _ = cloneVerticalTabsLists(tabs.Children)
}

func cloneVerticalTabsLists(children mx.Components) (mx.Components, bool) {
	var out mx.Components
	changed := false
	for idx, c := range children {
		switch v := c.(type) {
		case *mx.Element:
			if v == nil || v.AttribIndex("aria-orientation") >= 0 {
				continue
			}
			j := v.AttribIndex("data-slot")
			if j < 0 {
				continue
			}
			slot, err := v.Attribs[j].AttribValue(context.Background())
			if err != nil || slot != "tabs-list" {
				continue
			}
			cloned := *v
			cloned.Attribs = append(slices.Clone(v.Attribs), html.Attrib("aria-orientation", "vertical"))
			if !changed {
				out = slices.Clone(children)
				changed = true
			}
			out[idx] = &cloned
		case mx.Components:
			next, subChanged := cloneVerticalTabsLists(v)
			if subChanged {
				if !changed {
					out = slices.Clone(children)
					changed = true
				}
				out[idx] = next
			}
		}
	}
	if !changed {
		return children, false
	}
	return out, true
}

// tabsListBaseClasses are the variant-independent [TabsList] classes
// (bases/base/ui/tabs.tsx + style-vega.css). Variant-specific background and
// radius classes are picked per effective data-variant so a caller class like
// html.Class("bg-card") overrides bg-transparent on [TabsListLine] via [Cn].
const tabsListBaseClasses = "group/tabs-list text-muted-foreground inline-flex w-fit items-center justify-center rounded-lg p-[3px] group-data-[orientation=horizontal]/tabs:h-9 group-data-[orientation=vertical]/tabs:h-fit group-data-[orientation=vertical]/tabs:flex-col"

// TabsList renders the row of triggers as a <div role="tablist">.
//
// Defaults (overridable): role="tablist", data-variant="default" (pass
// [TabsListLine] for upstream's underline tab bar), and a guarded onkeydown
// calling tabsSelect.key(event) (wired to the keyboard navigation handler
// emitted by [Tabs], no-op if TabsList is rendered standalone without Tabs).
// Pass [TabsVertical] on [Tabs] (or html.Attrib("aria-orientation", "vertical")
// on TabsList) for vertical layout and arrow-key navigation.
func TabsList(attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("tablist"))
	}
	variant := string(TabsListDefault)
	foundVariant := false
	for i := len(e.Attribs) - 1; i >= 0; i-- {
		a := e.Attribs[i]
		if mx.IsNilAttrib(a) || a.AttribName() != "data-variant" {
			continue
		}
		foundVariant = true
		v, err := a.AttribValue(context.Background())
		if err == nil && v != "" {
			variant = v
		}
		break
	}
	if !foundVariant {
		e.Attribs = append(e.Attribs, TabsListDefault)
	}
	if e.AttribIndex("onkeydown") < 0 {
		e.Attribs = append(e.Attribs, html.OnKeyDown("if(window.tabsSelect&&tabsSelect.key)tabsSelect.key(event)"))
	}
	variantClasses := "bg-muted"
	if variant == string(TabsListLine) {
		variantClasses = "gap-1 rounded-none bg-transparent"
	}
	return StyleSlot(e, "tabs-list", Cn(tabsListBaseClasses, variantClasses))
}

// tabsTriggerClasses is shadcn/ui's TabsTrigger class string (bases/base/ui/
// tabs.tsx + style-vega.css) with Base UI's data-active:* rewritten to
// aria-selected:* and data-horizontal:/data-vertical: rewritten to
// data-[orientation=…]:.
const tabsTriggerClasses = "aria-selected:bg-background aria-selected:text-foreground dark:aria-selected:text-foreground focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:outline-ring dark:aria-selected:border-input dark:aria-selected:bg-input/30 text-foreground/60 hover:text-foreground dark:text-muted-foreground dark:hover:text-foreground relative inline-flex h-[calc(100%-1px)] flex-1 items-center justify-center gap-1.5 rounded-md border border-transparent px-2 py-1 text-sm font-medium whitespace-nowrap transition-all group-data-[orientation=vertical]/tabs:w-full group-data-[orientation=vertical]/tabs:justify-start focus-visible:ring-[3px] focus-visible:outline-1 disabled:pointer-events-none disabled:opacity-50 aria-disabled:pointer-events-none aria-disabled:opacity-50 group-data-[variant=default]/tabs-list:aria-selected:shadow-sm group-data-[variant=line]/tabs-list:bg-transparent group-data-[variant=line]/tabs-list:aria-selected:bg-transparent group-data-[variant=line]/tabs-list:aria-selected:shadow-none dark:group-data-[variant=line]/tabs-list:aria-selected:border-transparent dark:group-data-[variant=line]/tabs-list:aria-selected:bg-transparent after:absolute after:bg-foreground after:opacity-0 after:transition-opacity group-data-[orientation=horizontal]/tabs:after:inset-x-0 group-data-[orientation=horizontal]/tabs:after:bottom-[-5px] group-data-[orientation=horizontal]/tabs:after:h-0.5 group-data-[orientation=vertical]/tabs:after:inset-y-0 group-data-[orientation=vertical]/tabs:after:-right-1 group-data-[orientation=vertical]/tabs:after:w-0.5 group-data-[variant=line]/tabs-list:aria-selected:after:opacity-100 has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4"

// TabsTrigger renders one tab control as a <button role="tab">. tabsID must
// match the [Tabs] id; value is this tab's identifier (used to address the
// matching [TabsContent]); active marks the initially-selected tab.
//
// Defaults (overridable): type="button", role="tab", aria-selected, aria-controls,
// id, data-tabs-value, and tabindex="-1" for inactive triggers (roving
// tabindex). When no caller onclick is supplied and no htmx attribute is
// present, TabsTrigger adds a default onclick that calls the shared
// tabsSelect(tabsID, value) — pass any hx.* attribute (e.g. hx.Get(...)) to
// drive the panel swap server-side instead.
func TabsTrigger(tabsID, value string, active bool, attribsChildren ...any) *mx.Element {
	if err := validateID(tabsID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("tab"))
	}
	if e.AttribIndex("aria-selected") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-selected", boolStr(active)))
	}
	if e.AttribIndex("aria-controls") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-controls", tabsID+"-panel-"+value))
	}
	if e.AttribIndex("id") < 0 {
		e.Attribs = append(e.Attribs, html.ID(tabsID+"-tab-"+value))
	}
	if e.AttribIndex("data-tabs-value") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("tabs-value", value))
	}
	if !active && e.AttribIndex("tabindex") < 0 {
		e.Attribs = append(e.Attribs, html.TabIndex(-1))
	}
	if e.AttribIndex("onclick") < 0 && !hasHX(e) {
		e.Attribs = append(e.Attribs, html.OnClick("tabsSelect('"+tabsID+"','"+value+"')"))
	}
	return StyleSlot(e, "tabs-trigger", tabsTriggerClasses)
}

// TabsContent renders one tab panel as a <div role="tabpanel">. tabsID must
// match the [Tabs] id; value must match a [TabsTrigger]'s value; active makes
// this panel initially visible. Inactive panels are emitted with the boolean
// hidden attribute; the tabsSelect script flips it on switch.
func TabsContent(tabsID, value string, active bool, attribsChildren ...any) *mx.Element {
	if err := validateID(tabsID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("tabpanel"))
	}
	if e.AttribIndex("id") < 0 {
		e.Attribs = append(e.Attribs, html.ID(tabsID+"-panel-"+value))
	}
	if e.AttribIndex("aria-labelledby") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-labelledby", tabsID+"-tab-"+value))
	}
	if e.AttribIndex("data-tabs-value") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("tabs-value", value))
	}
	if e.AttribIndex("tabindex") < 0 {
		e.Attribs = append(e.Attribs, html.TabIndex(0))
	}
	if !active && e.AttribIndex("hidden") < 0 {
		e.Attribs = append(e.Attribs, html.Hidden)
	}
	return StyleSlot(e, "tabs-content", "text-sm flex-1 outline-none")
}
