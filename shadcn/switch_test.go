package shadcn

import (
	"strings"
	"testing"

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
