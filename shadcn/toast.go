//go:generate go -C ../tools tool go-enum ../shadcn/$GOFILE

package shadcn

import (
	"fmt"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/svg"
)

// Toaster is a Go port of shadcn/ui's Sonner toaster. shadcn's toast is
// inherently imperative and client-driven — you call toast(message) in response
// to an event — so this port keeps that with one shared script that defines a
// global toast(message, opts) function. Place one [Toaster] on the page, then
// trigger toasts from any onclick/script:
//
//	shadcn.Button("", "", html.OnClick(
//	    "toast('Saved', {description: 'Your changes are saved.'})"), "Save")
//
// Each toast is appended to the fixed Toaster region, styled like Sonner, and
// auto-dismissed after opts.duration ms (default 4000). For server-pushed
// toasts (such as an HTMX out-of-band swap into a [ToastViewport] or
// [Toaster]), compose [Toast], [ToastContent], [ToastIcon], [ToastTitle],
// [ToastDescription], [ToastAction] and [ToastClose].
// Sonner's swipe-to-dismiss and stacking offsets are not reproduced.
const toastScript = /*js*/ `if(!window.toast){window.toast=function(msg,opts){opts=opts||{};var r=document.querySelector('[data-slot=toaster]');if(!r)return;var el=document.createElement('div');el.setAttribute('data-slot','toast');el.className='bg-popover text-popover-foreground pointer-events-auto flex w-80 max-w-[calc(100vw-2rem)] flex-col gap-1 rounded-2xl border p-4 shadow-lg transition-all duration-300';var t=document.createElement('div');t.className='text-sm font-medium';t.textContent=msg;el.appendChild(t);if(opts.description){var d=document.createElement('div');d.className='text-muted-foreground text-sm';d.textContent=opts.description;el.appendChild(d);}r.appendChild(el);setTimeout(function(){el.style.opacity='0';el.style.transform='translateY(8px)';setTimeout(function(){el.remove();},300);},opts.duration||4000);};}`

// Toaster renders the fixed bottom-right region that toasts append to, plus the
// shared toast() script. Render it once per page.
func Toaster(attribsChildren ...any) *mx.Element {
	return StyleSlot(
		html.Div(append(attribsChildren, html.ScriptJS(toastScript))...),
		"toaster",
		"pointer-events-none fixed right-4 bottom-4 z-[100] flex flex-col gap-2",
	)
}

// ToastKind selects the status icon rendered by [ToastIcon].
type ToastKind string //#enum

const (
	// ToastSuccess renders a check-circle icon.
	ToastSuccess ToastKind = "success"
	// ToastInfo renders an info-circle icon.
	ToastInfo ToastKind = "info"
	// ToastWarning renders a warning-triangle icon.
	ToastWarning ToastKind = "warning"
	// ToastError renders a destructive octagon-x icon.
	ToastError ToastKind = "error"
	// ToastLoading renders a spinning loader icon.
	ToastLoading ToastKind = "loading"
)

// Valid indicates if t is any of the valid values for ToastKind
func (t ToastKind) Valid() bool {
	switch t {
	case
		ToastSuccess,
		ToastInfo,
		ToastWarning,
		ToastError,
		ToastLoading:
		return true
	}
	return false
}

// Validate returns an error if t is none of the valid values for ToastKind
func (t ToastKind) Validate() error {
	if !t.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.ToastKind", t)
	}
	return nil
}

// ValidOr returns t if it is any of the valid values for ToastKind, else defaultVal
func (t ToastKind) ValidOr(defaultVal ToastKind) ToastKind {
	if t.Valid() {
		return t
	}
	return defaultVal
}

// Enums returns all valid values for ToastKind
func (ToastKind) Enums() []ToastKind {
	return []ToastKind{
		ToastSuccess,
		ToastInfo,
		ToastWarning,
		ToastError,
		ToastLoading,
	}
}

// EnumStrings returns all valid values for ToastKind as strings
func (ToastKind) EnumStrings() []string {
	return []string{
		"success",
		"info",
		"warning",
		"error",
		"loading",
	}
}

// String implements the fmt.Stringer interface for ToastKind
func (t ToastKind) String() string {
	return string(t)
}

// ToastViewport renders a fixed bottom-right container for declarative or
// server-pushed [Toast] notifications (Base UI's ToastViewport). Unlike
// upstream's JS-measured stacking, toasts stack in a plain flex column.
func ToastViewport(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "toast-viewport",
		"pointer-events-none fixed inset-x-4 bottom-4 z-50 mx-auto flex w-auto max-w-sm flex-col gap-2 outline-none sm:right-4 sm:left-auto sm:mx-0 sm:w-full")
}

// Toast renders one declarative toast card (Base UI's Toast primitive in vega
// style). Compose it with [ToastContent], [ToastIcon], [ToastTitle],
// [ToastDescription], [ToastAction] and [ToastClose]. Defaults to
// role="status" (overridable).
func Toast(attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("status"))
	}
	return StyleSlot(e, "toast",
		"group/toast pointer-events-auto w-full rounded-2xl border bg-popover text-popover-foreground shadow-lg outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50")
}

// ToastContent lays out a [Toast]'s icon, text, action, and close button.
func ToastContent(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "toast-content",
		"flex items-center gap-3 overflow-hidden p-4")
}

// ToastTitle renders a [Toast]'s primary heading.
func ToastTitle(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "toast-title", "text-sm font-medium")
}

// ToastDescription renders a [Toast]'s supporting copy.
func ToastDescription(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "toast-description", "text-sm text-muted-foreground")
}

// ToastAction renders an outline small action button inside a [Toast]. Given
// an href it renders an <a>.
func ToastAction(attribsChildren ...any) *mx.Element {
	e := html.Button(attribsChildren...)
	e.Name = renderTag(e, "button")
	if e.Name == "button" && e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	return StyleSlot(e, "toast-action", Cn(ButtonClasses(ButtonOutline, SizeSM), "shrink-0"))
}

// ToastClose renders the dismiss button inside a [Toast]. By default it
// renders a lucide X icon and removes the enclosing [Toast] on click; pass
// custom children or html.OnClick to override. Its aria-label is localizable
// via [Labels].DialogClose.
func ToastClose(attribsChildren ...any) *mx.Element {
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("aria-label") < 0 {
		e.Attribs = append(e.Attribs, labelAriaLabel(func(l Labels) string { return l.DialogClose }))
	}
	if e.AttribIndex("onclick") < 0 && !hasHX(e) {
		e.Attribs = append(e.Attribs, html.OnClick("this.closest('[data-slot=toast]')?.remove()"))
	}
	if len(e.Children) == 0 {
		x := iconX()
		x.Attribs = append(x.Attribs, html.Attrib("aria-hidden", "true"))
		e.Children = mx.Components{x}
	}
	return StyleSlot(e, "toast-close", Cn(
		ButtonClasses(ButtonGhost, SizeIconSM),
		"relative shrink-0 text-muted-foreground after:absolute after:-inset-2 after:content-[''] hover:text-foreground",
	))
}

// ToastIcon renders the status icon for a [Toast] according to kind. Unknown
// or empty kinds render an empty span unless caller children are passed.
func ToastIcon(kind ToastKind, attribsChildren ...any) *mx.Element {
	e := html.Span(attribsChildren...)
	if len(e.Children) == 0 {
		var glyph *mx.Element
		switch kind {
		case ToastSuccess:
			glyph = icon("circle-check", "",
				svg.Circle(svg.CX(12), svg.CY(12), svg.R(10)),
				svg.Path(svg.D("m9 12 2 2 4-4")),
			)
		case ToastInfo:
			glyph = icon("info", "",
				svg.Circle(svg.CX(12), svg.CY(12), svg.R(10)),
				svg.Path(svg.D("M12 16v-4")),
				svg.Path(svg.D("M12 8h.01")),
			)
		case ToastWarning:
			glyph = icon("triangle-alert", "",
				svg.Path(svg.D("m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3")),
				svg.Path(svg.D("M12 9v4")),
				svg.Path(svg.D("M12 17h.01")),
			)
		case ToastError:
			glyph = icon("octagon-x", "text-destructive",
				svg.Path(svg.D("m15 9-6 6")),
				svg.Path(svg.D("M2.586 16.726A2 2 0 0 1 2 15.312V8.688a2 2 0 0 1 .586-1.414l4.688-4.688A2 2 0 0 1 8.688 2h6.624a2 2 0 0 1 1.414.586l4.688 4.688A2 2 0 0 1 22 8.688v6.624a2 2 0 0 1-.586 1.414l-4.688 4.688a2 2 0 0 1-1.414.586H8.688a2 2 0 0 1-1.414-.586z")),
				svg.Path(svg.D("m9 9 6 6")),
			)
		case ToastLoading:
			glyph = icon("loader-circle", "animate-spin",
				svg.Path(svg.D("M21 12a9 9 0 1 1-6.219-8.56")),
			)
		}
		if glyph != nil {
			glyph.Attribs = append(glyph.Attribs, html.Attrib("aria-hidden", "true"))
			e.Children = mx.Components{glyph}
		}
	}
	return StyleSlot(e, "toast-icon", "shrink-0 [&_svg]:pointer-events-none [&_svg:not([class*='size-'])]:size-4")
}
