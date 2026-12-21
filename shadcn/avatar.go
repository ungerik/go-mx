//go:generate go -C ../tools tool go-enum ../shadcn/$GOFILE

package shadcn

import (
	"context"
	"fmt"
	"slices"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// AvatarSize selects an [Avatar]'s diameter. It implements [mx.Attrib],
// rendering as data-size="…" — pass it directly in [Avatar]'s arguments.
type AvatarSize string //#enum

const (
	// AvatarSizeDefault renders a 32px (size-8) avatar.
	AvatarSizeDefault AvatarSize = "default"
	// AvatarSizeSM renders a 24px (size-6) avatar.
	AvatarSizeSM AvatarSize = "sm"
	// AvatarSizeLG renders a 40px (size-10) avatar.
	AvatarSizeLG AvatarSize = "lg"
)

// Valid indicates if s is any of the valid values for AvatarSize
func (s AvatarSize) Valid() bool {
	switch s {
	case
		AvatarSizeDefault,
		AvatarSizeSM,
		AvatarSizeLG:
		return true
	}
	return false
}

// Validate returns an error if s is none of the valid values for AvatarSize
func (s AvatarSize) Validate() error {
	if !s.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.AvatarSize", s)
	}
	return nil
}

// ValidOr returns s if it is any of the valid values for AvatarSize, else defaultVal
func (s AvatarSize) ValidOr(defaultVal AvatarSize) AvatarSize {
	if s.Valid() {
		return s
	}
	return defaultVal
}

// Enums returns all valid values for AvatarSize
func (AvatarSize) Enums() []AvatarSize {
	return []AvatarSize{
		AvatarSizeDefault,
		AvatarSizeSM,
		AvatarSizeLG,
	}
}

// EnumStrings returns all valid values for AvatarSize as strings
func (AvatarSize) EnumStrings() []string {
	return []string{
		"default",
		"sm",
		"lg",
	}
}

// String implements the fmt.Stringer interface for AvatarSize
func (s AvatarSize) String() string {
	return string(s)
}

// AttribName implements [mx.Attrib].
func (AvatarSize) AttribName() string { return "data-size" }

// AttribValue implements [mx.Attrib].
func (s AvatarSize) AttribValue(context.Context) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	return string(s), nil
}

// Avatar renders a shadcn/ui avatar container as a <span>. Place an
// [AvatarImage], an [AvatarFallback], and optionally an [AvatarBadge] inside
// it. Pass [AvatarSizeSM] or [AvatarSizeLG] to select upstream's small/large
// scale; data-size defaults to "default". Class strings are reconstructed
// from shadcn/ui's bases/base/ui/avatar.tsx + style-vega.css.
func Avatar(attribsChildren ...any) *mx.Element {
	e := html.Span(attribsChildren...)
	if e.AttribIndex("data-size") < 0 {
		e.Attribs = append(e.Attribs, AvatarSizeDefault)
	}
	return StyleSlot(e, "avatar",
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
	e := html.VoidElement("img", slices.Clip(attribs)...)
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

// AvatarBadge renders a status dot or small icon pinned to the bottom-right
// corner of an [Avatar]. Its size follows the enclosing [Avatar]'s data-size.
func AvatarBadge(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Span(attribsChildren...), "avatar-badge",
		"bg-primary text-primary-foreground ring-background absolute right-0 bottom-0 z-10 inline-flex items-center justify-center rounded-full bg-blend-color ring-2 select-none group-data-[size=sm]/avatar:size-2 group-data-[size=sm]/avatar:[&>svg]:hidden group-data-[size=default]/avatar:size-2.5 group-data-[size=default]/avatar:[&>svg]:size-2 group-data-[size=lg]/avatar:size-3 group-data-[size=lg]/avatar:[&>svg]:size-2")
}

// AvatarGroup overlaps a horizontal row of [Avatar]s (and an optional
// [AvatarGroupCount]) with background cutout rings.
func AvatarGroup(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "avatar-group",
		"group/avatar-group flex -space-x-2 *:data-[slot=avatar]:ring-2 *:data-[slot=avatar]:ring-background")
}

// AvatarGroupCount renders a "+N" overflow pill inside an [AvatarGroup], sized
// to match the avatars in the group.
func AvatarGroupCount(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "avatar-group-count",
		"bg-muted text-muted-foreground size-8 rounded-full text-sm group-has-data-[size=lg]/avatar-group:size-10 group-has-data-[size=sm]/avatar-group:size-6 [&>svg]:size-4 group-has-data-[size=lg]/avatar-group:[&>svg]:size-5 group-has-data-[size=sm]/avatar-group:[&>svg]:size-3 relative flex shrink-0 items-center justify-center ring-2 ring-background")
}
