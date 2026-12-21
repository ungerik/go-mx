package shadcn

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// Dialog is a Go port of shadcn/ui's Dialog. Like [AlertDialog], it replaces
// Radix with the native HTML <dialog> element (top layer, ::backdrop, focus
// trap, Escape-to-close — no client framework). The difference from AlertDialog
// is intent: a Dialog also light-dismisses (clicking the backdrop closes it)
// and carries a built-in close button, whereas an AlertDialog requires an
// explicit action or cancel.
//
// shadcn's DialogPortal and DialogOverlay are not ported for the same reason as
// AlertDialog: a modal <dialog> already renders in the top layer and its
// backdrop is the ::backdrop pseudo-element (styled with `backdrop:bg-black/10`
// and `supports-backdrop-filter:backdrop:backdrop-blur-xs`).
// Trigger and content are linked by the dialog id, not by DOM nesting.
//
// The dialog fades and zooms in and out like upstream's, with CSS transitions
// instead of Radix's data-state animations; see [modalTransitionClasses].
func Dialog(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "dialog", "")
}

// DialogTrigger renders a button that opens the <dialog> via showModal(). It
// renders a <button>, so pass it content/styling directly (use
// html.Class([ButtonClasses](...)) for the button look) rather than a nested
// [Button].
func DialogTrigger(dialogID string, attribsChildren ...any) *mx.Element {
	if err := validateID(dialogID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("onclick") < 0 {
		e.Attribs = append(e.Attribs,
			html.OnClick("document.getElementById('"+dialogID+"').showModal()"))
	}
	return StyleSlot(e, "dialog-trigger", "")
}

// dialogContentClasses is shadcn's DialogContent class string with the
// Radix-only positioning (fixed/translate/z-50) and animation (data-[state=*])
// classes removed, and `m-auto open:grid` added — the same native-<dialog>
// adaptation documented for AlertDialog: `open:grid` so the closed dialog
// stays display:none, and `m-auto` so the browser centers the open modal
// despite Tailwind Preflight's margin reset. Upstream's fade-in-0/zoom-in-95
// (and their -out counterparts) become [dialogZoomClasses].
const dialogContentClasses = "open:grid m-auto w-full max-w-[calc(100%-2rem)] gap-6 rounded-xl bg-popover text-popover-foreground p-6 text-sm ring-1 ring-foreground/10 outline-none sm:max-w-md " +
	dialogZoomClasses + " " + modalTransitionClasses

// modalTransitionClasses animate a modal <dialog> and its ::backdrop in and
// out with CSS alone. Upstream animates Radix's data-state="open"/"closed"
// with tw-animate-css keyframes; a native <dialog> has no such attribute, so
// the port transitions between its closed and [open] styles instead, the
// platform's way to animate an element entering and leaving the top layer:
//
//   - `starting:open:` (@starting-style) is the style an opening dialog
//     transitions from, the plain classes are the closed style it transitions
//     to when it closes, and `open:` is the open style. Each component adds
//     those three for its own movement (zoom, slide) and duration.
//   - Closing needs `display` and `overlay` in the transition with
//     transition-behavior: allow-discrete, which keep the dialog visible and in
//     the top layer until its exit transition ends. A browser without the
//     `overlay` property (Firefox, Safari as of 2026) would let the dialog
//     leave the top layer at once and drop to the page while it fades, so
//     allow-discrete is only set under @supports (overlay:auto): elsewhere
//     display and overlay flip at once, and the dialog animates in and
//     closes at once. Gating the behavior rather than the property list
//     keeps one unprefixed transition-[…] class, which a caller's
//     transition-none or transition-[…] replaces in every browser.
//   - The backdrop keeps upstream's vega overlay color as `backdrop:bg-black/10`
//     (with `supports-backdrop-filter:backdrop:backdrop-blur-xs`),
//     so a caller's `backdrop:bg-*` class replaces it, and fades through its
//     opacity, with the same gating.
//   - prefers-reduced-motion turns every transition off.
const modalTransitionClasses = "transition-[opacity,scale,translate,display,overlay] supports-[overlay:auto]:transition-discrete motion-reduce:transition-none " +
	"backdrop:bg-black/10 supports-backdrop-filter:backdrop:backdrop-blur-xs backdrop:opacity-0 open:backdrop:opacity-100 starting:open:backdrop:opacity-0 " +
	"backdrop:transition-[opacity,display,overlay] supports-[overlay:auto]:backdrop:transition-discrete backdrop:duration-200 motion-reduce:backdrop:transition-none"

// dialogZoomClasses are upstream's centered-dialog animation (fade-in-0,
// zoom-in-95, duration-100 and their -out counterparts) as the closed,
// starting and open styles of [modalTransitionClasses]. Dialog and
// AlertDialog share them.
const dialogZoomClasses = "duration-100 opacity-0 scale-95 open:opacity-100 open:scale-100 starting:open:opacity-0 starting:open:scale-95"

// dialogCloseClasses styles the built-in close button in the top-right corner,
// matching upstream's vega <Button variant="ghost" size="icon-sm" className="absolute top-4 right-4">.
var dialogCloseClasses = Cn(ButtonClasses(ButtonGhost, SizeIconSM), "absolute top-4 right-4")

// DialogContent renders the modal <dialog id=dialogID>. Its children are placed
// directly inside, followed by a built-in close button (top-right X). The
// dialog light-dismisses: clicking the backdrop (a click whose target is the
// dialog itself) closes it. Pass html.OnClick("") semantics are not
// special-cased — supply your own onclick to override the light-dismiss.
func DialogContent(dialogID string, attribsChildren ...any) *mx.Element {
	if err := validateID(dialogID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.DialogID(dialogID, attribsChildren...)
	if e.AttribIndex("onclick") < 0 {
		// Light dismiss: close when the click lands on the dialog/backdrop
		// itself rather than on a descendant (the content box).
		e.Attribs = append(e.Attribs, html.OnClick("if(event.target===this)this.close()"))
	}
	e.Children = append(e.Children, nativeDialogCloseButton("dialog-close"))
	linkDialogLabels(e, dialogID, "dialog")
	return StyleSlot(e, "dialog-content", dialogContentClasses)
}

// nativeDialogCloseButton renders the built-in top-right X that closes the
// enclosing <dialog>. Shared by [DialogContent] and [SheetContent]; slot is the
// data-slot value ("dialog-close" or "sheet-close"). The caller never passes
// its screen-reader text, so it comes from [Labels].
func nativeDialogCloseButton(slot string) *mx.Element {
	return StyleSlot(html.Button(
		html.Type("button"),
		html.OnClick("this.closest('dialog').close()"),
		iconX(),
		html.SpanClass("sr-only", labelText(func(l Labels) string { return l.DialogClose })),
	), slot, dialogCloseClasses)
}

// DialogHeader groups the dialog's title and description.
func DialogHeader(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "dialog-header",
		"flex flex-col gap-2")
}

// DialogFooter groups the dialog's action buttons.
func DialogFooter(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "dialog-footer",
		"flex flex-col-reverse gap-2 sm:flex-row sm:justify-end")
}

// DialogTitle renders the dialog's title as an <h2>.
func DialogTitle(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.H2(attribsChildren...), "dialog-title",
		"leading-none font-medium")
}

// DialogDescription renders the dialog's description as a <p>.
func DialogDescription(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.P(attribsChildren...), "dialog-description",
		"text-muted-foreground *:[a]:hover:text-foreground text-sm *:[a]:underline *:[a]:underline-offset-3")
}

// DialogClose renders a button that closes the enclosing <dialog>. It carries
// no styling of its own (unlike the built-in corner X): like DialogTrigger it
// is a real <button>, so pass content/styling directly, e.g.
// html.Class([ButtonClasses](ButtonOutline, SizeDefault)).
func DialogClose(attribsChildren ...any) *mx.Element {
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("onclick") < 0 {
		e.Attribs = append(e.Attribs, html.OnClick("this.closest('dialog').close()"))
	}
	return StyleSlot(e, "dialog-close", "")
}
