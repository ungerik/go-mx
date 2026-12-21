package shadcn

import (
	"strings"
	"testing"
)

func TestTooltipComposition(t *testing.T) {
	out := render(t, Tooltip(
		TooltipTrigger("tt1", "Hover me"),
		TooltipContent("tt1", "", "Hint!"),
	))
	for _, want := range []string{
		`data-slot="tooltip"`,
		`data-slot="tooltip-trigger"`,
		`<span `,
		`aria-describedby="tt1"`,
		"anchor-name: --tt1", // trigger must declare the anchor the content positions against

		`onmouseover="tooltipShow(this,'tt1',event)"`,
		`onmouseout="tooltipHide(this,'tt1',event)"`,
		`onfocusin="tooltipShow(this,'tt1',event)"`,
		`onfocusout="tooltipHide(this,'tt1',event)"`,
		`data-slot="tooltip-content"`,
		`id="tt1"`,
		`popover="auto"`,
		`role="tooltip"`,
		"position-area: top", // default side
		"<script>",
		"window.tooltipShow",
		"window.tooltipHide",
		">Hover me<",
		">Hint!<",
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

func TestTooltipDefaultSideIsTop(t *testing.T) {
	out := render(t, TooltipContent("tt1", ""))
	if !strings.Contains(out, "position-area: top") {
		t.Errorf("default tooltip side should be top: %s", out)
	}
}

func TestTooltipValidateIDPanics(t *testing.T) {
	for _, bad := range []string{"", "bad id"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected TooltipTrigger panic for id %q", bad)
				}
			}()
			TooltipTrigger(bad)
		}()
	}
}
