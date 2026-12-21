package shadcn

import (
	"strings"
	"testing"

	"unger.software/go-mx/html"
)

func TestInputGroup(t *testing.T) {
	out := render(t, InputGroup(
		InputGroupAddon("", "@"),
		InputGroupInput(html.Placeholder("Username")),
	))
	for _, want := range []string{
		`data-slot="input-group"`, `role="group"`,
		// The group carries border + focus ring, keyed off the control slot
		// (excluding controls inside nested popovers; & is HTML-escaped) and
		// direct-child aria-invalid (so nested popover invalid controls neither
		// leak into a valid group nor suppress an invalid outer control).
		"has-[[data-slot=input-group-control]:focus-visible]:[&amp;:not(:has([popover]_[data-slot=input-group-control]:focus-visible))]:border-ring",
		"has-[>[data-slot][aria-invalid=true]]:border-destructive",
		`data-slot="input-group-addon"`, `data-align="inline-start"`,
		`data-slot="input-group-control"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "cn-") {
		t.Errorf("unresolved cn-* token leaked into output: %s", out)
	}
}

func TestInputGroupInputBorderless(t *testing.T) {
	out := render(t, InputGroupInput())
	// The control must lose Input's own border/ring — the wrapper draws them;
	// a double border is the visible failure.
	for _, borderful := range []string{"rounded-md", "shadow-xs", "focus-visible:ring-3", "aria-invalid:ring-3"} {
		if strings.Contains(out, borderful) {
			t.Errorf("Input class %q should have been overridden: %s", borderful, out)
		}
	}
	for _, want := range []string{"rounded-none", "border-0", "shadow-none"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestInputGroupTextarea(t *testing.T) {
	out := render(t, InputGroupTextarea(html.Placeholder("Message")))
	for _, want := range []string{"<textarea", `data-slot="input-group-control"`, "rounded-none", "resize-none"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestInputGroupAddonFocusClick(t *testing.T) {
	out := render(t, InputGroupAddon("", "@"))
	// Clicking the addon focuses the input (port of upstream's onClick),
	// unless the click hit a button inside the addon.
	if !strings.Contains(out, "onclick=") || !strings.Contains(out, "closest('button')") {
		t.Errorf("missing default focus onclick: %s", out)
	}
	// A caller onclick replaces the default.
	custom := render(t, InputGroupAddon("", html.OnClick("doSomething()"), "@"))
	if strings.Contains(custom, "querySelector") {
		t.Errorf("caller onclick should replace the default: %s", custom)
	}
}

func TestInputGroupAddonAligns(t *testing.T) {
	end := render(t, InputGroupAddon(InputGroupAddonInlineEnd, "x"))
	if !strings.Contains(end, `data-align="inline-end"`) || !strings.Contains(end, "order-last") {
		t.Errorf("inline-end align missing: %s", end)
	}
	block := render(t, InputGroupAddon(InputGroupAddonBlockEnd, "x"))
	if !strings.Contains(block, "w-full") || !strings.Contains(block, "order-last") {
		t.Errorf("block-end align should span full width and order last: %s", block)
	}
	blockStart := render(t, InputGroupAddon(InputGroupAddonBlockStart, "x"))
	// block-start is a full-width row above the control: full width but
	// ordered first, the mirror of block-end.
	if !strings.Contains(blockStart, `data-align="block-start"`) ||
		!strings.Contains(blockStart, "w-full") || !strings.Contains(blockStart, "order-first") {
		t.Errorf("block-start align missing full-width/order-first classes: %s", blockStart)
	}
}

func TestInputGroupButton(t *testing.T) {
	out := render(t, InputGroupButton("", "", "Search"))
	for _, want := range []string{
		`data-slot="button"`, `data-variant="ghost"`, `data-size="xs"`, `type="button"`,
		// xs height must win the merge against ButtonClasses' default h-9,
		// or the button would overflow the group's h-9 frame.
		"h-6",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "h-9") {
		t.Errorf("default button height should have been overridden: %s", out)
	}
	// The xs button carries Button's xs size, not the default size, so the
	// default px-2.5 and inline-icon pr-2/pl-2 padding must not leak into an
	// h-6 button.
	for _, leaked := range []string{"px-2.5", "has-data-[icon=inline-end]:pr-2", "has-data-[icon=inline-start]:pl-2"} {
		if strings.Contains(out, leaked) {
			t.Errorf("default size padding %q leaked into xs button: %s", leaked, out)
		}
	}
}

func TestInputGroupButtonSizesAndVariant(t *testing.T) {
	// The non-default sizes each map to a distinct class string; icon-sm is
	// the square size-8 variant.
	iconSM := render(t, InputGroupButton(ButtonDefault, InputGroupButtonIconSM, "×"))
	for _, want := range []string{`data-size="icon-sm"`, `data-variant="default"`, "size-8"} {
		if !strings.Contains(iconSM, want) {
			t.Errorf("missing %q in %s", want, iconSM)
		}
	}
	iconXS := render(t, InputGroupButton("", InputGroupButtonIconXS, "×"))
	if !strings.Contains(iconXS, `data-size="icon-xs"`) || !strings.Contains(iconXS, "size-6") {
		t.Errorf("icon-xs size classes missing: %s", iconXS)
	}
	for name, rendered := range map[string]string{"icon-sm": iconSM, "icon-xs": iconXS} {
		for _, leaked := range []string{"has-data-[icon=inline-end]:pr-2", "has-data-[icon=inline-start]:pl-2"} {
			if strings.Contains(rendered, leaked) {
				t.Errorf("%s leaked default inline-icon padding %q: %s", name, leaked, rendered)
			}
		}
	}
	// A non-ghost variant flows through to the button unchanged (unlike size,
	// only variant "" is defaulted). The sm size carries Button's sm size
	// (h-8), so it must not fall back to the default h-9 or pr-2/pl-2 padding.
	outline := render(t, InputGroupButton(ButtonOutline, InputGroupButtonSM, "Go"))
	if !strings.Contains(outline, `data-variant="outline"`) || !strings.Contains(outline, `data-size="sm"`) {
		t.Errorf("outline/sm should pass through: %s", outline)
	}
	if !strings.Contains(outline, "h-8") || strings.Contains(outline, "h-9") ||
		strings.Contains(outline, "has-data-[icon=inline-end]:pr-2") ||
		strings.Contains(outline, "has-data-[icon=inline-start]:pl-2") {
		t.Errorf("sm button should be h-8 with no leaked default size: %s", outline)
	}
}

func TestInputGroupText(t *testing.T) {
	out := render(t, InputGroupText("USD"))
	if !strings.Contains(out, "<span") || !strings.Contains(out, "text-muted-foreground") {
		t.Errorf("missing span or classes: %s", out)
	}
}
