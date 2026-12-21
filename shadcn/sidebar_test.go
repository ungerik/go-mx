package shadcn

import (
	"strings"
	"testing"

	"unger.software/go-mx"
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
		`onclick="sidebarToggle(this)"`,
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
		`onclick="sidebarToggle(this)"`,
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

// Value: protects=SidebarMenuAction showOnHover=false and buttonOrLink href/type modes on SidebarGroupAction and SidebarMenuAction, SidebarMenuSkeleton(false) icon omission and class width override, and SidebarRail defaults/overrides; fails_when=showOnHover=false leaks md:opacity-0, href actions keep type="button" or <button>, showIcon=false renders an icon skeleton, or SidebarRail ignores caller overrides; why_new=TestSidebarNewVegaParts only tested showOnHover=true button, showIcon=true, and default SidebarRail; seam=none; no_claim=hover/focus CSS transitions in a browser
func TestSidebarVegaActionAndSkeletonBranches(t *testing.T) {
	// SidebarMenuAction(false) stays visible without md:opacity-0 and defaults to <button type="button">.
	always := render(t, SidebarMenuAction(false, "More"))
	if !strings.HasPrefix(always, "<button ") || !strings.Contains(always, `type="button"`) || !strings.Contains(always, `data-sidebar="menu-action"`) {
		t.Errorf("SidebarMenuAction(false) should render a typed button with data-sidebar: %s", always)
	}
	if strings.Contains(always, "md:opacity-0") || strings.Contains(always, "group-hover/menu-item:opacity-100") {
		t.Errorf("SidebarMenuAction(false) must not emit hover-only opacity classes: %s", always)
	}

	// Explicit type="submit" is preserved by buttonOrLink.
	submit := render(t, SidebarMenuAction(true, html.Type("submit"), "Go"))
	if !strings.Contains(submit, `type="submit"`) || strings.Contains(submit, `type="button"`) {
		t.Errorf("explicit type=submit should not be replaced by type=button: %s", submit)
	}

	// href switches both SidebarMenuAction and SidebarGroupAction to <a> without type.
	for name, out := range map[string]string{
		"SidebarMenuAction":  render(t, SidebarMenuAction(false, html.HRef("/more"), "More")),
		"SidebarGroupAction": render(t, SidebarGroupAction(html.HRef("/add"), "+")),
	} {
		if !strings.HasPrefix(out, "<a ") || strings.Contains(out, "type=") || !strings.Contains(out, "href=") {
			t.Errorf("%s with href should render <a> without type: %s", name, out)
		}
	}

	// SidebarMenuSkeleton(false) omits icon bar, keeps text bar, and allows class width override without style=.
	skel := render(t, SidebarMenuSkeleton(false, html.Class("[--skeleton-width:60%]")))
	if strings.Contains(skel, `data-sidebar="menu-skeleton-icon"`) {
		t.Errorf("SidebarMenuSkeleton(false) must not render an icon skeleton: %s", skel)
	}
	if !strings.Contains(skel, `data-sidebar="menu-skeleton-text"`) {
		t.Errorf("SidebarMenuSkeleton(false) missing text skeleton: %s", skel)
	}
	if !strings.Contains(skel, "[--skeleton-width:60%]") || strings.Contains(skel, "[--skeleton-width:70%]") || strings.Contains(skel, "style=") {
		t.Errorf("caller width class should replace default [--skeleton-width:70%%] without inline style: %s", skel)
	}

	// SidebarRail defaults and caller overrides.
	defRail := render(t, SidebarRail())
	for _, want := range []string{`<button `, `type="button"`, `tabindex="-1"`, `data-sidebar="rail"`, `onclick="sidebarToggle(this)"`} {
		if !strings.Contains(defRail, want) {
			t.Errorf("SidebarRail missing default %q: %s", want, defRail)
		}
	}
	customRail := render(t, SidebarRail(html.OnClick("mine()"), html.TabIndex(0), html.Attrib("title", "Custom")))
	for _, want := range []string{`onclick="mine()"`, `tabindex="0"`, `title="Custom"`} {
		if !strings.Contains(customRail, want) {
			t.Errorf("SidebarRail missing override %q: %s", want, customRail)
		}
	}
	if strings.Contains(customRail, "sidebarToggle(") {
		t.Errorf("caller onclick should override default sidebarToggle: %s", customRail)
	}
}

// Value: protects=independent SidebarRail and SidebarTrigger toggling, per-provider cookie restore during real HTML parse (without manual sidebarRestore), and zero window.k global leak; fails_when=sidebarToggle targets only the first provider, sidebarRestore runs only inside the one-time guard before later providers parse, or var k leaks onto window; why_new=previous test called sidebarRestore() manually after both providers existed and did not assert typeof window.k; seam=none; no_claim=HTTP cookie flags across origins
func TestSidebarMultipleProvidersInChrome(t *testing.T) {
	body := mx.Components{
		// Pre-seed sp-2's collapsed cookie before either SidebarProvider is parsed
		// to verify automatic per-instance restoration during initial page load.
		html.ScriptJS(`document.cookie='sidebar_state_sp-1=;path=/;max-age=0';document.cookie='sidebar_state_sp-2=false;path=/';`),
		SidebarProvider(html.ID("sp-1"),
			Sidebar(
				SidebarHeader(SidebarTrigger(html.ID("trig-1"))),
				SidebarRail(html.ID("rail-1")),
			),
		),
		SidebarProvider(html.ID("sp-2"),
			Sidebar(
				SidebarHeader(SidebarTrigger(html.ID("trig-2"))),
				SidebarRail(html.ID("rail-2")),
			),
		),
	}
	const script = /*js*/ `
var s1=document.getElementById('sp-1'), s2=document.getElementById('sp-2');
out.noGlobalK=typeof window.k==='undefined';
out.onInitialLoad=s1.dataset.state+','+s2.dataset.state;
document.getElementById('rail-2').click();
out.afterRail2Expand=s1.dataset.state+','+s2.dataset.state;
document.getElementById('trig-1').click();
out.afterTrig1Collapse=s1.dataset.state+','+s2.dataset.state;
s1.dataset.state='expanded';
s2.dataset.state='expanded';
window.sidebarRestore();
out.afterRestoreAll=s1.dataset.state+','+s2.dataset.state;
`
	got := runInChrome(t, body, script, nil)
	checkRecorded(t, got, map[string]any{
		"noGlobalK":          true,
		"onInitialLoad":      "expanded,collapsed",
		"afterRail2Expand":   "expanded,expanded",
		"afterTrig1Collapse": "collapsed,expanded",
		"afterRestoreAll":    "collapsed,expanded",
	})
}
