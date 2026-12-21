package shadcn

import (
	"context"
	"strings"
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/hx"
)

func TestToggleGroupSingle(t *testing.T) {
	out := render(t, ToggleGroup(ToggleGroupSingle, ToggleOutline, ToggleSizeSM, "align",
		ToggleGroupItem("align", "left", ToggleOutline, ToggleSizeSM, "L"),
		ToggleGroupItem("align", "center", ToggleOutline, ToggleSizeSM, "C"),
		ToggleGroupItem("align", "right", ToggleOutline, ToggleSizeSM, "R"),
	))
	for _, want := range []string{
		`data-slot="toggle-group"`,
		`role="group"`,
		`data-type="single"`,
		`data-variant="outline"`,
		`data-size="sm"`,
		`data-toggle-group="align"`,
		`data-slot="toggle-group-item"`,
		`type="button"`,
		`aria-pressed="false"`,
		`data-toggle-group-value="left"`,
		`onclick="toggleGroupClick(this)"`,
		"border",                         // outline variant from ToggleClasses
		"[--gap:0]",                      // default gap reset so nested groups never inherit --gap
		"first-of-type:rounded-l-md",     // join class (works with appended <script>)
		"last-of-type:rounded-r-md",      // join class (works with appended <script>)
		"group-data-[spacing=0]/toggle-group:shadow-none",
		"<script>",
		"window.toggleGroupClick",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if n := strings.Count(out, "<script>"); n != 1 {
		t.Errorf("toggleGroupClick script should be emitted once, got %d: %s", n, out)
	}
}

func TestToggleGroupMultiple(t *testing.T) {
	out := render(t, ToggleGroup(ToggleGroupMultiple, "", "", "fmt",
		ToggleGroupItem("fmt", "bold", "", "", "B"),
	))
	if !strings.Contains(out, `data-type="multiple"`) {
		t.Errorf("expected data-type=multiple: %s", out)
	}
}

func TestToggleGroupOrientationAndSpacing(t *testing.T) {
	out := render(t, ToggleGroup(ToggleGroupSingle, ToggleOutline, ToggleSizeDefault, "dir",
		ToggleGroupVertical, ToggleGroupSpacing(2),
		ToggleGroupItem("dir", "top", ToggleOutline, ToggleSizeDefault, "Top"),
	))
	for _, want := range []string{
		`data-orientation="vertical"`,
		`data-spacing="2"`,
		`--gap: 2`,
		"data-[orientation=vertical]:flex-col",
		"shadow-xs", // separated outline items keep their shadow
		"group-data-[spacing=0]/toggle-group:shadow-none",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, " shadow-none") {
		t.Errorf("bare shadow-none would strip shadow-xs from separated outline items: %s", out)
	}

	// Duplicate spacing: last attribute wins (matching StyleSlot).
	reset := render(t, ToggleGroup(ToggleGroupSingle, ToggleOutline, ToggleSizeDefault, "r",
		ToggleGroupSpacing(2), ToggleGroupSpacing(0),
	))
	if !strings.Contains(reset, `data-spacing="0"`) || strings.Contains(reset, "--gap: 2") {
		t.Errorf("last ToggleGroupSpacing(0) should win without --gap: 2: %s", reset)
	}
	later := render(t, ToggleGroup(ToggleGroupSingle, ToggleOutline, ToggleSizeDefault, "l",
		ToggleGroupSpacing(0), ToggleGroupSpacing(3),
	))
	if !strings.Contains(later, `data-spacing="3"`) || !strings.Contains(later, "--gap: 3") {
		t.Errorf("last ToggleGroupSpacing(3) should emit --gap: 3: %s", later)
	}
	// Non-numeric raw data-spacing must not be injected into style.
	raw := render(t, ToggleGroup(ToggleGroupSingle, ToggleOutline, ToggleSizeDefault, "raw",
		html.DataAttr("spacing", "0; color: red"),
	))
	if strings.Contains(raw, "style=") {
		t.Errorf("arbitrary data-spacing must not be injected into style: %s", raw)
	}
}

func TestToggleGroupItemHXOptOut(t *testing.T) {
	out := render(t, ToggleGroupItem("g", "x", "", "", hx.Post("/x"), "X"))
	if !strings.Contains(out, `hx-post="/x"`) {
		t.Errorf("hx-post should pass through: %s", out)
	}
	if strings.Contains(out, "onclick=") {
		t.Errorf("default onclick should be skipped when hx-* present: %s", out)
	}
}

func TestToggleGroupValidateIDPanics(t *testing.T) {
	for _, bad := range []string{"", "bad id"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected ToggleGroup panic for id %q", bad)
				}
			}()
			ToggleGroup(ToggleGroupSingle, "", "", bad)
		}()
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected ToggleGroupItem panic for groupID %q", bad)
				}
			}()
			ToggleGroupItem(bad, "v", "", "")
		}()
	}
}

// Value: protects=toggleGroupClick single-mode exclusivity and multiple-mode independent toggling in a real browser; fails_when=btn.closest matches ToggleGroupItem itself instead of data-slot="toggle-group" so single-mode items fail to deselect siblings; why_new=existing ToggleGroup tests only checked rendered HTML and never clicked two items in Chrome; seam=none; no_claim=keyboard navigation or server-side hx-* submission
func TestToggleGroupSingleAndMultipleInChrome(t *testing.T) {
	body := mx.Components{
		ToggleGroup(ToggleGroupSingle, ToggleOutline, ToggleSizeDefault, "dir",
			ToggleGroupVertical, ToggleGroupSpacing(2),
			ToggleGroupItem("dir", "top", ToggleOutline, ToggleSizeDefault, html.ID("s-top"), "Top"),
			ToggleGroupItem("dir", "bottom", ToggleOutline, ToggleSizeDefault, html.ID("s-bot"), "Bottom"),
		),
		ToggleGroup(ToggleGroupMultiple, ToggleOutline, ToggleSizeDefault, "fmt",
			ToggleGroupItem("fmt", "bold", ToggleOutline, ToggleSizeDefault, html.ID("m-bold"), "B"),
			ToggleGroupItem("fmt", "italic", ToggleOutline, ToggleSizeDefault, html.ID("m-ital"), "I"),
		),
		// Nested toggle group inside an outer single-mode toggle group.
		ToggleGroup(ToggleGroupSingle, ToggleOutline, ToggleSizeDefault, "outer",
			ToggleGroupItem("outer", "a", ToggleOutline, ToggleSizeDefault, html.ID("o-a"), "A"),
			ToggleGroupItem("outer", "b", ToggleOutline, ToggleSizeDefault, html.ID("o-b"), "B"),
			ToggleGroup(ToggleGroupSingle, ToggleOutline, ToggleSizeDefault, "inner",
				ToggleGroupItem("inner", "x", ToggleOutline, ToggleSizeDefault, html.ID("i-x"), "X"),
				ToggleGroupItem("inner", "y", ToggleOutline, ToggleSizeDefault, html.ID("i-y"), "Y"),
			),
		),
	}
	const script = /*js*/ `
var sTop=document.getElementById('s-top'), sBot=document.getElementById('s-bot');
sTop.click();
out.singleFirst=sTop.getAttribute('aria-pressed')+','+sBot.getAttribute('aria-pressed');
sBot.click();
out.singleSecond=sTop.getAttribute('aria-pressed')+','+sBot.getAttribute('aria-pressed');
var mBold=document.getElementById('m-bold'), mItal=document.getElementById('m-ital');
mBold.click();
mItal.click();
out.multiBoth=mBold.getAttribute('aria-pressed')+','+mItal.getAttribute('aria-pressed');
mBold.click();
out.multiToggleOff=mBold.getAttribute('aria-pressed')+','+mItal.getAttribute('aria-pressed');
var oA=document.getElementById('o-a'), oB=document.getElementById('o-b'), iX=document.getElementById('i-x'), iY=document.getElementById('i-y');
oA.click();
iX.click();
oB.click();
out.nestedPreserved=oA.getAttribute('aria-pressed')+','+oB.getAttribute('aria-pressed')+','+iX.getAttribute('aria-pressed')+','+iY.getAttribute('aria-pressed');
iY.click();
out.innerIndependent=oA.getAttribute('aria-pressed')+','+oB.getAttribute('aria-pressed')+','+iX.getAttribute('aria-pressed')+','+iY.getAttribute('aria-pressed');
`
	got := runInChrome(t, body, script, nil)
	checkRecorded(t, got, map[string]any{
		"singleFirst":      "true,false",
		"singleSecond":     "false,true",
		"multiBoth":        "true,true",
		"multiToggleOff":   "false,true",
		"nestedPreserved":  "false,true,true,false",
		"innerIndependent": "false,true,false,true",
	})
}

type ctxStringAttrib struct {
	name string
	key  any
}

func (a ctxStringAttrib) AttribName() string { return a.name }

func (a ctxStringAttrib) AttribValue(ctx context.Context) (string, error) {
	if v, ok := ctx.Value(a.key).(string); ok {
		return v, nil
	}
	return "", nil
}

// Value: protects=ToggleGroup deriving --gap from render-time context for dynamic data-spacing attributes; fails_when=ToggleGroup evaluates data-spacing with context.Background() during construction and freezes stale --gap across contexts; why_new=TestToggleGroupOrientationAndSpacing only used static ToggleGroupSpacing values; seam=none; no_claim=CSS layout computation of gap
func TestToggleGroupContextSpacing(t *testing.T) {
	type spacingKey struct{}
	tg := ToggleGroup(ToggleGroupSingle, ToggleOutline, ToggleSizeDefault, "ctx-tg",
		ctxStringAttrib{name: "data-spacing", key: spacingKey{}},
		ToggleGroupItem("ctx-tg", "a", ToggleOutline, ToggleSizeDefault, "A"),
	)
	renderWith := func(val string) string {
		var b strings.Builder
		ctx := context.WithValue(context.Background(), spacingKey{}, val)
		if err := tg.Render(ctx, mx.NewCheckedWriter(&b)); err != nil {
			t.Fatalf("render failed: %v", err)
		}
		return b.String()
	}
	zero := renderWith("0")
	two := renderWith("2")
	if !strings.Contains(zero, `data-spacing="0"`) || !strings.Contains(zero, "--gap: 0") {
		t.Errorf("expected data-spacing=0 with --gap: 0, got %s", zero)
	}
	if !strings.Contains(two, `data-spacing="2"`) || !strings.Contains(two, "--gap: 2") {
		t.Errorf("expected data-spacing=2 with --gap: 2, got %s", two)
	}
}
