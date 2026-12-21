package shadcn

import (
	"strings"
	"testing"

	"unger.software/go-mx/html"
)

func TestNavigationMenuComposition(t *testing.T) {
	out := render(t, NavigationMenu(
		NavigationMenuList(
			NavigationMenuItem(
				NavigationMenuTrigger("products", "Products"),
				NavigationMenuContent("products", "",
					NavigationMenuLink(false, html.HRef("/cards"), "Cards"),
					NavigationMenuLink(true, html.HRef("/forms"), "Forms"),
				),
			),
			NavigationMenuItem(
				NavigationMenuLink(false, html.HRef("/docs"), "Docs"),
			),
		),
	))
	for _, want := range []string{
		`<nav `,
		`data-slot="navigation-menu"`,
		`aria-label="Main"`,
		`<ul `,
		`data-slot="navigation-menu-list"`,
		`<li `,
		`data-slot="navigation-menu-item"`,
		`data-slot="navigation-menu-trigger"`,
		`popovertarget="products"`,
		`aria-haspopup="menu"`,
		`aria-expanded="false"`,
		"anchor-name: --products",
		"lucide-chevron-down",
		`data-slot="navigation-menu-content"`,
		`id="products"`,
		`popover="auto"`,
		`role="menu"`,
		`ontoggle="menuOpen(event)"`,
		"position-area: bottom",
		"window.menuKeyNav",
		`data-slot="navigation-menu-link"`,
		`data-active="false"`,
		`data-active="true"`,
		`aria-current="page"`,
		`href="/cards"`,
		`href="/forms"`,
		`href="/docs"`,
		">Products<",
		">Cards<",
		">Forms<",
		">Docs<",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	for _, bad := range []string{"data-[state=open]", "data-open:", "data-closed:", "data-popup-open:", "cn-"} {
		if strings.Contains(out, bad) {
			t.Errorf("library-only / cn token %q should have been rewritten: %s", bad, out)
		}
	}
}

func TestNavigationMenuTriggerValidateIDPanics(t *testing.T) {
	for _, bad := range []string{"", "bad id"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected NavigationMenuTrigger panic for id %q", bad)
				}
			}()
			NavigationMenuTrigger(bad)
		}()
	}
}

func TestFloatingContentInChrome(t *testing.T) {
	body := html.Div(
		TooltipTrigger("tip", html.ID("tt"), html.Button(html.ID("tchild"), "Info")), TooltipContent("tip", "", "Info"),
		HoverCardTrigger("card", 30, 30, html.ID("ht"), "User"), HoverCardContent("card", "", 30, 30, html.Button(html.ID("hc"), "Follow")),
		NavigationMenu(NavigationMenuList(
			NavigationMenuItem(NavigationMenuTrigger("n1", html.ID("t1"), "A"), NavigationMenuContent("n1", "", NavigationMenuLink(false, html.ID("l1"), html.HRef("#a"), "A"))),
			NavigationMenuItem(NavigationMenuTrigger("n2", html.ID("t2"), "B"), NavigationMenuContent("n2", "", NavigationMenuLink(false, html.ID("l2"), html.HRef("#b"), "B"))))))
	got := runInChrome(t, body, interactionHelpers+`
const mouse = (id, type, other) =>
  by(id).dispatchEvent(new MouseEvent(type, { bubbles: true, relatedTarget: other && by(other) }));
mouse('tchild', 'mouseover');
mouse('tchild', 'mouseout', 'tt');
await wait(150);
out.in = opened('tip');
mouse('tt', 'mouseout');
mouse('tip', 'mouseover');
await wait(150);
out.travel = opened('tip');
mouse('tip', 'mouseout');
await wait(150);
out.leave = !opened('tip');
mouse('ht', 'mouseover');
by('card').replaceWith(by('card').cloneNode(true));
await wait(60);
out.swap = !opened('card');
mouse('ht', 'mouseover');
key('Escape', by('ht'));
await wait(60);
out.cancel = !opened('card');
mouse('ht', 'mouseover');
await wait(60);
mouse('ht', 'mouseout');
mouse('hc', 'focusin');
await wait(60);
out.focus = opened('card');
mouse('hc', 'focusout');
await wait(60);
out.blur = !opened('card');
by('t1').focus();
by('t1').click();
await wait(30);
out.pointerFocus = active();
by('n1').hidePopover();
await wait(30);
key('ArrowDown', by('t1'));
await wait(30);
out.entry = active();
key('Escape');
await wait(30);
out.returned = active();
key('ArrowRight', by('t1'));
out.next = active();
key('ArrowDown');
await wait(30);
hover(by('t1'));
await wait(30);
out.hover = opened('n1') && !opened('n2');
`, nil)
	checkRecorded(t, got, map[string]any{"in": true, "travel": true, "leave": true, "swap": true, "cancel": true, "focus": true, "blur": true, "entry": "l1", "pointerFocus": "t1", "returned": "t1", "next": "t2", "hover": true})
}
