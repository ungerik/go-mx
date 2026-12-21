package shadcn

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// Avatar renders a shadcn/ui avatar container as a <span>. Place an
// [AvatarImage] and an [AvatarFallback] inside it. Class strings are
// reconstructed from shadcn/ui's bases/base/ui/avatar.tsx + style-vega.css.
func Avatar(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Span(attribsChildren...), "avatar",
		"size-8 rounded-full after:rounded-full data-[size=lg]:size-10 data-[size=sm]:size-6 group/avatar relative flex shrink-0 select-none after:absolute after:inset-0 after:border after:border-border after:mix-blend-darken dark:after:mix-blend-lighten")
}

// AvatarImage renders the avatar's image as a void <img>. Pass html.Src and
// html.Alt the normal way.
//
// shadcn/ui's Avatar mounts either the image or the fallback based on a
// JavaScript load check. This port renders both: the image is positioned
// absolute inset-0 so it overlays the fallback, and it carries a default
// onerror handler that hides the image when its src fails to load, revealing
// the fallback beneath. The absolute inset-0 is a deliberate divergence from
// shadcn's verbatim "rounded-full aspect-square size-full object-cover" — the
// native replacement for Base UI's mount/unmount. Pass your own onerror
// attribute to override the default.
func AvatarImage(attribs ...mx.Attrib) *mx.Element {
	e := html.VoidElement("img", attribs...)
	if e.AttribIndex("onerror") < 0 {
		e.Attribs = append(e.Attribs, html.OnError("this.style.display='none'"))
	}
	return StyleSlot(e, "avatar-image", "absolute inset-0 rounded-full aspect-square size-full object-cover")
}

// AvatarFallback renders the avatar's fallback content (typically initials) as
// a <span>. It shows when no [AvatarImage] is present or the image fails to
// load.
func AvatarFallback(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Span(attribsChildren...), "avatar-fallback",
		"bg-muted text-muted-foreground rounded-full flex size-full items-center justify-center text-sm group-data-[size=sm]/avatar:text-xs")
}
