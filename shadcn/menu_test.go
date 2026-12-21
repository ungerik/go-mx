package shadcn

import (
	"strings"
	"testing"

	"unger.software/go-mx/html"
)

func TestMenuActivationInChrome(t *testing.T) {
	action := html.OnClick("window.hits++")
	body := html.Div(
		DropdownMenu(DropdownMenuTrigger("d", html.ID("dt"), "File"), DropdownMenuContent("d", "", DropdownMenuItem(action, "Save"))),
		ContextMenu(ContextMenuTrigger("c", html.ID("ct"), "Area"), ContextMenuContent("c", ContextMenuItem(action, "Save"))),
		Menubar(MenubarMenu(MenubarTrigger("m", html.ID("mt"), "File"), MenubarContent("m", "", MenubarItem(action, "Save")))),
	)
	got := runInChrome(t, body, interactionHelpers+`
window.hits = 0;
for (const id of ['d', 'c', 'm']) {
  const t = by(id + 't');
  for (const k of ['Enter', ' ', 'click']) {
    t.focus();
    if (id === 'c') key('ContextMenu');
    else key('ArrowDown');
    await wait(25);
    if (!opened(id) || document.activeElement.getAttribute('role') !== 'menuitem')
      throw Error('opening ' + id);
    if (k === 'click') document.activeElement.click();
    else key(k);
    await wait(25);
    if (opened(id) || document.activeElement !== t) throw Error('closing ' + id + ' ' + k);
  }
}
out.hits = hits;
`, nil)
	checkRecorded(t, got, map[string]any{"hits": float64(9)})
}

func TestMenuStateInChrome(t *testing.T) {
	body := html.Div(
		DropdownMenuTrigger("items", html.ID("op"), "Open"),
		DropdownMenuContent("items", "",
			DropdownMenuItem(html.ID("a"), "Alice"), DropdownMenuItem(html.ID("b"), "Ben"), DropdownMenuItem(html.ID("c"), "Bob"),
			DropdownMenuItem(html.ID("disabled"), html.OnClick("window.disabledHit=true"), html.Attrib("aria-disabled", "true"), "Disabled"),
			DropdownMenuCheckboxItem(false, MenuLocalState, html.ID("check"), "Check"),
			DropdownMenuCheckboxItem(false, html.ID("owned"), "Owned"),
			DropdownMenuRadioGroup("g", DropdownMenuRadioItem("g", "x", true, MenuLocalState, html.ID("x"), "X"), DropdownMenuRadioItem("g", "y", false, MenuLocalState, html.ID("y"), "Y")),
			DropdownMenuItem(html.ID("cancel"), html.OnClick("event.preventDefault()"), "Stay"),
			DropdownMenuItem(html.Button(html.ID("button"), html.OnClick("window.clicked=true"), "Child")),
			DropdownMenuItem(html.ID("modal"), html.OnClick("document.getElementById('dlg').showModal()"), "Modal"),
			DropdownMenuSub(DropdownMenuSubTrigger("child", html.ID("sub"), "More"), DropdownMenuSubContent("child", DropdownMenuItem(html.ID("nested"), "Action")))),
		DropdownMenuContent("other", "", DropdownMenuRadioItem("g", "x", true, MenuLocalState, html.ID("otherX"), "X")),
		DialogContent("dlg", html.Button(html.ID("inside"), "Close")))
	got := runInChrome(t, body, interactionHelpers+`
key('ArrowUp', by('op'));
await wait(25);
out.last = active();
hover(by('b'));
key('End');
await wait(180);
out.keyboardWins=active();
key('Home');
key('b');
key('b');
out.repeat = active();
key('b');
key('o');
out.match = active();
key('ArrowDown');
out.skip = active();
key(' ');
by('owned').click();
by('y').click();
const state = (id) => by(id).getAttribute('aria-checked') === 'true' && !by(id).firstElementChild.hidden;
out.checked = state('check') && !state('owned') && state('y') && !state('x') && state('otherX');
by('disabled').click();
by('cancel').click();
key('Enter', by('button'));
out.stay = opened('items') && !window.clicked && !window.disabledHit;
by('button').focus();
hover(by('button'));
await wait(180);
by('button').click();
out.nestedControl = opened('items') && active()==='button' && window.clicked;
by('items').dir = 'rtl';
by('sub').focus();
key('ArrowLeft');
await wait(30);
out.child = opened('child') && active() === 'nested';
key('Escape');
await wait(20);
out.back = opened('items') && !opened('child') && active() === 'sub';
hover(by('sub'));
by('sub').click();
await wait(200);
out.clickFocus = opened('child') && active() === 'nested';
key('Escape');
await wait(25);
hover(by('sub'));
by('sub').click();
await wait(25);
key('Escape');
await wait(200);
out.clickEscape = !opened('child') && opened('items') && active() === 'sub';
hover(by('sub'));
await wait(200);
hover(by('a'));
hover(by('nested'));
await wait(200);
out.travel = opened('child');
key('Escape');
await wait(25);
out.hoverEscape = !opened('child') && opened('items') && active()==='sub';
by('modal').click();
await wait(20);
out.modal = by('dlg').contains(document.activeElement) && !opened('items');
`, nil)
	checkRecorded(t, got, map[string]any{"last": "sub", "keyboardWins": "sub", "repeat": "c", "match": "c", "skip": "check", "checked": true, "stay": true, "nestedControl": true, "child": true, "back": true, "clickFocus": true, "clickEscape": true, "travel": true, "hoverEscape": true, "modal": true})
}

func TestMenuSwitchInChrome(t *testing.T) {
	body := html.Div(Menubar(
		MenubarMenu(MenubarTrigger("m1", html.ID("t1"), "A"), MenubarContent("m1", "", MenubarItem("One"))),
		MenubarMenu(MenubarTrigger("m2", html.ID("t2"), "B"), MenubarContent("m2", "", MenubarItem("Two")))),
		ContextMenuTrigger("ctx", html.ID("area"), html.Button(html.ID("insideArea"), "Area")), ContextMenuContent("ctx", ContextMenuItem("Options")))
	got := runInChrome(t, body, interactionHelpers+`
key('ArrowDown', by('t1'));
await wait(25);
key('ArrowRight');
await wait(25);
out.switch = opened('m2') && !opened('m1');
by('t1').dispatchEvent(new MouseEvent('mouseenter'));
await wait(25);
out.hover = opened('m1');
by('area').dispatchEvent(
  new MouseEvent('contextmenu', { bubbles: true, clientX: innerWidth, clientY: innerHeight }),
);
const r = by('ctx').getBoundingClientRect();
out.edges = r.right <= innerWidth + 1 && r.bottom <= innerHeight + 1;
by('ctx').hidePopover();
const touch = (type, x) =>
  by('area').dispatchEvent(
    new PointerEvent(type, { pointerType: 'touch', isPrimary: true, clientX: x }),
  );
touch('pointerdown', 1);
touch('pointermove', 30);
await wait(550);
out.cancel = !opened('ctx');
touch('pointerdown', 1);
await wait(550);
out.long = opened('ctx');
touch('pointerup',1);
// Model Chromium dismissing the popover and retargeting the release click.
by('ctx').hidePopover();
await wait(5);
by('ctx').hidePopover();
const release = new PointerEvent('click',{bubbles:true,cancelable:true,pointerType:'touch'});
out.consumed=!by('ctx').dispatchEvent(release);
await wait(25);
out.released=opened('ctx');
by('ctx').hidePopover();
touch('pointerdown',1);
by('ctx').replaceWith(by('ctx').cloneNode(true));
await wait(550);
out.replaced=!opened('ctx');
by('insideArea').focus();
key('ContextMenu');
await wait(30);
document.activeElement.dispatchEvent(new KeyboardEvent('keyup',{key:'ContextMenu',bubbles:true}));
const nativeMenu=()=>document.activeElement.dispatchEvent(new MouseEvent('contextmenu',{bubbles:true,cancelable:true}));
out.suppressed=!nativeMenu();
document.activeElement.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true}));
out.rightClick=nativeMenu();
key('Escape');
out.opener=active();
`, nil)
	checkRecorded(t, got, map[string]any{"switch": true, "hover": true, "edges": true, "cancel": true, "long": true, "consumed": true, "released": true, "replaced": true, "suppressed": true, "rightClick": true, "opener": "insideArea"})
}

func TestContextMenuCustomReleaseInChrome(t *testing.T) {
	body := html.Div(
		ContextMenuTrigger("ctx", html.ID("area"), html.Attrib("onpointerup", "window.released=true")),
		ContextMenuContent("ctx", ContextMenuItem("Options")))
	got := runInChrome(t, body, interactionHelpers+`
for (const type of ['pointerdown', 'pointerup']) {
  by('area').dispatchEvent(new PointerEvent(type, { pointerType: 'touch', isPrimary: true }));
}
await wait(550);
out.tap = window.released && !opened('ctx');
`, nil)
	checkRecorded(t, got, map[string]any{"tap": true})
}

func TestMenuScriptPerDocument(t *testing.T) {
	panel := DropdownMenuContent("items", "", DropdownMenuSubContent("child", DropdownMenuItem("Leaf")))
	doc := html.NewDocument("Menus", panel, ContextMenuContent("ctx"), MenubarContent("bar", ""), NavigationMenuContent("nav", ""))
	if n := strings.Count(render(t, doc), menuScript); n != 1 {
		t.Fatalf("got %d menu scripts in one document", n)
	}
	if !strings.Contains(render(t, ContextMenuContent("ctx")), menuScript) {
		t.Fatal("standalone swap lost its menu script")
	}
}
