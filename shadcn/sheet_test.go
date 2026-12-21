package shadcn

import (
	"strings"
	"testing"
)

func TestSheetComposition(t *testing.T) {
	out := render(t, Sheet(
		SheetTrigger("s1", "Open"),
		SheetContent("s1", "",
			SheetHeader(
				SheetTitle("Edit profile"),
				SheetDescription("Make changes here."),
			),
			SheetFooter(SheetClose("Close")),
		),
	))
	for _, want := range []string{
		`data-slot="sheet"`,
		`data-slot="sheet-trigger"`,
		"document.getElementById('s1').showModal()",
		`data-slot="sheet-content"`,
		"<dialog ",
		`id="s1"`,
		"open:flex",
		"right-0", // default side
		"left-auto",
		"backdrop:bg-black/10",
		"bg-popover",
		"if(event.target===this)this.close()",
		`data-slot="sheet-header"`,
		`data-slot="sheet-title"`,
		`data-slot="sheet-description"`,
		`data-slot="sheet-footer"`,
		`data-slot="sheet-close"`,
		"lucide-x",
		"Edit profile",
		">Open<",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	for _, gone := range []string{"data-[state=", "data-open:", "data-closed:", "data-starting-style:", "data-ending-style:", "cn-"} {
		if strings.Contains(out, gone) {
			t.Errorf("library-only / cn token %q should have been dropped: %s", gone, out)
		}
	}
}

func TestSheetSides(t *testing.T) {
	cases := map[SheetSide]string{
		SheetTop:    "top-0",
		SheetRight:  "right-0",
		SheetBottom: "bottom-0",
		SheetLeft:   "left-0",
	}
	for side, want := range cases {
		out := render(t, SheetContent("x", side))
		if !strings.Contains(out, want) {
			t.Errorf("side %q: missing %q in %s", side, want, out)
		}
	}
}

func TestSheetValidateIDPanics(t *testing.T) {
	for _, bad := range []string{"", "bad id"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected SheetTrigger panic for id %q", bad)
				}
			}()
			SheetTrigger(bad)
		}()
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected SheetContent panic for id %q", bad)
				}
			}()
			SheetContent(bad, "")
		}()
	}
}

// TestSheetSlidesFromItsSide checks upstream's slide-in-from-<side>: each
// side starts and ends translated beyond its own edge.
func TestSheetSlidesFromItsSide(t *testing.T) {
	for side, want := range map[SheetSide]string{
		SheetTop:    "-translate-y-full open:translate-y-0 starting:open:-translate-y-full",
		SheetBottom: "translate-y-full open:translate-y-0 starting:open:translate-y-full",
		SheetLeft:   "-translate-x-full open:translate-x-0 starting:open:-translate-x-full",
		SheetRight:  "translate-x-full open:translate-x-0 starting:open:translate-x-full",
	} {
		if out := render(t, SheetContent("s", side)); !strings.Contains(out, want) {
			t.Errorf("%s: missing %q in %s", side, want, out)
		}
	}
}
