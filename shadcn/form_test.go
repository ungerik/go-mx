package shadcn

import (
	"strings"
	"testing"

	"unger.software/go-mx/html"
)

func TestForm(t *testing.T) {
	// Form is just the tagged native <form>; the field layout lives in the
	// Field system (see field_test.go).
	out := render(t, Form(html.Attrib("method", "post"),
		Field("", FieldLabelFor("u", "Username"), InputID("u")),
	))
	for _, want := range []string{"<form ", `data-slot="form"`, `method="post"`, `data-slot="field"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestNativeFormBehaviorInChrome(t *testing.T) {
	body := html.FormID("form",
		Select(html.Name("s"), SelectOption("a", "A"), SelectOption("b", "B")),
		Slider(0, 10, 1, []float64{3}, "volume", html.Name("range")),
		Checkbox(html.Name("check")), Switch(html.Name("switch"), html.Checked),
		RadioGroup("radio", RadioGroupItem("radio", "a", html.Checked), RadioGroupItem("radio", "b")),
		Combobox(ComboboxOptions{Name: "account", Options: accounts, Selected: "1200"}))
	got := runInChrome(t, body, interactionHelpers+`
const f = by('form'),
  fields = f.elements,
  data = () => new URLSearchParams(new FormData(f)).toString();
out.initial = data();
fields.s.value = 'b';
fields.range.value = '8';
fields.check.click();
fields.switch.click();
fields.radio[1].click();
out.changed = data();
for (const el of f.querySelectorAll('[name]')) el.disabled = true;
out.disabled = data();
for (const el of f.querySelectorAll('[name]')) el.disabled = false;
f.reset();
await wait(30);
out.reset = data() === out.initial;
const t = f.querySelector('[data-slot=combobox-trigger]'),
  panel = f.querySelector('[data-slot=combobox-content]');
const composing = (el, k) =>
  el.dispatchEvent(
    new KeyboardEvent('keydown', { key: k, isComposing: true, bubbles: true, cancelable: true }),
  );
composing(t, 'a');
out.ime = !panel.matches(':popover-open');
key('ArrowDown', t);
await wait(30);
const q = panel.querySelector('input');
q.value = 'Rent';
q.dispatchEvent(new Event('input', { bubbles: true }));
composing(q, 'Enter');
out.uncommitted = panel.matches(':popover-open') && new FormData(f).get('account') === '1200';
`, nil)
	checkRecorded(t, got, map[string]any{"initial": "s=a&range=3&switch=on&radio=a&account=1200", "changed": "s=b&range=8&check=on&radio=b&account=1200", "disabled": "", "reset": true, "ime": true, "uncommitted": true})
}
