package shadcn

import (
	"testing"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

func TestDialogLabelsInChrome(t *testing.T) {
	header := DialogHeader(DialogTitle("Title"), DialogDescription("Description"))
	body := html.Div(DialogContent("one", header, DialogTitle("Second")), DialogContent("two", header),
		DialogContent("outer", DialogContent("inner", DialogTitle("Nested"))),
		DialogContent("constant", DialogTitle(mx.ConstAttrib("id=custom-title"), "Title")),
		SheetContent("sheet", "", SheetHeader(SheetTitle(html.ID("custom"), "Title"))),
		AlertDialogContent("alert", html.Attrib("aria-label", "Alert"), html.Attrib("aria-describedby", "custom"), AlertDialogTitle("Title"), AlertDialogDescription("Body")),
		DrawerContent("drawer", DrawerTitle("Title")))
	got := runInChrome(t, body, interactionHelpers+`
const label = (id) => by(id).getAttribute('aria-labelledby');
out.refs = ['one', 'two', 'inner', 'drawer'].every(
  (id) => label(id) === id + '-title' && by(id).contains(by(label(id))),
);
out.unique = document.querySelectorAll('#one-title').length;
out.desc = by('two').getAttribute('aria-describedby');
out.outer = !label('outer');
out.custom = label('sheet');
out.constant = label('constant');
out.explicit = !label('alert') && by('alert').getAttribute('aria-describedby') === 'custom';
`, nil)
	checkRecorded(t, got, map[string]any{"refs": true, "unique": float64(1), "desc": "two-description", "outer": true, "custom": "custom", "constant": "custom-title", "explicit": true})
}
