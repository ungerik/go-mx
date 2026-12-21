package shadcn

import (
	"strings"
	"testing"
)

func TestToaster(t *testing.T) {
	out := render(t, Toaster())
	for _, want := range []string{
		`data-slot="toaster"`,
		"fixed",
		"z-[100]",
		"pointer-events-none",
		"bg-popover",
		"rounded-2xl",
		"window.toast",
		"<script>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestToastDeclarativeComposition(t *testing.T) {
	out := render(t, ToastViewport(
		Toast(
			ToastContent(
				ToastIcon(ToastSuccess),
				ToastTitle("Saved"),
				ToastDescription("Your profile was updated."),
				ToastAction("Undo"),
				ToastClose(),
			),
		),
	))
	for _, want := range []string{
		`data-slot="toast-viewport"`,
		`data-slot="toast"`,
		`role="status"`,
		"rounded-2xl",
		`data-slot="toast-content"`,
		`data-slot="toast-icon"`,
		"lucide-circle-check",
		`data-slot="toast-title"`,
		">Saved<",
		`data-slot="toast-description"`,
		">Your profile was updated.<",
		`data-slot="toast-action"`,
		">Undo<",
		`data-slot="toast-close"`,
		"lucide-x",
		"this.closest('[data-slot=toast]')?.remove()",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	for _, k := range []ToastKind{ToastSuccess, ToastInfo, ToastWarning, ToastError, ToastLoading} {
		if icon := render(t, ToastIcon(k)); !strings.Contains(icon, "<svg") {
			t.Errorf("ToastIcon(%q) missing svg: %s", k, icon)
		}
	}
}
