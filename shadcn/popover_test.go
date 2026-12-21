package shadcn

import (
	"context"
	"strings"
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

func TestPopoverComposition(t *testing.T) {
	out := render(t, Popover(
		PopoverTrigger("p1", "Open"),
		PopoverContent("p1", "",
			PopoverHeader(
				PopoverTitle("Dimensions"),
				PopoverDescription("Set the dimensions for the layer."),
			),
			"Hello",
		),
	))
	for _, want := range []string{
		`data-slot="popover"`,
		`data-slot="popover-trigger"`,
		`type="button"`,
		`popovertarget="p1"`,
		`popovertargetaction="toggle"`,
		`aria-haspopup="dialog"`,
		`aria-expanded="false"`,
		"anchor-name: --p1",
		`data-slot="popover-content"`,
		`data-slot="popover-header"`,
		`data-slot="popover-title"`,
		`data-slot="popover-description"`,
		`id="p1"`,
		`popover="auto"`,
		`role="dialog"`,
		"position-anchor: --p1",
		"position-area: bottom",
		"margin-top: 4px",
		">Dimensions<",
		">Set the dimensions for the layer.<",
		">Open<",
		">Hello<",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	for _, bad := range []string{"data-[state=", "data-open:", "data-closed:", "cn-"} {
		if strings.Contains(out, bad) {
			t.Errorf("library-only / cn token %q should have been dropped: %s", bad, out)
		}
	}
}

func TestPopoverSides(t *testing.T) {
	cases := map[PopoverSide]string{
		PopoverTop:    "position-area: top",
		PopoverRight:  "position-area: right",
		PopoverBottom: "position-area: bottom",
		PopoverLeft:   "position-area: left",
	}
	for side, want := range cases {
		out := render(t, PopoverContent("x", side))
		if !strings.Contains(out, want) {
			t.Errorf("side %q: missing %q in %s", side, want, out)
		}
	}
}

func TestPopoverUnknownSideFallsBackToBottom(t *testing.T) {
	out := render(t, PopoverContent("x", PopoverSide("bogus")))
	if !strings.Contains(out, "position-area: bottom") {
		t.Errorf("unknown side should fall back to bottom: %s", out)
	}
}

func TestPopoverCallerStyleMerges(t *testing.T) {
	// A caller-supplied style is preserved; the anchor fragment is appended.
	out := render(t, PopoverTrigger("p1", html.Style("color: red"), "Open"))
	for _, want := range []string{"color: red", "anchor-name: --p1"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if n := strings.Count(out, "style="); n != 1 {
		t.Errorf("expected one style attribute, got %d: %s", n, out)
	}
}

func TestPopoverValidateIDPanics(t *testing.T) {
	for _, bad := range []string{"", "bad id"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected PopoverTrigger panic for id %q", bad)
				}
			}()
			PopoverTrigger(bad)
		}()
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected PopoverContent panic for id %q", bad)
				}
			}()
			PopoverContent(bad, "")
		}()
	}
}

// PopoverContent's default ontoggle keeps aria-expanded of its trigger in
// step, so every PopoverTrigger tells assistive technology whether its
// popover is open; a trigger without aria-expanded is left alone.
//
// Value: protects=aria-expanded on PopoverTrigger following the popover; fails_when=PopoverContent loses its ontoggle or the handler matches the wrong triggers; why_new=only Combobox and the menus updated it before; seam=none; no_claim=screen reader output
func TestPopoverExpandedInChrome(t *testing.T) {
	if out := render(t, PopoverContent("p1", "", html.OnToggle("mine()"))); strings.Count(out, "ontoggle") != 1 || !strings.Contains(out, `ontoggle="mine()"`) {
		t.Errorf("a caller's ontoggle replaces the default: %s", out)
	}
	body := html.Div(
		PopoverTrigger("p-1", html.ID("trigger"), "Open"),
		html.Button(html.ID("plain"), html.PopoverTarget("p-1"), "Plain"),
		PopoverContent("p-1", "", "Hello"),
	)
	const script = /*js*/ `
var t=document.getElementById('trigger'),p=document.getElementById('p-1');
t.click();
await wait(0);
out.open=t.getAttribute('aria-expanded');
out.plain=document.getElementById('plain').hasAttribute('aria-expanded');
p.hidePopover();
await wait(0);
out.closed=t.getAttribute('aria-expanded');
`
	got := runInChrome(t, body, script, nil)
	checkRecorded(t, got, map[string]any{
		"open":   "true",
		"plain":  false,
		"closed": "false",
	})
}

// Value: protects=closed [popover] panels remaining hidden under Tailwind v4 display utilities; fails_when=any [popover] component emits an unconditional flex/inline-flex/grid/block class that overrides UA [popover]:not(:popover-open) display:none; why_new=unit tests do not load Tailwind CSS so unconditional flex on PopoverContent/TooltipContent passed undetected; seam=none; no_claim=full Tailwind compiler output beyond @layer utilities display rules
func TestPopoverClosedHiddenWithTailwindDisplayInChrome(t *testing.T) {
	unconditionalDisplay := map[string]bool{
		"flex": true, "inline-flex": true, "grid": true, "inline-grid": true, "block": true, "inline-block": true,
	}
	panels := map[string]*mx.Element{
		"PopoverContent":        PopoverContent("p-disp", "", "Body"),
		"TooltipContent":        TooltipContent("tt-disp", "", "Tip"),
		"HoverCardContent":      HoverCardContent("hc-disp", "", 0, 0, "Card"),
		"NavigationMenuContent": NavigationMenuContent("nm-disp", "", "Nav"),
		"DropdownMenuContent":   DropdownMenuContent("dm-disp", "", "Item"),
		"ContextMenuContent":    ContextMenuContent("cm-disp", "", "Item"),
		"MenubarContent":        MenubarContent("mb-disp", "", "Item"),
	}
	for name, el := range panels {
		var cls string
		for _, a := range el.Attribs {
			if !mx.IsNilAttrib(a) && a.AttribName() == "class" {
				v, err := a.AttribValue(context.Background())
				if err != nil {
					t.Fatalf("%s class error: %v", name, err)
				}
				cls = v
			}
		}
		for _, tok := range strings.Fields(cls) {
			if unconditionalDisplay[tok] {
				t.Errorf("%s emits unconditional display class %q on a [popover] element, which overrides UA display:none when closed: %s", name, tok, cls)
			}
		}
	}

	body := mx.Components{
		html.Element("style", html.Raw(`
			@layer utilities {
				.flex { display: flex; }
				.inline-flex { display: inline-flex; }
				.\[\&\:popover-open\]\:flex:popover-open { display: flex; }
				.\[\&\:popover-open\]\:inline-flex:popover-open { display: inline-flex; }
			}
		`)),
		Popover(PopoverTrigger("p-vis", "Open"), PopoverContent("p-vis", "", "Body")),
		Tooltip(TooltipTrigger("tt-vis", "Hover"), TooltipContent("tt-vis", "", "Tip")),
	}
	const script = /*js*/ `
var p=document.getElementById('p-vis'), tt=document.getElementById('tt-vis');
out.popoverClosed=getComputedStyle(p).display;
out.tooltipClosed=getComputedStyle(tt).display;
p.showPopover();
out.popoverOpen=getComputedStyle(p).display;
p.hidePopover();
tt.showPopover();
out.tooltipOpen=getComputedStyle(tt).display;
tt.hidePopover();
`
	got := runInChrome(t, body, script, nil)
	checkRecorded(t, got, map[string]any{
		"popoverClosed": "none",
		"tooltipClosed": "none",
		"popoverOpen":   "flex",
		"tooltipOpen":   "flex",
	})
}

// Value: protects=mergeStyle preserving multiple caller style attributes and propagating style attribute errors; fails_when=mergeStyle rewrites only the first style attribute (dropped by StyleSlot) or swallows AttribValue errors; why_new=TestPopoverCallerStyleMerges only passed a single valid html.Style; seam=none; no_claim=browser CSS cascade between declarations
func TestMergeStyleMultipleAndError(t *testing.T) {
	out := render(t, ProgressIndicator(40, html.Style("color: red;"), html.Style("opacity: 0.5")))
	for _, want := range []string{"color: red", "opacity: 0.5", "transform: translateX(-60%)"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in merged style: %s", want, out)
		}
	}
	if n := strings.Count(out, "style="); n != 1 {
		t.Errorf("expected single style attribute, got %d: %s", n, out)
	}

	// Semicolon/whitespace-only caller style must not leave a leading semicolon.
	semi := render(t, ProgressIndicator(40, html.Style("; "), html.Style(";")))
	if strings.Contains(semi, `style=";`) || !strings.Contains(semi, `style="transform: translateX(-60%)"`) {
		t.Errorf("semicolon-only caller style produced malformed style: %s", semi)
	}

	var buf strings.Builder
	bad := ProgressIndicator(40, mx.ErrAttribf("style", "bad style"))
	if err := bad.Render(context.Background(), mx.NewCheckedWriter(&buf)); err == nil || !strings.Contains(err.Error(), "bad style") {
		t.Errorf("expected deferred style error, got %v", err)
	}

	// Render-time context preservation: one element rendered under two contexts.
	type colorKey struct{}
	ctxStyle := ctxStyleAttrib{key: colorKey{}}
	el := ProgressIndicator(40, ctxStyle)
	renderCtx := func(color string) string {
		var b strings.Builder
		ctx := context.WithValue(context.Background(), colorKey{}, color)
		if err := el.Render(ctx, mx.NewCheckedWriter(&b)); err != nil {
			t.Fatalf("render failed: %v", err)
		}
		return b.String()
	}
	red := renderCtx("red")
	blue := renderCtx("blue")
	if !strings.Contains(red, "color: red") || !strings.Contains(red, "transform: translateX(-60%)") {
		t.Errorf("expected red context style merged with transform: %s", red)
	}
	if !strings.Contains(blue, "color: blue") || !strings.Contains(blue, "transform: translateX(-60%)") {
		t.Errorf("expected blue context style merged with transform: %s", blue)
	}
}

type ctxStyleAttrib struct{ key any }

func (ctxStyleAttrib) AttribName() string { return "style" }

func (a ctxStyleAttrib) AttribValue(ctx context.Context) (string, error) {
	if c, ok := ctx.Value(a.key).(string); ok {
		return "color: " + c, nil
	}
	return "", nil
}
