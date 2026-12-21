package shadcn

import (
	"strings"
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

func TestSwitchDefault(t *testing.T) {
	out := render(t, Switch())
	for _, want := range []string{
		`<input `,
		`data-slot="switch"`,
		`type="checkbox"`,
		`role="switch"`,
		"peer", // base
		"checked:bg-primary",
		"dark:not-checked:bg-input/80",
		"before:content-['']",
		"checked:before:translate-x-[calc(100%-2px)]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, " dark:bg-input/80") {
		t.Errorf("unscoped dark:bg-input/80 would compete with checked:bg-primary: %s", out)
	}
	// Library-only data-state / Base UI selectors must be gone.
	for _, bad := range []string{"data-[state=", "data-checked:", "data-unchecked:", "data-disabled:", "cn-"} {
		if strings.Contains(out, bad) {
			t.Errorf("library-only / cn token %q should have been rewritten: %s", bad, out)
		}
	}
}

func TestSwitchCallerAttrsPassThrough(t *testing.T) {
	out := render(t, Switch(html.Name("notify"), html.Value("on"), html.Checked, html.Disabled))
	for _, want := range []string{`name="notify"`, `value="on"`, "checked", "disabled"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestSwitchCallerTypeOverride(t *testing.T) {
	// A caller-supplied type wins over the default; the input still renders.
	out := render(t, Switch(html.Type("checkbox"), html.Class("w-12")))
	if !strings.Contains(out, `type="checkbox"`) || !strings.Contains(out, "w-12") {
		t.Errorf("caller type/class should pass through: %s", out)
	}
}

func TestSwitchSizeAttr(t *testing.T) {
	def := render(t, Switch())
	if !strings.Contains(def, `data-size="default"`) {
		t.Errorf("default switch should emit data-size=default: %s", def)
	}
	sm := render(t, Switch(SwitchSizeSM))
	if !strings.Contains(sm, `data-size="sm"`) || !strings.Contains(sm, "data-[size=sm]:h-[14px]") {
		t.Errorf("small switch should carry data-size=sm and sm classes: %s", sm)
	}
}

// Value: protects=caller-owned attribute slice backing arrays against silent overwrite when void-element components append default attributes; fails_when=Switch, SidebarInput, Checkbox, or RadioGroupItem appends defaults directly onto a variadic slice with spare capacity; why_new=passing a sub-slice like attrs[:2]... overwrote attrs[2] with default attributes in production; seam=none; no_claim=concurrent goroutine race detector
func TestVoidComponentsDoNotMutateCallerSlice(t *testing.T) {
	attrs := []mx.Attrib{html.Type("checkbox"), html.Role("switch"), html.Name("enabled")}
	_ = render(t, Switch(attrs[:2]...))
	if attrs[2].AttribName() != "name" {
		t.Fatalf("Switch overwrote caller slice element: got %q, want name", attrs[2].AttribName())
	}

	inAttrs := []mx.Attrib{html.Placeholder("Search"), html.Name("q")}
	_ = render(t, SidebarInput(inAttrs[:1]...))
	if inAttrs[1].AttribName() != "name" {
		t.Fatalf("SidebarInput overwrote caller slice element: got %q, want name", inAttrs[1].AttribName())
	}

	cbAttrs := []mx.Attrib{html.ID("cb"), html.Name("agree")}
	_ = render(t, Checkbox(cbAttrs[:1]...))
	if cbAttrs[1].AttribName() != "name" {
		t.Fatalf("Checkbox overwrote caller slice element: got %q, want name", cbAttrs[1].AttribName())
	}

	rgAttrs := []mx.Attrib{html.ID("rg"), html.Name("choice")}
	_ = render(t, RadioGroupItem("plan", "pro", rgAttrs[:1]...))
	if rgAttrs[1].AttribName() != "name" {
		t.Fatalf("RadioGroupItem overwrote caller slice element: got %q, want name", rgAttrs[1].AttribName())
	}
}
