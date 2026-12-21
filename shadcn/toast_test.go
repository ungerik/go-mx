package shadcn

import (
	"context"
	"strings"
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/hx"
)

func TestToaster(t *testing.T) {
	out := render(t, Toaster())
	for _, want := range []string{
		`data-slot="toaster"`,
		"fixed",
		"z-[100]",
		"pointer-events-none",
		"bg-popover",
		"rounded-2xl",
		"window.toast",
		"<script>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestToastDeclarativeComposition(t *testing.T) {
	out := render(t, ToastViewport(
		Toast(
			ToastContent(
				ToastIcon(ToastSuccess),
				ToastTitle("Saved"),
				ToastDescription("Your profile was updated."),
				ToastAction("Undo"),
				ToastClose(),
			),
		),
	))
	for _, want := range []string{
		`data-slot="toast-viewport"`,
		`data-slot="toast"`,
		`role="status"`,
		"rounded-2xl",
		`data-slot="toast-content"`,
		`data-slot="toast-icon"`,
		"lucide-circle-check",
		`data-slot="toast-title"`,
		">Saved<",
		`data-slot="toast-description"`,
		">Your profile was updated.<",
		`data-slot="toast-action"`,
		">Undo<",
		`data-slot="toast-close"`,
		"lucide-x",
		"this.closest('[data-slot=toast]')?.remove()",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	for _, k := range []ToastKind{ToastSuccess, ToastInfo, ToastWarning, ToastError, ToastLoading} {
		if icon := render(t, ToastIcon(k)); !strings.Contains(icon, "<svg") {
			t.Errorf("ToastIcon(%q) missing svg: %s", k, icon)
		}
	}
}

// Value: protects=ToastClose hx-* opt-out, caller onclick/children overrides, Toast caller role override, and ToastAction button-vs-href link rendering; fails_when=ToastClose emits default onclick alongside hx-* or replaces caller children, Toast duplicates role, or ToastAction with href emits <button>/type="button"; why_new=TestToastDeclarativeComposition only covered default Toast/ToastAction/ToastClose happy paths; seam=none; no_claim=DOM removal on click in a browser
func TestToastCloseOptOutAndOverrides(t *testing.T) {
	// hx-* attribute suppresses default inline onclick removal.
	hxClose := render(t, ToastClose(hx.Delete("/toasts/1")))
	if !strings.Contains(hxClose, `hx-delete="/toasts/1"`) {
		t.Errorf("missing hx-delete: %s", hxClose)
	}
	if strings.Contains(hxClose, "onclick=") {
		t.Errorf("default onclick must be skipped when hx-* is present: %s", hxClose)
	}

	// Caller onclick and custom children override defaults.
	customClose := render(t, ToastClose(html.OnClick("dismissToast()"), "Dismiss"))
	if !strings.Contains(customClose, `onclick="dismissToast()"`) || strings.Contains(customClose, "closest(") {
		t.Errorf("caller onclick should override default removal: %s", customClose)
	}
	if !strings.Contains(customClose, ">Dismiss<") || strings.Contains(customClose, "lucide-x") {
		t.Errorf("caller children should replace default X icon: %s", customClose)
	}

	// Toast caller role override.
	alertToast := render(t, Toast(html.Role("alert"), "Failed"))
	if !strings.Contains(alertToast, `role="alert"`) || strings.Contains(alertToast, `role="status"`) {
		t.Errorf("caller role should override default status role: %s", alertToast)
	}

	// ToastAction defaults to <button type="button">, switches to <a> without type when given href.
	btnAction := render(t, ToastAction("Undo"))
	if !strings.HasPrefix(btnAction, "<button ") || !strings.Contains(btnAction, `type="button"`) {
		t.Errorf("default ToastAction should be <button type=button>: %s", btnAction)
	}
	linkAction := render(t, ToastAction(html.HRef("/undo"), "Undo"))
	if !strings.HasPrefix(linkAction, "<a ") || !strings.Contains(linkAction, `href="/undo"`) || strings.Contains(linkAction, "type=") {
		t.Errorf("ToastAction with href should be <a> without type: %s", linkAction)
	}
}

// Value: protects=distinct ToastIcon glyphs/classes/aria-hidden across all ToastKind values, empty span on unknown/empty kind, and caller children override; fails_when=a ToastKind maps to the wrong icon or loses text-destructive/animate-spin/aria-hidden, an unknown kind emits an SVG, or caller children are ignored; why_new=TestToastDeclarativeComposition only checked substring "<svg" and skipped unknown kinds and caller children; seam=none; no_claim=visual icon rendering in a browser
func TestToastIconKindsAndOverrides(t *testing.T) {
	wantByKind := map[ToastKind][]string{
		ToastSuccess: {"lucide-circle-check", `aria-hidden="true"`},
		ToastInfo:    {"lucide-info", `aria-hidden="true"`},
		ToastWarning: {"lucide-triangle-alert", `aria-hidden="true"`},
		ToastError:   {"lucide-octagon-x", "text-destructive", `aria-hidden="true"`},
		ToastLoading: {"lucide-loader-circle", "animate-spin", `aria-hidden="true"`},
	}
	for kind, wants := range wantByKind {
		out := render(t, ToastIcon(kind))
		for _, w := range wants {
			if !strings.Contains(out, w) {
				t.Errorf("ToastIcon(%q) missing %q: %s", kind, w, out)
			}
		}
	}

	for _, bad := range []ToastKind{"", ToastKind("bogus")} {
		out := render(t, ToastIcon(bad))
		if !strings.Contains(out, `data-slot="toast-icon"`) || strings.Contains(out, "<svg") {
			t.Errorf("ToastIcon(%q) should render empty toast-icon span without svg: %s", bad, out)
		}
	}

	custom := render(t, ToastIcon(ToastSuccess, html.Span("OK")))
	if !strings.Contains(custom, ">OK<") || strings.Contains(custom, "lucide-circle-check") {
		t.Errorf("caller children should replace default ToastIcon glyph: %s", custom)
	}
}

// Value: protects=hasHX skipping typed-nil mx.Attrib instead of panicking in ToastClose; fails_when=hasHX calls AttribName on a typed nil without mx.IsNilAttrib; why_new=no test passed a typed-nil Attrib to a component calling hasHX; seam=none; no_claim=other nil handling outside hasHX
func TestToastCloseTypedNilAttribDefersError(t *testing.T) {
	var nilAttr *mx.Attribute
	el := ToastClose(nilAttr)
	var buf strings.Builder
	if err := el.Render(context.Background(), mx.NewCheckedWriter(&buf)); err == nil {
		t.Error("expected Render error for typed-nil mx.Attrib")
	}
}

// Value: protects=ToastAction and ToastClose remaining visible and clickable inside a narrow Toast when ToastTitle/ToastDescription contain long unbroken text; fails_when=ToastContent text children retain automatic min-content width and push action/close outside overflow-hidden bounds; why_new=unit tests never measured flex layout geometry with long unbroken strings in a narrow viewport; seam=none; no_claim=full Tailwind utility compilation beyond the flex/min-w-0/shrink-0/overflow/wrap rules
func TestToastLongUnbrokenTextKeepsCloseVisibleInChrome(t *testing.T) {
	longName := strings.Repeat("verylongunbrokenfilename", 6) + ".tar.gz"
	body := mx.Components{
		html.Element("style", html.Raw(`
			.w-full { width: 100%; }
			.flex { display: flex; }
			.grid { display: grid; }
			.items-center { align-items: center; }
			.gap-3 { gap: 12px; }
			.overflow-hidden { overflow: hidden; }
			.p-4 { padding: 16px; }
			.shrink-0 { flex-shrink: 0; }
			.min-w-0, .\[\&\>\*\]\:min-w-0 > * { min-width: 0; }
			.break-words { overflow-wrap: break-word; }
		`)),
		html.Div(html.Style("width: 280px"),
			Toast(html.ID("t-card"),
				ToastContent(
					html.Div(html.Class("grid"),
						ToastTitle(longName),
						ToastDescription("https://example.com/"+longName),
					),
					ToastAction(html.ID("t-act"), "Undo"),
					ToastClose(html.ID("t-close")),
				),
			),
		),
	}
	const script = /*js*/ `
var card=document.getElementById('t-card').getBoundingClientRect();
var act=document.getElementById('t-act').getBoundingClientRect();
var cls=document.getElementById('t-close').getBoundingClientRect();
out.actionInBounds=act.width>0 && act.right<=card.right+0.5;
out.closeInBounds=cls.width>0 && cls.right<=card.right+0.5;
document.getElementById('t-close').click();
out.dismissed=document.getElementById('t-card')===null;
`
	got := runInChrome(t, body, script, nil)
	checkRecorded(t, got, map[string]any{
		"actionInBounds": true,
		"closeInBounds":  true,
		"dismissed":      true,
	})
}
