package shadcn

import (
	"context"
	"strings"
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/hx"
)

func TestTabsComposition(t *testing.T) {
	out := render(t, Tabs("settings",
		TabsList(
			TabsTrigger("settings", "account", true, "Account"),
			TabsTrigger("settings", "billing", false, "Billing"),
		),
		TabsContent("settings", "account", true, "Account panel"),
		TabsContent("settings", "billing", false, "Billing panel"),
	))
	for _, want := range []string{
		`data-slot="tabs"`,
		`data-tabs="settings"`,
		`role="tablist"`,
		`onkeydown="if(window.tabsSelect&amp;&amp;tabsSelect.key)tabsSelect.key(event)"`,
		`data-slot="tabs-trigger"`,
		`role="tab"`,
		`type="button"`,
		`aria-selected="true"`,
		`aria-selected="false"`,
		`aria-controls="settings-panel-account"`,
		`id="settings-tab-account"`,
		`data-tabs-value="account"`,
		`tabindex="-1"`, // inactive trigger
		`onclick="tabsSelect('settings','account')"`,
		"aria-selected:bg-background", // rewrite from data-[state=active]
		`role="tabpanel"`,
		`id="settings-panel-account"`,
		`aria-labelledby="settings-tab-account"`,
		`tabindex="0"`, // content default
		"hidden",       // inactive panel
		">Account panel<",
		">Billing panel<",
		"<script>",
		"window.tabsSelect",
		"window.tabsSelect.key",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "data-[state=active]") {
		t.Errorf("Radix data-[state=active] should have been rewritten: %s", out)
	}
	if n := strings.Count(out, "<script>"); n != 1 {
		t.Errorf("tabsSelect script should be emitted exactly once, got %d: %s", n, out)
	}
}

func TestTabsTriggerHXOptOut(t *testing.T) {
	out := render(t, TabsTrigger("s", "account", false,
		hx.Get("/tabs/account"), hx.Target("#panel"), "Account"))
	for _, want := range []string{
		`hx-get="/tabs/account"`,
		`hx-target="#panel"`,
		`aria-selected="false"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "onclick=") {
		t.Errorf("default onclick should be skipped when hx-* is present: %s", out)
	}
}

func TestTabsListOnKeyDown(t *testing.T) {
	t.Run("caller onkeydown overrides default", func(t *testing.T) {
		out := render(t, TabsList(html.OnKeyDown("customKey(event)"),
			TabsTrigger("s", "account", true, "Account"),
		))
		if !strings.Contains(out, `onkeydown="customKey(event)"`) {
			t.Errorf("caller onkeydown should win: %s", out)
		}
		if strings.Contains(out, "tabsSelect.key(") {
			t.Errorf("default tabsSelect.key onkeydown should be skipped: %s", out)
		}
	})

	t.Run("kept when triggers or list carry hx-*", func(t *testing.T) {
		out := render(t, Tabs("s",
			TabsList(hx.Target("#panel"),
				TabsTrigger("s", "account", true, hx.Get("/a"), "Account"),
				TabsTrigger("s", "billing", false, hx.Get("/b"), "Billing"),
			),
		))
		if !strings.Contains(out, `onkeydown="if(window.tabsSelect&amp;&amp;tabsSelect.key)tabsSelect.key(event)"`) {
			t.Errorf("tabsSelect.key onkeydown should stay when hx-* is present: %s", out)
		}
		if strings.Contains(out, "onclick=") {
			t.Errorf("default trigger onclick should still be skipped with hx-*: %s", out)
		}
	})
}

func TestTabsValidateIDPanics(t *testing.T) {
	for _, bad := range []string{"", "bad id"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected Tabs panic for id %q", bad)
				}
			}()
			Tabs(bad)
		}()
	}
}

func TestTabsCallerOnClickOverridesDefault(t *testing.T) {
	out := render(t, TabsTrigger("s", "account", true, html.OnClick("custom()"), "Account"))
	if !strings.Contains(out, `onclick="custom()"`) {
		t.Errorf("caller onclick should win: %s", out)
	}
	if strings.Contains(out, "tabsSelect(") {
		t.Errorf("default tabsSelect onclick should be skipped: %s", out)
	}
}

// TestTabsKeyboardInChrome drives tabsSelect.key and tabsSelect in headless
// Chrome: horizontal arrow navigation with wrap, Home/End, skipping disabled
// and aria-disabled="true" triggers, automatic activation (selection + panel
// visibility + roving tabindex), vertical orientation via aria-orientation on
// TabsList and data-orientation on Tabs, modifier/IME/defaultPrevented guards,
// and custom onclick / hx-* triggers keeping roving tabindex in sync.
func TestTabsKeyboardInChrome(t *testing.T) {
	body := mx.Components{
		// Horizontal tabs with leading/trailing disabled and middle aria-disabled.
		Tabs("horiz",
			TabsList(
				TabsTrigger("horiz", "lead", false, html.Disabled, "Lead"),
				TabsTrigger("horiz", "account", true, "Account"),
				TabsTrigger("horiz", "mid", false, html.Attrib("aria-disabled", "true"), "Mid"),
				TabsTrigger("horiz", "billing", false, "Billing"),
				TabsTrigger("horiz", "security", false, "Security"),
				TabsTrigger("horiz", "trail", false, html.Disabled, "Trail"),
			),
			TabsContent("horiz", "lead", false, "Lead panel"),
			TabsContent("horiz", "account", true, "Account panel"),
			TabsContent("horiz", "mid", false, "Mid panel"),
			TabsContent("horiz", "billing", false, "Billing panel"),
			TabsContent("horiz", "security", false, "Security panel"),
			TabsContent("horiz", "trail", false, "Trail panel"),
		),
		// Vertical tabs signalled by aria-orientation="vertical" on TabsList.
		Tabs("vert",
			TabsList(html.Attrib("aria-orientation", "vertical"),
				TabsTrigger("vert", "one", true, "One"),
				TabsTrigger("vert", "two", false, html.Disabled, "Two"),
				TabsTrigger("vert", "three", false, "Three"),
			),
			TabsContent("vert", "one", true, "Panel one"),
			TabsContent("vert", "two", false, "Panel two"),
			TabsContent("vert", "three", false, "Panel three"),
		),
		// Vertical tabs signalled by data-orientation="vertical" on Tabs root.
		Tabs("vroot", html.DataAttr("orientation", "vertical"),
			TabsList(
				TabsTrigger("vroot", "a", true, "A"),
				TabsTrigger("vroot", "b", false, "B"),
			),
			TabsContent("vroot", "a", true, "Panel A"),
			TabsContent("vroot", "b", false, "Panel B"),
		),
		// Tabs with hx-* and custom onclick triggers (no tabsSelect onclick).
		Tabs("hx",
			TabsList(
				TabsTrigger("hx", "first", true, hx.Get("/tabs/first"), "First"),
				TabsTrigger("hx", "second", false, html.OnClick("window.hxClicks.push('custom-second')"), "Second"),
				TabsTrigger("hx", "third", false, hx.Get("/tabs/third"), "Third"),
			),
		),
	}
	const script = /*js*/ `
var send=function(el,k,opts){
  var e=new KeyboardEvent('keydown',Object.assign({key:k,bubbles:true,cancelable:true},opts||{}));
  el.dispatchEvent(e);
  return e.defaultPrevented;
};
var vals=function(els,pred){
  return Array.prototype.filter.call(els,pred).map(function(el){return el.getAttribute('data-tabs-value');}).join(',');
};
var state=function(id){
  var r=document.querySelector('[data-tabs="'+id+'"]');
  var triggers=r.querySelectorAll('[data-slot="tabs-trigger"]');
  var sel=vals(triggers,function(t){return t.getAttribute('aria-selected')==='true';});
  var vis=vals(r.querySelectorAll('[data-slot="tabs-content"]'),function(p){return !p.hidden;});
  var tab0=vals(triggers,function(t){return t.getAttribute('tabindex')==='0';});
  var foc=document.activeElement?document.activeElement.getAttribute('data-tabs-value'):'';
  return foc+'|'+sel+'|'+vis+'|'+tab0;
};

// Horizontal navigation: skip aria-disabled, move, wrap, skip native disabled, Home/End.
var hAcc=document.getElementById('horiz-tab-account');
hAcc.focus();
out.rightPrevents=send(document.activeElement,'ArrowRight');
out.rightSkipsAriaDisabled=state('horiz');
send(document.activeElement,'ArrowRight');
out.rightToSecurity=state('horiz');
send(document.activeElement,'ArrowRight');
out.rightWrapsSkipsDisabled=state('horiz');
send(document.activeElement,'ArrowLeft');
out.leftWrapsSkipsDisabled=state('horiz');
send(document.activeElement,'Home');
out.homeSkipsLeadingDisabled=state('horiz');
send(document.activeElement,'End');
out.endSkipsTrailingDisabled=state('horiz');

// Vertical keys do nothing in horizontal tabs.
out.downIgnoredInHoriz=!send(document.activeElement,'ArrowDown')&&state('horiz')==='security|security|security|security';
out.upIgnoredInHoriz=!send(document.activeElement,'ArrowUp')&&state('horiz')==='security|security|security|security';

// Modifier keys, IME composition (isComposing and Safari keyCode 229), and defaultPrevented are ignored.
out.ctrlIgnored=!send(document.activeElement,'ArrowLeft',{ctrlKey:true})&&document.activeElement.id==='horiz-tab-security';
out.altIgnored=!send(document.activeElement,'ArrowLeft',{altKey:true})&&document.activeElement.id==='horiz-tab-security';
out.metaIgnored=!send(document.activeElement,'ArrowLeft',{metaKey:true})&&document.activeElement.id==='horiz-tab-security';
out.composingIgnored=!send(document.activeElement,'ArrowLeft',{isComposing:true})&&document.activeElement.id==='horiz-tab-security';
var imeEv=new KeyboardEvent('keydown',{key:'ArrowLeft',bubbles:true,cancelable:true});
Object.defineProperty(imeEv,'keyCode',{value:229});
document.activeElement.dispatchEvent(imeEv);
out.keyCode229Ignored=!imeEv.defaultPrevented&&document.activeElement.id==='horiz-tab-security';
var sec=document.getElementById('horiz-tab-security');
var stop=function(e){e.preventDefault();};
sec.addEventListener('keydown',stop);
send(sec,'ArrowLeft');
sec.removeEventListener('keydown',stop);
out.preventedIgnored=document.activeElement.id==='horiz-tab-security';

// Vertical tabs via aria-orientation="vertical" on TabsList.
document.getElementById('vert-tab-one').focus();
out.vertRightIgnored=!send(document.activeElement,'ArrowRight')&&document.activeElement.id==='vert-tab-one';
out.vertDownPrevents=send(document.activeElement,'ArrowDown');
out.vertDownSkipsDisabled=state('vert');
send(document.activeElement,'ArrowDown');
out.vertDownWraps=state('vert');
send(document.activeElement,'ArrowUp');
out.vertUpWraps=state('vert');
send(document.activeElement,'Home');
out.vertHome=state('vert');
send(document.activeElement,'End');
out.vertEnd=state('vert');

// Vertical tabs via data-orientation="vertical" on Tabs root.
document.getElementById('vroot-tab-a').focus();
out.vrootRightIgnored=!send(document.activeElement,'ArrowRight')&&document.activeElement.id==='vroot-tab-a';
send(document.activeElement,'ArrowDown');
out.vrootDown=state('vroot');
send(document.activeElement,'ArrowUp');
out.vrootUp=state('vroot');

// HTMX / custom onclick triggers: click fires and roving tabindex stays in sync.
window.hxClicks=[];
document.querySelector('[data-tabs="hx"]').addEventListener('click',function(e){
  var b=e.target.closest('[data-slot="tabs-trigger"]');
  if(b&&b.hasAttribute('hx-get'))window.hxClicks.push('hx:'+b.getAttribute('hx-get'));
});
var hxFirst=document.getElementById('hx-tab-first');
var hxSecond=document.getElementById('hx-tab-second');
var hxThird=document.getElementById('hx-tab-third');
var hxTabIndexes=function(){return [hxFirst,hxSecond,hxThird].map(function(t){return t.getAttribute('tabindex');}).join(',');};
// Even if a custom/hx trigger starts with tabindex="-1" (e.g. after mouse focus)
// and Home resolves to the same trigger, roving tabindex still syncs without a
// redundant click.
hxFirst.setAttribute('tabindex','-1');
hxFirst.focus();
out.hxHomeSamePrevents=send(hxFirst,'Home');
out.hxHomeNoRedundantClick=window.hxClicks.length;
out.hxRovingAfterHomeSame=hxTabIndexes();
send(document.activeElement,'ArrowRight');
out.hxFocusSecond=document.activeElement===hxSecond;
out.hxRovingAfterSecond=hxTabIndexes();
send(document.activeElement,'ArrowRight');
out.hxFocusThird=document.activeElement===hxThird;
out.hxRovingAfterThird=hxTabIndexes();
out.hxClicksRecorded=window.hxClicks.join(',');
`
	got := runInChrome(t, body, script, nil)
	checkRecorded(t, got, map[string]any{
		"rightPrevents":            true,
		"rightSkipsAriaDisabled":   "billing|billing|billing|billing",
		"rightToSecurity":          "security|security|security|security",
		"rightWrapsSkipsDisabled":  "account|account|account|account",
		"leftWrapsSkipsDisabled":   "security|security|security|security",
		"homeSkipsLeadingDisabled": "account|account|account|account",
		"endSkipsTrailingDisabled": "security|security|security|security",
		"downIgnoredInHoriz":       true,
		"upIgnoredInHoriz":         true,
		"ctrlIgnored":              true,
		"altIgnored":               true,
		"metaIgnored":              true,
		"composingIgnored":         true,
		"keyCode229Ignored":        true,
		"preventedIgnored":         true,
		"vertRightIgnored":         true,
		"vertDownPrevents":         true,
		"vertDownSkipsDisabled":    "three|three|three|three",
		"vertDownWraps":            "one|one|one|one",
		"vertUpWraps":              "three|three|three|three",
		"vertHome":                 "one|one|one|one",
		"vertEnd":                  "three|three|three|three",
		"vrootRightIgnored":        true,
		"vrootDown":                "b|b|b|b",
		"vrootUp":                  "a|a|a|a",
		"hxHomeSamePrevents":       true,
		"hxHomeNoRedundantClick":   float64(0),
		"hxRovingAfterHomeSame":    "0,-1,-1",
		"hxFocusSecond":            true,
		"hxRovingAfterSecond":      "-1,0,-1",
		"hxFocusThird":             true,
		"hxRovingAfterThird":       "-1,-1,0",
		"hxClicksRecorded":         "custom-second,hx:/tabs/third",
	})
}

// TestTabsKeyboardEdgeCasesInChrome covers the remaining branches of
// tabsSelect.key in headless Chrome: non-trigger controls inside TabsList are
// ignored (!cur guard), keydowns on a child node inside a trigger resolve via
// closest(), vertical orientation via data-orientation="vertical" on TabsList
// and aria-orientation overriding a vertical Tabs root, and a TabsList whose
// triggers are all disabled (!next guard).
//
// Value: protects=non-tab controls in TabsList keeping their keys, trigger
// child targets navigating, TabsList data-orientation="vertical" and
// aria-orientation precedence, and all-disabled tablists not throwing or
// wiping tabindex; fails_when=!cur or closest() or l.getAttribute('data-orientation')
// or aria-orientation precedence or !next is broken; why_new=TestTabsKeyboardInChrome
// only sends keys directly on enabled triggers and never tests TabsList
// data-orientation="vertical" or an all-disabled list; seam=none;
// no_claim=synthetic keydown on a trigger child simulates inner-element
// bubbling rather than native focus on a non-focusable span.
func TestTabsKeyboardEdgeCasesInChrome(t *testing.T) {
	body := mx.Components{
		// TabsList with a non-trigger input and a trigger containing a child span.
		Tabs("mixed",
			TabsList(
				TabsTrigger("mixed", "x", true, html.Span(html.ID("mixed-x-label"), "X")),
				TabsTrigger("mixed", "y", false, "Y"),
				html.Input(html.ID("mixed-input"), html.Type("text")),
			),
			TabsContent("mixed", "x", true, "Panel X"),
			TabsContent("mixed", "y", false, "Panel Y"),
		),
		// Vertical tabs signalled by data-orientation="vertical" on TabsList.
		Tabs("vlist",
			TabsList(html.DataAttr("orientation", "vertical"),
				TabsTrigger("vlist", "p", true, "P"),
				TabsTrigger("vlist", "q", false, "Q"),
			),
			TabsContent("vlist", "p", true, "Panel P"),
			TabsContent("vlist", "q", false, "Panel Q"),
		),
		// TabsList aria-orientation="horizontal" overrides Tabs data-orientation="vertical".
		Tabs("hoverride", html.DataAttr("orientation", "vertical"),
			TabsList(html.Attrib("aria-orientation", "horizontal"),
				TabsTrigger("hoverride", "m", true, "M"),
				TabsTrigger("hoverride", "n", false, "N"),
			),
			TabsContent("hoverride", "m", true, "Panel M"),
			TabsContent("hoverride", "n", false, "Panel N"),
		),
		// All triggers disabled: aria-disabled="true" (focusable) + native disabled.
		Tabs("alldis",
			TabsList(
				TabsTrigger("alldis", "d1", true, html.Attrib("aria-disabled", "true"), html.OnClick("window.allDisClicks++"), "D1"),
				TabsTrigger("alldis", "d2", false, html.Disabled, html.OnClick("window.allDisClicks++"), "D2"),
			),
		),
		// Hidden, CSS-hidden (direct and ancestor), inert, and fieldset-disabled triggers are skipped.
		Tabs("skip",
			TabsList(
				TabsTrigger("skip", "first", true, "First"),
				TabsTrigger("skip", "attr-hidden", false, html.Hidden, "AttrHidden"),
				TabsTrigger("skip", "css-hidden", false, html.Style("display:none"), "CSSHidden"),
				html.Div(html.Style("display:none"), TabsTrigger("skip", "anc-hidden", false, "AncHidden")),
				html.Div(html.Style("visibility:hidden"), TabsTrigger("skip", "vis-hidden", false, "VisHidden")),
				html.Element("fieldset", html.Disabled, TabsTrigger("skip", "fs-dis", false, "FSDisabled")),
				html.Div(html.Attrib("inert", ""), TabsTrigger("skip", "inrt", false, "Inert")),
				TabsTrigger("skip", "last", false, "Last"),
			),
			TabsContent("skip", "first", true, "First panel"),
			TabsContent("skip", "last", false, "Last panel"),
		),
		// Tabs inside an active modal <dialog> whose ancestor is inert still navigate.
		html.Div(html.Attrib("inert", ""),
			html.Element("dialog", html.ID("modal-tabs-dlg"),
				Tabs("modal",
					TabsList(
						TabsTrigger("modal", "m1", true, "M1"),
						TabsTrigger("modal", "m2", false, "M2"),
					),
					TabsContent("modal", "m1", true, "Modal panel 1"),
					TabsContent("modal", "m2", false, "Modal panel 2"),
				),
			),
		),
		// Horizontal RTL tabs reverse ArrowLeft / ArrowRight to match visual order.
		Tabs("rtl", html.Dir("rtl"),
			TabsList(
				TabsTrigger("rtl", "one", true, "One"),
				TabsTrigger("rtl", "two", false, "Two"),
				TabsTrigger("rtl", "three", false, "Three"),
			),
			TabsContent("rtl", "one", true, "Panel one"),
			TabsContent("rtl", "two", false, "Panel two"),
			TabsContent("rtl", "three", false, "Panel three"),
		),
	}
	const script = /*js*/ `
var send=function(el,k){
  var e=new KeyboardEvent('keydown',{key:k,bubbles:true,cancelable:true});
  el.dispatchEvent(e);
  return e.defaultPrevented;
};
var vals=function(els,pred){
  return Array.prototype.filter.call(els,pred).map(function(el){return el.getAttribute('data-tabs-value');}).join(',');
};
var state=function(id){
  var r=document.querySelector('[data-tabs="'+id+'"]');
  var triggers=r.querySelectorAll('[data-slot="tabs-trigger"]');
  var sel=vals(triggers,function(t){return t.getAttribute('aria-selected')==='true';});
  var vis=vals(r.querySelectorAll('[data-slot="tabs-content"]'),function(p){return !p.hidden;});
  var tab0=vals(triggers,function(t){return t.getAttribute('tabindex')==='0';});
  var foc=document.activeElement?document.activeElement.getAttribute('data-tabs-value'):'';
  return foc+'|'+sel+'|'+vis+'|'+tab0;
};

// Non-trigger control inside TabsList is ignored (!cur guard).
var inp=document.getElementById('mixed-input');
inp.focus();
out.nonTriggerIgnored=!send(inp,'ArrowRight')&&!send(inp,'ArrowLeft')&&!send(inp,'Home')&&!send(inp,'End')&&document.activeElement===inp;
out.nonTriggerSelected=vals(document.querySelectorAll('[data-tabs="mixed"] [data-slot="tabs-trigger"]'),function(t){return t.getAttribute('aria-selected')==='true';});

// Keydown originating on a child element inside a TabsTrigger resolves via closest().
document.getElementById('mixed-tab-x').focus();
out.childTargetPrevents=send(document.getElementById('mixed-x-label'),'ArrowRight');
out.childTargetNavigates=state('mixed');

// Vertical orientation via data-orientation="vertical" directly on TabsList.
document.getElementById('vlist-tab-p').focus();
out.vlistHorizIgnored=!send(document.activeElement,'ArrowRight')&&!send(document.activeElement,'ArrowLeft')&&document.activeElement.id==='vlist-tab-p';
out.vlistDownPrevents=send(document.activeElement,'ArrowDown');
out.vlistDown=state('vlist');
send(document.activeElement,'ArrowUp');
out.vlistUp=state('vlist');

// TabsList aria-orientation="horizontal" takes precedence over Tabs data-orientation="vertical".
document.getElementById('hoverride-tab-m').focus();
out.hoverrideDownIgnored=!send(document.activeElement,'ArrowDown')&&document.activeElement.id==='hoverride-tab-m';
send(document.activeElement,'ArrowRight');
out.hoverrideRight=state('hoverride');

// All triggers disabled: !next returns cleanly without preventDefault, click, or tabindex clobber.
window.allDisClicks=0;
var d1=document.getElementById('alldis-tab-d1');
d1.focus();
out.allDisNotPrevented=!send(d1,'ArrowRight')&&!send(d1,'ArrowLeft')&&!send(d1,'Home')&&!send(d1,'End');
out.allDisFocusKept=document.activeElement===d1;
out.allDisNoClick=window.allDisClicks;
out.allDisTabIndexUntouched=d1.getAttribute('tabindex')===null;

// Hidden, display:none (direct and ancestor), visibility:hidden, fieldset-disabled, and inert triggers are skipped cleanly.
document.getElementById('skip-tab-first').focus();
send(document.activeElement,'ArrowRight');
out.skipToLast=state('skip');
send(document.activeElement,'ArrowLeft');
out.skipBackToFirst=state('skip');

// Active modal <dialog> (showModal) escapes an inert ancestor; tabs inside it navigate.
var dlg=document.getElementById('modal-tabs-dlg');
dlg.showModal();
document.getElementById('modal-tab-m1').focus();
send(document.activeElement,'ArrowRight');
out.modalInertNav=state('modal');
dlg.close();

// RTL horizontal tabs: ArrowLeft moves forward (visually left), ArrowRight moves back (visually right).
document.getElementById('rtl-tab-one').focus();
send(document.activeElement,'ArrowLeft');
out.rtlLeftForward=state('rtl');
send(document.activeElement,'ArrowRight');
out.rtlRightBack=state('rtl');
send(document.activeElement,'ArrowRight');
out.rtlRightWraps=state('rtl');

// Standalone TabsList without window.tabsSelect does not throw on keydown.
var savedTabsSelect=window.tabsSelect;
delete window.tabsSelect;
var standaloneErrors=0;
var onErr=function(){standaloneErrors++;};
window.addEventListener('error',onErr);
send(document.getElementById('skip-tab-first'),'ArrowRight');
window.removeEventListener('error',onErr);
window.tabsSelect=savedTabsSelect;
out.standaloneNoError=standaloneErrors===0;
`
	got := runInChrome(t, body, script, nil)
	checkRecorded(t, got, map[string]any{
		"nonTriggerIgnored":       true,
		"nonTriggerSelected":      "x",
		"childTargetPrevents":     true,
		"childTargetNavigates":    "y|y|y|y",
		"vlistHorizIgnored":       true,
		"vlistDownPrevents":       true,
		"vlistDown":               "q|q|q|q",
		"vlistUp":                 "p|p|p|p",
		"hoverrideDownIgnored":    true,
		"hoverrideRight":          "n|n|n|n",
		"allDisNotPrevented":      true,
		"allDisFocusKept":         true,
		"allDisNoClick":           float64(0),
		"allDisTabIndexUntouched": true,
		"skipToLast":              "last|last|last|last",
		"skipBackToFirst":         "first|first|first|first",
		"modalInertNav":           "m2|m2|m2|m2",
		"rtlLeftForward":          "two|two|two|two",
		"rtlRightBack":            "one|one|one|one",
		"rtlRightWraps":           "three|three|three|three",
		"standaloneNoError":       true,
	})
}

func TestTabsOrientationAndLineVariant(t *testing.T) {
	def := render(t, Tabs("t", TabsList(TabsTrigger("t", "a", true, "A"))))
	for _, want := range []string{`data-orientation="horizontal"`, `data-variant="default"`, "bg-muted"} {
		if !strings.Contains(def, want) {
			t.Errorf("default tabs missing %q: %s", want, def)
		}
	}
	lineVert := render(t, Tabs("v", TabsVertical,
		TabsList(TabsListLine,
			TabsTrigger("v", "a", true, "A"),
		),
	))
	for _, want := range []string{
		`data-orientation="vertical"`,
		`data-variant="line"`,
		"aria-[orientation=vertical]:flex-col",
		"bg-transparent",
		"rounded-none",
		"group-data-[variant=line]/tabs-list:aria-selected:after:opacity-100",
	} {
		if !strings.Contains(lineVert, want) {
			t.Errorf("vertical/line tabs missing %q: %s", want, lineVert)
		}
	}
	if strings.Contains(lineVert, "bg-muted") {
		t.Errorf("line TabsList should not emit bg-muted: %s", lineVert)
	}
	// Caller bg-* overrides bg-transparent cleanly on line TabsList.
	customLine := render(t, TabsList(TabsListLine, html.Class("bg-card")))
	if !strings.Contains(customLine, "bg-card") || strings.Contains(customLine, "bg-transparent") {
		t.Errorf("caller bg-card should override bg-transparent on TabsListLine: %s", customLine)
	}
	// Duplicate variant: last wins.
	reverted := render(t, TabsList(TabsListLine, TabsListDefault))
	if !strings.Contains(reverted, `data-variant="default"`) || !strings.Contains(reverted, "bg-muted") {
		t.Errorf("last TabsListDefault should win: %s", reverted)
	}
}

// TestTabsVerticalAriaOrientation checks that a vertical Tabs announces its
// tablist as vertical, while a horizontal one and a caller's own
// aria-orientation are left alone.
func TestTabsVerticalAriaOrientation(t *testing.T) {
	vertical := render(t, Tabs("v", TabsVertical, TabsList(TabsTrigger("v", "a", true, "A"))))
	if !strings.Contains(vertical, `aria-orientation="vertical"`) {
		t.Errorf("vertical Tabs must mark its TabsList aria-orientation=vertical: %s", vertical)
	}
	horizontal := render(t, Tabs("h", TabsList(TabsTrigger("h", "a", true, "A"))))
	// The attribute form only: the inline script reads aria-orientation too.
	if strings.Contains(horizontal, `aria-orientation="`) {
		t.Errorf("horizontal Tabs must not set aria-orientation: %s", horizontal)
	}
	own := render(t, Tabs("o", TabsVertical, TabsList(html.Attrib("aria-orientation", "horizontal"), TabsTrigger("o", "a", true, "A"))))
	if strings.Count(own, `aria-orientation="`) != 1 || !strings.Contains(own, `aria-orientation="horizontal"`) {
		t.Errorf("a caller's aria-orientation must be kept: %s", own)
	}
}

// Value: protects=Tabs last-wins orientation deduplication for aria-orientation and immutability of caller-shared TabsList and mx.Components; fails_when=markVerticalTabsLists reads first data-orientation before StyleSlot or mutates caller-owned TabsList/slice in place; why_new=TestTabsVerticalAriaOrientation only passed single orientation and fresh TabsList; seam=none; no_claim=concurrent goroutine race detector outside single-threaded reuse check
func TestTabsDuplicateOrientationAndSharedList(t *testing.T) {
	// Last-wins: TabsVertical overridden by TabsHorizontal must NOT stamp aria-orientation="vertical".
	h := render(t, Tabs("h", TabsVertical, TabsHorizontal, TabsList(TabsTrigger("h", "a", true, "A"))))
	if !strings.Contains(h, `data-orientation="horizontal"`) || strings.Contains(h, `aria-orientation="vertical"`) {
		t.Errorf("last TabsHorizontal should win without vertical aria-orientation: %s", h)
	}
	// Last-wins: TabsHorizontal overridden by TabsVertical MUST stamp aria-orientation="vertical".
	v := render(t, Tabs("v", TabsHorizontal, TabsVertical, TabsList(TabsTrigger("v", "a", true, "A"))))
	if !strings.Contains(v, `data-orientation="vertical"`) || !strings.Contains(v, `aria-orientation="vertical"`) {
		t.Errorf("last TabsVertical should stamp vertical aria-orientation: %s", v)
	}
	// Shared TabsList must not be mutated when passed to vertical Tabs then reused in horizontal Tabs.
	shared := TabsList(TabsTrigger("s", "a", true, "A"))
	vert := render(t, Tabs("s", TabsVertical, shared))
	horiz := render(t, Tabs("s", shared))
	if !strings.Contains(vert, `aria-orientation="vertical"`) {
		t.Errorf("vertical Tabs with shared TabsList missing aria-orientation: %s", vert)
	}
	if strings.Contains(horiz, `aria-orientation="`) {
		t.Errorf("reusing shared TabsList in horizontal Tabs leaked vertical aria-orientation: %s", horiz)
	}
	// TabsList inside mx.Components gets marked without mutating the caller's slice.
	wrapped := mx.Components{TabsList(TabsTrigger("w", "a", true, "A"))}
	vertWrapped := render(t, Tabs("w", TabsVertical, wrapped))
	horizWrapped := render(t, Tabs("w", wrapped))
	if !strings.Contains(vertWrapped, `aria-orientation="vertical"`) {
		t.Errorf("vertical Tabs with wrapped TabsList missing aria-orientation: %s", vertWrapped)
	}
	if strings.Contains(horizWrapped, `aria-orientation="`) {
		t.Errorf("wrapped TabsList slice was mutated by vertical Tabs: %s", horizWrapped)
	}
}

// Value: protects=vertical Tabs preserving explicit horizontal TabsList orientation, scoping past nested Tabs, handling mx.If/div wrappers, and evaluating context-dependent Tabs orientation and TabsList variant at render time; fails_when=vertical Tabs overwrites TabsList(TabsHorizontal) keyboard nav, bleeds into nested horizontal Tabs, misses mx.If/div-wrapped TabsList, or evaluates orientation/variant with context.Background(); why_new=existing tabs tests only used direct static TabsList children; seam=none; no_claim=screen-reader announcements beyond ARIA attributes
func TestTabsExplicitListOrientationAndContextReuse(t *testing.T) {
	// Explicit data-orientation="horizontal" on TabsList inside vertical Tabs must NOT get aria-orientation="vertical".
	mixed := render(t, Tabs("m", TabsVertical,
		TabsList(TabsHorizontal, TabsTrigger("m", "a", true, "A"), TabsTrigger("m", "b", false, "B")),
	))
	if strings.Contains(mixed, `aria-orientation="vertical"`) {
		t.Errorf("explicit horizontal TabsList inside vertical Tabs must not receive aria-orientation=vertical: %s", mixed)
	}

	// Verify in Chrome that ArrowRight (not ArrowDown) drives TabsList(TabsHorizontal)
	// inside vertical Tabs, AND that computed flex-direction stays row on both an
	// explicit horizontal list and a nested horizontal Tabs inside a vertical Tabs.
	body := mx.Components{
		html.Element("style", html.Raw(`
			.inline-flex { display: inline-flex; }
			.flex-row { flex-direction: row; }
			.aria-\[orientation\=vertical\]\:flex-col[aria-orientation="vertical"] { flex-direction: column; }
			.data-\[orientation\=vertical\]\:flex-col[data-orientation="vertical"] { flex-direction: column; }
		`)),
		Tabs("mx-v", TabsVertical,
			TabsList(html.ID("list-vert"), TabsTrigger("mx-v", "v1", true, "V1")),
			TabsContent("mx-v", "v1", true,
				Tabs("mx-inner",
					TabsList(html.ID("list-inner-horiz"), TabsTrigger("mx-inner", "i1", true, "I1")),
				),
			),
		),
		Tabs("mx-h", TabsVertical,
			TabsList(html.ID("list-override-horiz"), TabsHorizontal,
				TabsTrigger("mx-h", "a", true, "A"),
				TabsTrigger("mx-h", "b", false, "B"),
			),
			TabsContent("mx-h", "a", true, "Panel A"),
			TabsContent("mx-h", "b", false, "Panel B"),
		),
	}
	const script = /*js*/ `
var a=document.getElementById('mx-h-tab-a');
a.focus();
var send=function(el,k){var e=new KeyboardEvent('keydown',{key:k,bubbles:true,cancelable:true});el.dispatchEvent(e);return e.defaultPrevented;};
out.downIgnored=!send(document.activeElement,'ArrowDown')&&document.activeElement.id==='mx-h-tab-a';
out.rightMoves=send(document.activeElement,'ArrowRight')&&document.activeElement.id==='mx-h-tab-b';
out.vertDir=getComputedStyle(document.getElementById('list-vert')).flexDirection;
out.overrideHorizDir=getComputedStyle(document.getElementById('list-override-horiz')).flexDirection;
out.nestedHorizDir=getComputedStyle(document.getElementById('list-inner-horiz')).flexDirection;
`
	got := runInChrome(t, body, script, nil)
	checkRecorded(t, got, map[string]any{
		"downIgnored":      true,
		"rightMoves":       true,
		"vertDir":          "column",
		"overrideHorizDir": "row",
		"nestedHorizDir":   "row",
	})

	// mx.If and layout wrapper div propagate vertical aria-orientation; nested horizontal Tabs does not inherit it.
	nested := render(t, Tabs("outer", TabsVertical,
		mx.If(true, TabsList(TabsTrigger("outer", "one", true, "One"))),
		TabsContent("outer", "one", true,
			Tabs("inner",
				TabsList(TabsTrigger("inner", "x", true, "X")),
			),
		),
	))
	if n := strings.Count(nested, `aria-orientation="vertical"`); n != 1 {
		t.Errorf("expected exactly 1 vertical aria-orientation (outer list only, not nested horizontal Tabs), got %d: %s", n, nested)
	}

	// Context-dependent orientation on Tabs and variant on TabsList evaluated at render time.
	type orientKey struct{}
	type variantKey struct{}
	dynTabs := Tabs("dyn",
		ctxStringAttrib{name: "data-orientation", key: orientKey{}},
		TabsList(
			ctxStringAttrib{name: "data-variant", key: variantKey{}},
			TabsTrigger("dyn", "a", true, "A"),
		),
	)
	renderDyn := func(orient, variant string) string {
		var b strings.Builder
		ctx := context.WithValue(context.Background(), orientKey{}, orient)
		ctx = context.WithValue(ctx, variantKey{}, variant)
		if err := dynTabs.Render(ctx, mx.NewCheckedWriter(&b)); err != nil {
			t.Fatalf("render failed: %v", err)
		}
		return b.String()
	}
	hDef := renderDyn("horizontal", "default")
	vLine := renderDyn("vertical", "line")
	if strings.Contains(hDef, `aria-orientation="vertical"`) || !strings.Contains(hDef, "bg-muted") {
		t.Errorf("horizontal/default context rendered wrong state: %s", hDef)
	}
	if !strings.Contains(vLine, `aria-orientation="vertical"`) || !strings.Contains(vLine, "bg-transparent") || strings.Contains(vLine, "bg-muted") {
		t.Errorf("vertical/line context rendered wrong state: %s", vLine)
	}
}
