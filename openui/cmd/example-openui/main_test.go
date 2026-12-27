package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"unger.software/go-mx/internal/snapshot"
)

func get(t *testing.T, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	newHandler().ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
	return recorder
}

func TestPages(t *testing.T) {
	for _, rec := range recordings {
		body := get(t, pageURL(rec)).Body.String()
		if !strings.Contains(body, `sse-connect="/stream?answer=`+rec.name+`"`) {
			t.Errorf("the page of %s does not connect to its stream", rec.name)
		}
	}
	for _, target := range []string{"/?answer=unknown", "/stream?answer=unknown", "/other"} {
		if code := get(t, target).Code; code != http.StatusNotFound {
			t.Errorf("%s: status %d", target, code)
		}
	}
}

func TestStream(t *testing.T) {
	defer func(interval time.Duration) { chunkInterval = interval }(chunkInterval)
	chunkInterval = 0
	for _, rec := range recordings {
		body := get(t, "/stream?answer="+rec.name).Body.String()
		if !strings.Contains(body, "event: "+eventUI+"\n") || !strings.HasSuffix(body, "event: "+eventDone+"\ndata:\n\n") && !strings.HasSuffix(body, "event: "+eventDone+"\n\n") {
			t.Errorf("stream of %s:\n%.300s … %s", rec.name, body, body[max(0, len(body)-100):])
		}
		if strings.Contains(body, "mx-error") {
			t.Errorf("stream of %s failed", rec.name)
		}
		faulty := rec.name == "mistakes"
		if got := strings.Contains(body, "unknown-component") && strings.Contains(body, "BarChart: [render-error] series &quot;Visits&quot; has 3 values for 5 labels"); got != faulty {
			t.Errorf("%s reports its mistakes: %v", rec.name, got)
		}
		if !faulty && strings.Contains(body, "Problems to send back") {
			t.Errorf("%s has problems", rec.name)
		}
	}
}

func TestWriteSnapshot(t *testing.T) {
	snap := &snapshot.Options{Dir: t.TempDir(), Command: "openui/cmd/example-openui"}
	if err := writeSnapshot(snap, newHandler()); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"index.html":     `data-chart="pie"`,
		"customers.html": "Acme GmbH",
		"mistakes.html":  "Problems to send back",
	} {
		page := snapshot.ReadPage(t, snap.Dir, file)
		if strings.Contains(page, "sse-connect=") {
			t.Errorf("%s still opens a stream", file)
		}
		if !strings.Contains(page, want) {
			t.Errorf("%s lacks %q", file, want)
		}
	}
}
