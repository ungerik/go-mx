package shadcn

import (
	"strings"
	"testing"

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
