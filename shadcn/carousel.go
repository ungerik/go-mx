package shadcn

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// Carousel is a Go port of shadcn/ui's Carousel. shadcn wraps embla-carousel;
// this port replaces embla's transform-based sliding with native CSS
// scroll-snap (`snap-x snap-mandatory` on an overflow-x-auto track), so the
// drag/swipe and keyboard scrolling come for free with no client framework.
// CarouselPrevious / CarouselNext scroll the track by one viewport via a tiny
// inline onclick — the only JS, since there is no declarative "scroll by a page"
// control. embla's autoplay, loop and orientation options are not reproduced.
func Carousel(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "carousel", "relative")
}

// CarouselContent is the scroll-snap track. Children are [CarouselItem]s.
func CarouselContent(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "carousel-content",
		"flex snap-x snap-mandatory overflow-x-auto scroll-smooth [scrollbar-width:none] [&::-webkit-scrollbar]:hidden")
}

// CarouselItem is one snap slide. It defaults to one slide per view
// (basis-full); pass html.Class("basis-1/2") etc. to show several.
func CarouselItem(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.Div(attribsChildren...), "carousel-item",
		"min-w-0 shrink-0 grow-0 basis-full snap-start pl-4 first:pl-0")
}

// carouselScrollBy scrolls the sibling track by ±one viewport width. The
// unquoted [data-slot=…] attribute selectors avoid escaping inside the
// double-quoted onclick.
const carouselScrollPrev = "var c=this.closest('[data-slot=carousel]').querySelector('[data-slot=carousel-content]');c.scrollBy({left:-c.clientWidth,behavior:'smooth'})"
const carouselScrollNext = "var c=this.closest('[data-slot=carousel]').querySelector('[data-slot=carousel-content]');c.scrollBy({left:c.clientWidth,behavior:'smooth'})"

// CarouselPrevious renders the round previous-slide button (outside the track,
// left). Default onclick scrolls the track back one viewport; its aria-label
// is localizable via [Labels].
func CarouselPrevious(attribsChildren ...any) *mx.Element {
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("onclick") < 0 {
		e.Attribs = append(e.Attribs, html.OnClick(carouselScrollPrev))
	}
	if e.AttribIndex("aria-label") < 0 {
		e.Attribs = append(e.Attribs, labelAriaLabel(func(l Labels) string { return l.CarouselPrevious }))
	}
	e.Children = append(e.Children, iconChevronLeft())
	return StyleSlot(e, "carousel-previous",
		ButtonClasses(ButtonOutline, SizeIconSM)+" absolute touch-manipulation inset-y-0 -left-12 my-auto rounded-full")
}

// CarouselNext renders the round next-slide button (outside the track, right).
// Default onclick scrolls the track forward one viewport; its aria-label is
// localizable via [Labels].
func CarouselNext(attribsChildren ...any) *mx.Element {
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("onclick") < 0 {
		e.Attribs = append(e.Attribs, html.OnClick(carouselScrollNext))
	}
	if e.AttribIndex("aria-label") < 0 {
		e.Attribs = append(e.Attribs, labelAriaLabel(func(l Labels) string { return l.CarouselNext }))
	}
	e.Children = append(e.Children, iconChevronRight())
	return StyleSlot(e, "carousel-next",
		ButtonClasses(ButtonOutline, SizeIconSM)+" absolute touch-manipulation inset-y-0 -right-12 my-auto rounded-full")
}
