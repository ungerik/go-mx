package shadcn

import (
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
		`onkeydown="tabsSelect.key(event)"`,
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
		if !strings.Contains(out, `onkeydown="tabsSelect.key(event)"`) {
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
