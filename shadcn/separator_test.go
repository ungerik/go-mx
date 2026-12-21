package shadcn

import (
	"strings"
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

func TestSeparatorHorizontal(t *testing.T) {
	out := render(t, Separator(""))
	for _, want := range []string{
		`data-slot="separator"`,
		`role="separator"`,
		`data-orientation="horizontal"`,
		"bg-border",
		"shrink-0",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "aria-orientation") {
		t.Errorf("horizontal separator should not set aria-orientation: %s", out)
	}
	for _, bad := range []string{"data-horizontal:", "data-vertical:", "cn-"} {
		if strings.Contains(out, bad) {
			t.Errorf("unrewritten Base UI / cn token %q in %s", bad, out)
		}
	}
}

func TestSeparatorVertical(t *testing.T) {
	out := render(t, Separator(SeparatorVertical))
	for _, want := range []string{`data-orientation="vertical"`, `aria-orientation="vertical"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestSeparatorCallerRoleOverride(t *testing.T) {
	out := render(t, Separator("", html.Role("none")))
	if !strings.Contains(out, `role="none"`) || strings.Contains(out, `role="separator"`) {
		t.Errorf("caller role should override the default: %s", out)
	}
}

// Value: protects=vertical Separator rendering with visible height in both fixed-height block containers and auto-height flex containers; fails_when=vertical Separator drops h-full (collapsing to 0px in block layout) or self-stretch (collapsing to 0px in auto-height flex layout); why_new=existing separator tests only asserted data-orientation attributes without measuring rendered height; seam=none; no_claim=grid layout edge cases
func TestSeparatorVerticalHeightInChrome(t *testing.T) {
	body := mx.Components{
		html.Element("style", html.Raw(`
			.data-\[orientation\=vertical\]\:w-px[data-orientation="vertical"] { width: 1px; }
			.data-\[orientation\=vertical\]\:min-h-full[data-orientation="vertical"] { min-height: 100%; }
			.data-\[orientation\=vertical\]\:self-stretch[data-orientation="vertical"] { align-self: stretch; }
		`)),
		html.Div(html.Style("height: 48px"), Separator(SeparatorVertical, html.ID("sep-block"))),
		html.Div(html.Style("display: flex; align-items: center"),
			html.Div(html.Style("height: 32px"), "Left"),
			Separator(SeparatorVertical, html.ID("sep-flex")),
		),
	}
	const script = /*js*/ `
out.blockH=Math.round(document.getElementById('sep-block').getBoundingClientRect().height);
out.flexH=Math.round(document.getElementById('sep-flex').getBoundingClientRect().height);
`
	got := runInChrome(t, body, script, nil)
	checkRecorded(t, got, map[string]any{
		"blockH": float64(48),
		"flexH":  float64(32),
	})
}
