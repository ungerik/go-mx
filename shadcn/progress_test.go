package shadcn

import (
	"context"
	"math"
	"strings"
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

func TestProgressDefault(t *testing.T) {
	out := render(t, Progress(40))
	for _, want := range []string{
		`data-slot="progress"`,
		`role="progressbar"`,
		`aria-valuemin="0"`,
		`aria-valuemax="100"`,
		`aria-valuenow="40"`,
		"bg-muted",
		"h-1.5",
		`data-slot="progress-indicator"`,
		"bg-primary h-full",
		"transform: translateX(-60%)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestProgressZero(t *testing.T) {
	out := render(t, Progress(0))
	if !strings.Contains(out, "translateX(-100%)") {
		t.Errorf("zero value should translate by -100%%: %s", out)
	}
	if !strings.Contains(out, `aria-valuenow="0"`) {
		t.Errorf("aria-valuenow=0 missing: %s", out)
	}
}

func TestProgressClamps(t *testing.T) {
	hi := render(t, Progress(150))
	if !strings.Contains(hi, "translateX(-0%)") || !strings.Contains(hi, `aria-valuenow="100"`) {
		t.Errorf("value >100 should clamp to 100: %s", hi)
	}
	lo := render(t, Progress(-10))
	if !strings.Contains(lo, "translateX(-100%)") || !strings.Contains(lo, `aria-valuenow="0"`) {
		t.Errorf("value <0 should clamp to 0: %s", lo)
	}
}

func TestProgressCallerClassMerges(t *testing.T) {
	out := render(t, Progress(50, html.Class("h-3")))
	for _, want := range []string{"h-3", "bg-muted", "rounded-full"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestProgressWithLabelAndValue(t *testing.T) {
	out := render(t, Progress(66, ProgressLabel("Uploading"), ProgressValue("66%")))
	for _, want := range []string{
		`data-slot="progress"`,
		"flex flex-wrap gap-3",
		`data-slot="progress-label"`,
		">Uploading<",
		`data-slot="progress-value"`,
		">66%<",
		`data-slot="progress-track"`,
		`data-slot="progress-indicator"`,
		"translateX(-34%)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestProgressTrackAndIndicatorStandalone(t *testing.T) {
	out := render(t, ProgressTrack(ProgressIndicator(25)))
	for _, want := range []string{
		`data-slot="progress-track"`,
		`data-slot="progress-indicator"`,
		"translateX(-75%)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

// Value: protects=standalone ProgressIndicator clamping and style merging plus caller ARIA/role overrides on Progress; fails_when=ProgressIndicator stops clamping out-of-range values or overwrites caller style, or Progress duplicates role/aria-valuenow; why_new=existing tests only clamped via Progress() and never tested caller style on ProgressIndicator or ARIA overrides on Progress; seam=none; no_claim=visual bar width in a browser
func TestProgressIndicatorStandaloneAndAriaOverrides(t *testing.T) {
	lo := render(t, ProgressIndicator(-25, html.Style("opacity: 0.5")))
	if !strings.Contains(lo, "opacity: 0.5") || !strings.Contains(lo, "transform: translateX(-100%)") {
		t.Errorf("ProgressIndicator(-25) should clamp and merge caller style: %s", lo)
	}
	if n := strings.Count(lo, "style="); n != 1 {
		t.Errorf("expected single merged style attribute, got %d: %s", n, lo)
	}
	hi := render(t, ProgressIndicator(150))
	if !strings.Contains(hi, "transform: translateX(-0%)") {
		t.Errorf("ProgressIndicator(150) should clamp to 100%%: %s", hi)
	}

	custom := render(t, Progress(40, html.Role("status"), html.Attrib("aria-valuenow", "2")))
	if !strings.Contains(custom, `role="status"`) || strings.Contains(custom, `role="progressbar"`) {
		t.Errorf("caller role should override progressbar: %s", custom)
	}
	if !strings.Contains(custom, `aria-valuenow="2"`) || strings.Contains(custom, `aria-valuenow="40"`) {
		t.Errorf("caller aria-valuenow should override computed value: %s", custom)
	}
}

// Value: protects=Progress and ProgressIndicator clamping math.NaN() to 0%; fails_when=clampPercent lets NaN pass through into aria-valuenow="NaN" and invalid translateX(-NaN%); why_new=existing tests only clamped finite out-of-range floats and never tested NaN; seam=none; no_claim=visual bar width in a browser
func TestProgressClampsNaN(t *testing.T) {
	out := render(t, Progress(math.NaN()))
	if !strings.Contains(out, `aria-valuenow="0"`) || !strings.Contains(out, "transform: translateX(-100%)") {
		t.Errorf("Progress(NaN) should clamp to 0%%: %s", out)
	}
	ind := render(t, ProgressIndicator(math.NaN()))
	if !strings.Contains(ind, "transform: translateX(-100%)") {
		t.Errorf("ProgressIndicator(NaN) should clamp to 0%%: %s", ind)
	}
}

// Value: protects=Progress avoiding duplicate ProgressTrack when caller supplies one explicitly; fails_when=Progress appends a second progress-track alongside caller's ProgressTrack child; why_new=TestProgressWithLabelAndValue only passed label/value without an explicit track; seam=none; no_claim=visual layout
func TestProgressExplicitTrackNotDuplicated(t *testing.T) {
	out := render(t, Progress(60,
		ProgressLabel("Uploading"),
		ProgressTrack(html.Class("h-3"), ProgressIndicator(60)),
	))
	if n := strings.Count(out, `data-slot="progress-track"`); n != 1 {
		t.Errorf("expected 1 progress-track, got %d: %s", n, out)
	}
	if n := strings.Count(out, `data-slot="progress-indicator"`); n != 1 {
		t.Errorf("expected 1 progress-indicator, got %d: %s", n, out)
	}
	if !strings.Contains(out, "h-3") {
		t.Errorf("caller track class h-3 missing: %s", out)
	}
}

// Value: protects=Progress bare ProgressIndicator keeping track height/clipping and conditional/deferred ProgressTrack not duplicating; fails_when=Progress(v, ProgressIndicator(v)) drops compact track classes, labeled bare indicator is unwrapped, or mx.If/ComponentFunc ProgressTrack renders two tracks; why_new=TestProgressExplicitTrackNotDuplicated only tested static ProgressTrack; seam=none; no_claim=visual layout in a browser
func TestProgressDirectIndicatorAndConditionalTrack(t *testing.T) {
	direct := render(t, Progress(60, ProgressIndicator(60, html.Class("bg-emerald-500"))))
	for _, want := range []string{"bg-muted", "h-1.5", "overflow-hidden", "rounded-full", "bg-emerald-500"} {
		if !strings.Contains(direct, want) {
			t.Errorf("direct ProgressIndicator missing compact track class %q: %s", want, direct)
		}
	}
	if n := strings.Count(direct, `data-slot="progress-indicator"`); n != 1 {
		t.Errorf("expected 1 progress-indicator, got %d: %s", n, direct)
	}

	labeledDirect := render(t, Progress(60, ProgressLabel("Upload"), ProgressIndicator(60, html.Class("bg-emerald-500"))))
	if n := strings.Count(labeledDirect, `data-slot="progress-track"`); n != 1 {
		t.Errorf("labeled direct indicator should be wrapped in 1 progress-track, got %d: %s", n, labeledDirect)
	}
	if n := strings.Count(labeledDirect, `data-slot="progress-indicator"`); n != 1 || !strings.Contains(labeledDirect, "bg-emerald-500") {
		t.Errorf("labeled direct indicator missing custom indicator: %s", labeledDirect)
	}

	condTrue := render(t, Progress(60, mx.If(true, ProgressTrack(ProgressIndicator(60)))))
	if n := strings.Count(condTrue, `data-slot="progress-track"`); n != 1 {
		t.Errorf("mx.If(true, ProgressTrack) should render 1 track, got %d: %s", n, condTrue)
	}

	condFalse := render(t, Progress(60, ProgressLabel("Upload"), mx.If(false, ProgressTrack(ProgressIndicator(60)))))
	if n := strings.Count(condFalse, `data-slot="progress-track"`); n != 1 {
		t.Errorf("mx.If(false, ProgressTrack) should fall back to 1 auto track, got %d: %s", n, condFalse)
	}

	deferred := render(t, Progress(60, mx.ComponentFunc(func(ctx context.Context, w mx.Writer) error {
		return ProgressTrack(ProgressIndicator(60)).Render(ctx, w)
	})))
	if n := strings.Count(deferred, `data-slot="progress-track"`); n != 1 {
		t.Errorf("deferred ComponentFunc ProgressTrack should render 1 track, got %d: %s", n, deferred)
	}

	// Bare ProgressIndicator passed via mx.If, mx.Components, or mx.ComponentFunc
	// must still be wrapped in a progress-track (both alongside labels and alone).
	for name, comp := range map[string]mx.Component{
		"mx.If labeled": Progress(60, ProgressLabel("Upload"), mx.If(true, ProgressIndicator(60, html.Class("bg-destructive")))),
		"mx.If alone":   Progress(60, mx.If(true, ProgressIndicator(60, html.Class("bg-destructive")))),
		"mx.Components": Progress(60, ProgressLabel("Upload"), mx.Components{ProgressIndicator(60, html.Class("bg-destructive"))}),
		"ComponentFunc": Progress(60, ProgressLabel("Upload"), mx.ComponentFunc(func(ctx context.Context, w mx.Writer) error {
			return ProgressIndicator(60, html.Class("bg-destructive")).Render(ctx, w)
		})),
	} {
		out := render(t, comp)
		if n := strings.Count(out, `data-slot="progress-track"`); n != 1 {
			t.Errorf("%s: expected 1 progress-track wrapper, got %d: %s", name, n, out)
		}
		if n := strings.Count(out, `data-slot="progress-indicator"`); n != 1 || !strings.Contains(out, "bg-destructive") {
			t.Errorf("%s: expected single custom progress-indicator inside track: %s", name, out)
		}
		if strings.Index(out, `data-slot="progress-track"`) > strings.Index(out, `data-slot="progress-indicator"`) {
			t.Errorf("%s: progress-track must enclose progress-indicator: %s", name, out)
		}
	}

	condBareFalse := render(t, Progress(60, ProgressLabel("Upload"), mx.If(false, ProgressIndicator(60))))
	if n := strings.Count(condBareFalse, `data-slot="progress-track"`); n != 1 {
		t.Errorf("mx.If(false, ProgressIndicator) should fall back to 1 track, got %d: %s", n, condBareFalse)
	}

	// Dynamic data-slot attribute that requires a request context key must NOT
	// be evaluated with context.Background() during Progress construction.
	type reqKey struct{}
	dynChild := html.Div(strictCtxSlotAttrib{key: reqKey{}})
	prog := Progress(60, dynChild)
	var buf strings.Builder
	reqCtx := context.WithValue(context.Background(), reqKey{}, "progress-indicator")
	if err := prog.Render(reqCtx, mx.NewCheckedWriter(&buf)); err != nil {
		t.Fatalf("render with request context failed: %v", err)
	}
	if n := strings.Count(buf.String(), `data-slot="progress-track"`); n != 1 {
		t.Errorf("dynamic progress-indicator child should be wrapped in 1 track at render time, got %d: %s", n, buf.String())
	}
}

type strictCtxSlotAttrib struct{ key any }

func (strictCtxSlotAttrib) AttribName() string { return "data-slot" }

func (a strictCtxSlotAttrib) AttribValue(ctx context.Context) (string, error) {
	v, ok := ctx.Value(a.key).(string)
	if !ok {
		panic("strictCtxSlotAttrib evaluated without request context")
	}
	return v, nil
}
