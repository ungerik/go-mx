package shadcn

import (
	"strings"
	"testing"
)

func TestMenubarComposition(t *testing.T) {
	out := render(t, Menubar(
		MenubarMenu(
			MenubarTrigger("file", "File"),
			MenubarContent("file", "",
				MenubarItem("New", MenubarShortcut("⌘N")),
				MenubarItem("Open"),
				MenubarSeparator(),
				MenubarSub(
					MenubarSubTrigger("file-recent", "Open Recent"),
					MenubarSubContent("file-recent",
						MenubarItem("project-a"),
					),
				),
			),
		),
		MenubarMenu(
			MenubarTrigger("edit", "Edit"),
			MenubarContent("edit", "",
				MenubarItem("Cut"),
				MenubarItem("Paste"),
			),
		),
	))
	for _, want := range []string{
		`data-slot="menubar"`,
		`role="menubar"`,
		"window.menubarHover",
		`data-slot="menubar-menu"`,
		`data-slot="menubar-trigger"`,
		`popovertarget="file"`,
		`popovertarget="edit"`,
		`aria-haspopup="menu"`,
		`onmouseenter="menubarHover(this)"`,
		"anchor-name: --file",
		"anchor-name: --edit",
		"focus:bg-muted",
		"aria-expanded:bg-muted",
		`data-slot="menubar-content"`,
		`id="file"`,
		`id="edit"`,
		`popover="auto"`,
		`role="menu"`,
		`data-slot="menubar-item"`,
		`data-slot="menubar-shortcut"`,
		`data-slot="menubar-separator"`,
		`data-slot="menubar-sub-trigger"`,
		`data-slot="menubar-sub-content"`,
		`data-submenu="true"`,
		">File<",
		">Edit<",
		">New<",
		">project-a<",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "data-[state=open]") {
		t.Errorf("Radix data-[state=open] should have been rewritten: %s", out)
	}
}

func TestMenubarTriggerValidateIDPanics(t *testing.T) {
	for _, bad := range []string{"", "bad id"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected MenubarTrigger panic for id %q", bad)
				}
			}()
			MenubarTrigger(bad)
		}()
	}
}

// Value: protects=Menubar checkbox/radio/label/group items and the vega menuFamily contract split (menubar left indicator + min-w-36 + text-sm label vs dropdown/context right indicator + text-xs label, per-family group/*-item shortcut hooks, and SubContent shadow-lg without min-w-36); fails_when=menuFamily configs drift between menubar/dropdown/context or MenubarCheckboxItem/MenubarRadioItem break indicator state; why_new=menubar_test.go never rendered MenubarCheckboxItem, MenubarRadioGroup, MenubarRadioItem, MenubarLabel, or MenubarGroup and no test pinned menuFamily's vega indicator/width/group split; seam=none; no_claim=visual layout or browser focus styling
func TestMenubarFamilyVegaItemsAndParity(t *testing.T) {
	out := render(t, Menubar(
		MenubarMenu(
			MenubarTrigger("view", "View"),
			MenubarContent("view", "",
				MenubarLabel("Layout"),
				MenubarGroup(
					MenubarItem("Reload", MenubarShortcut("⌘R")),
				),
				MenubarCheckboxItem(true, "Status Bar"),
				MenubarCheckboxItem(false, "Activity Bar"),
				MenubarRadioGroup("panel",
					MenubarRadioItem("panel", "left", true, "Left"),
					MenubarRadioItem("panel", "right", false, "Right"),
				),
				MenubarSub(
					MenubarSubTrigger("view-sub", "More"),
					MenubarSubContent("view-sub", MenubarItem("Sub")),
				),
			),
		),
	))
	for _, want := range []string{
		`data-slot="menubar-label"`,
		"text-sm font-medium",
		`data-slot="menubar-group"`,
		"group/menubar-item",
		"group-focus/menubar-item:text-accent-foreground",
		`data-slot="menubar-checkbox-item"`,
		`aria-checked="true"`,
		`aria-checked="false"`,
		"pr-2 pl-8", // menubar keeps checkbox/radio indicators on the left
		"left-2",
		`data-slot="menubar-radio-group"`,
		`data-slot="menubar-radio-item"`,
		"lucide-check",
		"lucide-circle",
		"min-w-36",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if n := strings.Count(out, "lucide-check"); n != 1 {
		t.Errorf("only checked MenubarCheckboxItem should render lucide-check, got %d: %s", n, out)
	}
	if n := strings.Count(out, "lucide-circle"); n != 1 {
		t.Errorf("only selected MenubarRadioItem should render lucide-circle, got %d: %s", n, out)
	}

	// SubContent drops contentExtra (min-w-36) and upgrades shadow to shadow-lg.
	sub := render(t, MenubarSubContent("sub1", MenubarItem("A")))
	if !strings.Contains(sub, "shadow-lg") || strings.Contains(sub, "min-w-36") {
		t.Errorf("MenubarSubContent should carry shadow-lg and keep min-w-32 instead of min-w-36: %s", sub)
	}

	// Contrast with DropdownMenu/ContextMenu: right-aligned indicators, text-xs labels, per-family group hooks.
	dd := render(t, DropdownMenuContent("dd1", "",
		DropdownMenuLabel("L"),
		DropdownMenuItem("I", DropdownMenuShortcut("⌘I")),
		DropdownMenuCheckboxItem(true, "C"),
	))
	for _, want := range []string{"pr-8 pl-2", "right-2", "text-xs font-medium", "group/dropdown-menu-item", "group-focus/dropdown-menu-item:text-accent-foreground"} {
		if !strings.Contains(dd, want) {
			t.Errorf("DropdownMenu missing vega menuFamily token %q: %s", want, dd)
		}
	}
	cm := render(t, ContextMenuContent("cm1",
		ContextMenuItem("I", ContextMenuShortcut("⌘C")),
		ContextMenuCheckboxItem(true, "C"),
	))
	for _, want := range []string{"min-w-36", "pr-8 pl-2", "right-2", "group/context-menu-item", "group-focus/context-menu-item:text-accent-foreground"} {
		if !strings.Contains(cm, want) {
			t.Errorf("ContextMenu missing vega menuFamily token %q: %s", want, cm)
		}
	}
}
