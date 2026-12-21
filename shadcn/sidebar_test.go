package shadcn

import (
	"strings"
	"testing"

	"unger.software/go-mx/html"
)

func TestSidebarComposition(t *testing.T) {
	out := render(t, SidebarProvider(
		Sidebar(
			SidebarHeader(SidebarTrigger()),
			SidebarContent(
				SidebarGroup(
					SidebarGroupLabel("Platform"),
					SidebarGroupContent(
						SidebarMenu(
							SidebarMenuItem(
								SidebarMenuButton(html.DataAttr("active", "true"), "Home"),
								SidebarMenuBadge("3"),
							),
							SidebarMenuItem(
								SidebarMenuButton("More"),
								SidebarMenuSub(
									SidebarMenuSubItem(SidebarMenuSubButton(html.HRef("#"), "Sub")),
								),
							),
						),
					),
				),
			),
			SidebarSeparator(),
			SidebarFooter("footer"),
		),
		SidebarInset("main content"),
	))
	for _, want := range []string{
		`data-slot="sidebar-wrapper"`,
		"group/sidebar-wrapper",
		`data-state="expanded"`,
		"--sidebar-width:",
		"window.sidebarToggle",
		"sidebar_state",
		`data-slot="sidebar"`,
		"w-[var(--sidebar-width)]",
		"group-data-[state=collapsed]/sidebar-wrapper:w-[var(--sidebar-width-icon)]",
		`data-slot="sidebar-trigger"`,
		`onclick="sidebarToggle()"`,
		"lucide-panel-left",
		`data-slot="sidebar-header"`,
		`data-slot="sidebar-content"`,
		`data-slot="sidebar-group-label"`,
		`data-slot="sidebar-menu"`,
		"<ul ",
		`data-slot="sidebar-menu-item"`,
		"<li ",
		`data-slot="sidebar-menu-button"`,
		`data-active="true"`,
		`data-slot="sidebar-menu-badge"`,
		`data-slot="sidebar-menu-sub"`,
		`data-slot="sidebar-menu-sub-button"`,
		`data-slot="sidebar-separator"`,
		`data-slot="sidebar-inset"`,
		"<main ",
		"Platform",
		"main content",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

// TestSidebarMenuButtonLink checks that a menu button given an href is a link,
// as upstream's asChild navigation item, without the type a button gets.
func TestSidebarMenuButtonLink(t *testing.T) {
	link := render(t, SidebarMenuButton(html.HRef("/docs"), "Docs"))
	if !strings.HasPrefix(link, "<a ") || strings.Contains(link, "type=") || !strings.Contains(link, `href="/docs"`) {
		t.Errorf("not a link: %s", link)
	}
	button := render(t, SidebarMenuButton("Run"))
	if !strings.HasPrefix(button, "<button ") || !strings.Contains(button, `type="button"`) {
		t.Errorf("not a button: %s", button)
	}
}

func TestSidebarNewVegaParts(t *testing.T) {
	out := render(t, SidebarProvider(
		Sidebar(
			SidebarHeader(SidebarInput(html.Placeholder("Search..."))),
			SidebarContent(
				SidebarGroup(
					SidebarGroupLabel("Projects"),
					SidebarGroupAction(html.Attrib("aria-label", "Add"), "+"),
					SidebarGroupContent(
						SidebarMenu(
							SidebarMenuItem(
								SidebarMenuButton("Alpha"),
								SidebarMenuAction(true, html.Attrib("aria-label", "More"), "..."),
							),
							SidebarMenuItem(SidebarMenuSkeleton(true)),
						),
					),
				),
			),
			SidebarRail(),
		),
	))
	for _, want := range []string{
		`data-slot="sidebar-input"`,
		`placeholder="Search..."`,
		`data-slot="sidebar-group-action"`,
		`data-slot="sidebar-menu-action"`,
		"md:opacity-0",
		`data-slot="sidebar-menu-skeleton"`,
		"[--skeleton-width:70%]",
		`data-sidebar="menu-skeleton-icon"`,
		`data-sidebar="menu-skeleton-text"`,
		`data-slot="sidebar-rail"`,
		`onclick="sidebarToggle()"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	skel := render(t, SidebarMenuSkeleton(false))
	if strings.Contains(skel, "style=") {
		t.Errorf("default SidebarMenuSkeleton should not emit an inline style attribute: %s", skel)
	}
}
