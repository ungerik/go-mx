package openui

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLabels(t *testing.T) {
	ctx := ContextWithLabels(t.Context(), Labels{
		Choose:     "Wählen",
		Validation: func(message string) string { return "Pflichtfeld" },
	})
	h := newTestHandler(t, Interactive())
	page := h.open(t, `root = Form("f", go, [Select("s", [SelectItem("a", "A")], null, {required: true})])
go = Button("Go")`)
	r := request(t, click(t, page, "go")).WithContext(ctx)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if got := w.Body.String(); !strings.Contains(got, "Wählen") || !strings.Contains(got, "Pflichtfeld") || !strings.Contains(got, englishLabels.Failed) {
		t.Errorf("response %s", got)
	}
}
