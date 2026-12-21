package shadcn

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/internal/headless"
)

// render renders a component with a double-quote CheckedWriter and fails the
// test on any render error (which includes the duplicate-attribute check).
func render(t *testing.T, c mx.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(context.Background(), mx.NewCheckedWriter(&b)); err != nil {
		t.Fatalf("render error: %v\npartial output:\n%s", err, b.String())
	}
	return b.String()
}

// runInChrome serves a page holding body at "/" of a test server, together
// with routes, loads it in headless Chrome and returns what script recorded.
// script is the body of an async function run after the page loaded: it
// records its findings as properties of out, may await wait(ms), and
// anything it throws is recorded as out.error. Without Chrome the test is
// skipped (see [headless.Chrome]).
func runInChrome(t *testing.T, body mx.Component, script string, routes map[string]http.HandlerFunc) map[string]any {
	t.Helper()
	chrome := headless.Chrome(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		page := mx.Components{
			mx.Raw(`<!DOCTYPE html><html><head><meta charset="utf-8"></head><body>`),
			body,
			mx.Raw(`<pre id="result"></pre><script>var wait=function(ms){return new Promise(function(r){setTimeout(r,ms);});};` +
				`window.addEventListener('load',function(){(async function(){var out={};try{` + script +
				`}catch(e){out.error=String(e&&e.stack||e);}document.getElementById('result').textContent=JSON.stringify(out);})();});</script></body></html>`),
		}
		if err := page.Render(r.Context(), mx.NewCheckedWriter(w)); err != nil {
			t.Errorf("render page: %v", err)
		}
	})
	for pattern, handler := range routes {
		mux.HandleFunc(pattern, handler)
	}
	srv := httptest.NewServer(mux)
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	dom, err := headless.DumpDOM(ctx, chrome, srv.URL+"/", 10*time.Second)
	if err != nil {
		t.Fatalf("headless Chrome: %v", err)
	}
	result, ok := headless.Result(dom)
	if !ok || result == "" {
		t.Fatalf("the page recorded no result:\n%s", dom)
	}
	out := map[string]any{}
	if err := json.Unmarshal([]byte(result), &out); err != nil {
		t.Fatalf("result %q: %v", result, err)
	}
	if e, ok := out["error"]; ok {
		t.Fatalf("page script failed: %v", e)
	}
	return out
}

// checkRecorded compares what [runInChrome] recorded with want, as JSON
// values: strings, numbers (float64) and booleans.
func checkRecorded(t *testing.T, got, want map[string]any) {
	t.Helper()
	for key, w := range want {
		if g, ok := got[key]; !ok {
			t.Errorf("%s: not recorded", key)
		} else if g != w {
			t.Errorf("%s = %#v, want %#v", key, g, w)
		}
	}
}

func TestFinish(t *testing.T) {
	t.Run("base only", func(t *testing.T) {
		out := render(t, StyleSlot(html.Div(), "thing", "p-2 text-sm"))
		if !strings.Contains(out, `data-slot="thing"`) {
			t.Errorf("missing data-slot: %s", out)
		}
		if !strings.Contains(out, `class="p-2 text-sm"`) {
			t.Errorf("missing merged class: %s", out)
		}
	})

	t.Run("caller class overrides base", func(t *testing.T) {
		out := render(t, StyleSlot(html.Div(html.Class("p-8")), "thing", "p-2 text-sm"))
		if strings.Contains(out, "p-2") {
			t.Errorf("conflicting base class p-2 should be dropped: %s", out)
		}
		if !strings.Contains(out, "p-8") || !strings.Contains(out, "text-sm") {
			t.Errorf("expected p-8 and text-sm: %s", out)
		}
	})

	t.Run("two caller class attribs merge into one", func(t *testing.T) {
		out := render(t, StyleSlot(html.Div(html.Class("p-2"), html.Class("m-4")), "thing", "text-sm"))
		if n := strings.Count(out, "class="); n != 1 {
			t.Errorf("expected exactly one class attribute, got %d: %s", n, out)
		}
		for _, c := range []string{"text-sm", "p-2", "m-4"} {
			if !strings.Contains(out, c) {
				t.Errorf("missing %s: %s", c, out)
			}
		}
	})

	t.Run("caller data-slot is dropped", func(t *testing.T) {
		out := render(t, StyleSlot(html.Div(html.DataAttr("slot", "evil")), "thing", ""))
		if !strings.Contains(out, `data-slot="thing"`) || strings.Contains(out, "evil") {
			t.Errorf("caller data-slot must not override component slot: %s", out)
		}
	})

	t.Run("duplicate attribute last wins, no render error", func(t *testing.T) {
		out := render(t, StyleSlot(html.Div(html.ID("a"), html.ID("b")), "thing", ""))
		if !strings.Contains(out, `id="b"`) || strings.Contains(out, `id="a"`) {
			t.Errorf("last id should win: %s", out)
		}
	})

	t.Run("attribute order: data-slot first, class last", func(t *testing.T) {
		out := render(t, StyleSlot(html.DivID("x"), "thing", "p-2"))
		if !strings.HasPrefix(out, `<div data-slot="thing" id="x" class="`) {
			t.Errorf("unexpected attribute order: %s", out)
		}
	})

	t.Run("typed-nil attribute is a render error, not a panic", func(t *testing.T) {
		// StyleSlot must not call methods on it; Element.Render refuses it.
		e := StyleSlot(html.Div((*mx.Attribute)(nil)), "thing", "p-2")
		var b strings.Builder
		if err := e.Render(t.Context(), mx.NewCheckedWriter(&b)); err == nil {
			t.Errorf("typed-nil attribute rendered without error: %s", b.String())
		}
	})
}

// TestNoLibraryOnlySelectorsOrCNTokens renders every vega-ported component and
// guards that no unresolved cn-* style token and no Base UI / Radix-only
// data-attribute selector leaked into emitted class strings.
func TestNoLibraryOnlySelectorsOrCNTokens(t *testing.T) {
	month := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	sel := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)
	samples := map[string]mx.Component{
		"Button":         mx.Components{Button(ButtonDefault, SizeDefault, "a"), Button(ButtonDestructive, SizeSM, "b"), Button(ButtonOutline, SizeXS, "c"), Button(ButtonSecondary, SizeLG, "d"), Button(ButtonGhost, SizeIcon, "e"), Button(ButtonLink, SizeIconSM, "f")},
		"Badge":          mx.Components{Badge(BadgeDefault, "a"), Badge(BadgeSecondary, "b"), Badge(BadgeDestructive, "c"), Badge(BadgeOutline, "d"), Badge(BadgeGhost, "e"), Badge(BadgeLink, "f")},
		"Alert":          Alert(AlertDestructive, AlertTitle("t"), AlertDescription("d"), AlertAction("x")),
		"Card":           Card(CardHeader(CardTitle("t"), CardDescription("d"), CardAction("a")), CardContent("c"), CardFooter("f")),
		"Separator":      mx.Components{Separator(SeparatorHorizontal), Separator(SeparatorVertical)},
		"Skeleton":       Skeleton(),
		"Avatar":         AvatarGroup(Avatar(AvatarImage(html.Src("/a.png")), AvatarFallback("A"), AvatarBadge()), AvatarGroupCount("+2")),
		"Breadcrumb":     Breadcrumb(BreadcrumbList(BreadcrumbItem(BreadcrumbLink(html.HRef("/"), "H")), BreadcrumbSeparator(), BreadcrumbItem(BreadcrumbEllipsis()), BreadcrumbItem(BreadcrumbPage("P")))),
		"Pagination":     Pagination(PaginationContent(PaginationItem(PaginationPrevious()), PaginationItem(PaginationLink(true, "", "1")), PaginationItem(PaginationEllipsis()), PaginationItem(PaginationNext()))),
		"Table":          Table(TableCaption("c"), TableHeader(TableRow(TableHead("h"))), TableBody(TableRow(TableCell("v"))), TableFooter(TableRow(TableCell("f")))),
		"Label":          Label("L"),
		"Input":          Input(),
		"Textarea":       Textarea(),
		"Checkbox":       Checkbox(),
		"Switch":         Switch(),
		"RadioGroup":     RadioGroup("rg", RadioGroupItem("rg", "a")),
		"Select":         Select(SelectGroup("g", SelectOption("a", "A"))),
		"Slider":         mx.Components{Slider(0, 100, 1, []float64{50}, "s1"), Slider(0, 100, 1, []float64{20, 80}, "s2")},
		"InputOTP":       mx.Components{InputOTP("otp", "code", 4), InputOTPSeparator()},
		"Progress":       mx.Components{Progress(50), Progress(60, ProgressLabel("L"), ProgressValue("60%"))},
		"Toggle":         mx.Components{Toggle(ToggleDefault, ToggleSizeDefault, "a"), Toggle(ToggleOutline, ToggleSizeSM, "b")},
		"ToggleGroup":    ToggleGroup(ToggleGroupSingle, ToggleOutline, ToggleSizeDefault, "tg", ToggleGroupVertical, ToggleGroupSpacing(2), ToggleGroupItem("tg", "a", ToggleOutline, ToggleSizeDefault, "A")),
		"Collapsible":    Collapsible(CollapsibleTrigger("T"), CollapsibleContent("C")),
		"Accordion":      Accordion(AccordionItem("acc", AccordionTrigger("Q"), AccordionContent("A"))),
		"Tabs":           Tabs("tabs", TabsList(TabsTrigger("tabs", "a", true, "A")), TabsContent("tabs", "a", true, "Body")),
		"ScrollArea":     ScrollArea("content"),
		"Carousel":       Carousel(CarouselContent(CarouselItem("1")), CarouselPrevious(), CarouselNext()),
		"Resizable":      ResizablePanelGroup(ResizeHorizontal, ResizablePanel("A"), ResizableHandle(), ResizablePanel("B")),
		"AlertDialog":    AlertDialog(AlertDialogTrigger("ad", "Open"), AlertDialogContent("ad", AlertDialogHeader(AlertDialogMedia(), AlertDialogTitle("T"), AlertDialogDescription("D")), AlertDialogFooter(AlertDialogCancel("C"), AlertDialogAction("OK")))),
		"Dialog":         Dialog(DialogTrigger("dlg", "Open"), DialogContent("dlg", DialogHeader(DialogTitle("T"), DialogDescription("D")), DialogFooter(DialogClose("C")))),
		"Sheet":          Sheet(SheetTrigger("sh", "Open"), SheetContent("sh", SheetRight, SheetHeader(SheetTitle("T"), SheetDescription("D")), SheetFooter(SheetClose("C")))),
		"Drawer":         Drawer(DrawerTrigger("dr", "Open"), DrawerContent("dr", DrawerHeader(DrawerTitle("T"), DrawerDescription("D")), DrawerFooter(DrawerClose("C")))),
		"Popover":        Popover(PopoverTrigger("pop", "Open"), PopoverContent("pop", PopoverBottom, PopoverHeader(PopoverTitle("T"), PopoverDescription("D")), "Body")),
		"Tooltip":        Tooltip(TooltipTrigger("tt", "Hover"), TooltipContent("tt", PopoverTop, "Tip")),
		"HoverCard":      HoverCard(HoverCardTrigger("hc", 0, 0, "Hover"), HoverCardContent("hc", PopoverBottom, 0, 0, "Card")),
		"DropdownMenu":   DropdownMenu(DropdownMenuTrigger("dm", "M"), DropdownMenuContent("dm", PopoverBottom, DropdownMenuLabel("L"), DropdownMenuItem("I", DropdownMenuShortcut("⌘K")), DropdownMenuCheckboxItem(true, "C"), DropdownMenuRadioGroup("r", DropdownMenuRadioItem("r", "1", true, "R")), DropdownMenuSeparator(), DropdownMenuSub(DropdownMenuSubTrigger("dms", "S"), DropdownMenuSubContent("dms", DropdownMenuItem("SI"))))),
		"ContextMenu":    ContextMenu(ContextMenuTrigger("cm", "T"), ContextMenuContent("cm", ContextMenuLabel("L"), ContextMenuItem("I", ContextMenuShortcut("⌘C")), ContextMenuCheckboxItem(true, "C"), ContextMenuRadioGroup("cr", ContextMenuRadioItem("cr", "1", true, "R")), ContextMenuSeparator(), ContextMenuSub(ContextMenuSubTrigger("cms", "S"), ContextMenuSubContent("cms", ContextMenuItem("SI"))))),
		"Menubar":        Menubar(MenubarMenu(MenubarTrigger("mb", "File"), MenubarContent("mb", PopoverBottom, MenubarLabel("L"), MenubarItem("I", MenubarShortcut("⌘N")), MenubarCheckboxItem(true, "C"), MenubarRadioGroup("mr", MenubarRadioItem("mr", "1", true, "R")), MenubarSeparator(), MenubarSub(MenubarSubTrigger("mbs", "S"), MenubarSubContent("mbs", MenubarItem("SI")))))),
		"NavigationMenu": NavigationMenu(NavigationMenuList(NavigationMenuItem(NavigationMenuTrigger("nm", "Nav"), NavigationMenuContent("nm", PopoverBottom, NavigationMenuLink(true, html.HRef("/"), "Home"))))),
		"Command":        Command(CommandInput(), CommandList(CommandEmpty("None"), CommandGroup("G", CommandItem("Item", CommandShortcut("⌘I"))), CommandSeparator())),
		"Calendar":       CalendarWith(CalendarOptions{Name: "d", Mode: CalendarRange, Today: sel, CaptionLayout: CalendarCaptionDropdown}, month, sel),
		"Toaster":        mx.Components{Toaster(), ToastViewport(Toast(ToastContent(ToastIcon(ToastSuccess), ToastTitle("T"), ToastDescription("D"), ToastAction("A"), ToastClose())))},
		"Sidebar":        SidebarProvider(Sidebar(SidebarHeader(SidebarTrigger(), SidebarInput()), SidebarContent(SidebarGroup(SidebarGroupLabel("G"), SidebarGroupAction("+"), SidebarGroupContent(SidebarMenu(SidebarMenuItem(SidebarMenuButton("B"), SidebarMenuAction(true, "..."), SidebarMenuBadge("1"), SidebarMenuSub(SidebarMenuSubItem(SidebarMenuSubButton(html.HRef("#"), "S")))), SidebarMenuItem(SidebarMenuSkeleton(true)))))), SidebarSeparator(), SidebarFooter("F"), SidebarRail()), SidebarInset("Main")),
	}
	forbidden := []string{
		"cn-",
		"data-open:",
		"data-closed:",
		"data-checked:",
		"data-unchecked:",
		"data-disabled:",
		"data-highlighted:",
		"data-active:",
		"data-popup-open:",
		"data-starting-style:",
		"data-ending-style:",
		"data-horizontal:",
		"data-vertical:",
		"data-selected:",
		"data-[state=open]",
		"data-[state=closed]",
		"data-[state=checked]",
		"data-[state=on]",
		"data-[state=active]",
	}
	for name, comp := range samples {
		out := render(t, comp)
		for _, bad := range forbidden {
			if strings.Contains(out, bad) {
				t.Errorf("%s emitted forbidden token %q: %s", name, bad, out)
			}
		}
	}
}

// TestTypedOptionAttribErrors verifies that invalid values of the typed
// mx.Attrib option helpers defer an error to render time instead of silently
// emitting invalid data-* attributes.
func TestTypedOptionAttribErrors(t *testing.T) {
	cases := map[string]mx.Component{
		"AvatarSize":             Avatar(AvatarSize("bad")),
		"CardSize":               Card(CardSize("bad")),
		"SwitchSize":             Switch(SwitchSize("bad")),
		"TabsOrientation":        Tabs("t", TabsOrientation("bad")),
		"TabsListVariant":        TabsList(TabsListVariant("bad")),
		"ToggleGroupOrientation": ToggleGroup(ToggleGroupSingle, "", "", "tg", ToggleGroupOrientation("bad")),
		"ToggleGroupSpacing":     ToggleGroup(ToggleGroupSingle, "", "", "tg", ToggleGroupSpacing(-1)),
	}
	for name, comp := range cases {
		t.Run(name, func(t *testing.T) {
			var b strings.Builder
			if err := comp.Render(t.Context(), mx.NewCheckedWriter(&b)); err == nil {
				t.Errorf("expected deferred render error for invalid %s, got: %s", name, b.String())
			}
		})
	}
}

const interactionHelpers = /*js*/ `
function key(k,t=document.activeElement){return t.dispatchEvent(new KeyboardEvent('keydown',{key:k,bubbles:true,cancelable:true}));}
const by=id=>document.getElementById(id), active=()=>document.activeElement.id,

 opened=id=>by(id).matches(':popover-open'),
 hover=(t,type='pointerover')=>t.dispatchEvent(new PointerEvent(type,{bubbles:true,pointerType:'mouse'}));`
