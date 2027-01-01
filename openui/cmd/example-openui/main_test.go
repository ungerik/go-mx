package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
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
		if strings.Contains(body, "event: mx-error") {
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

// A click on a button of the streamed interface shows the message for the model.
func TestClick(t *testing.T) {
	defer func(interval time.Duration) { chunkInterval = interval }(chunkInterval)
	chunkInterval = 0
	body := get(t, "/stream?answer=lunch").Body.String()
	last := body[strings.LastIndex(body, "event: "+eventUI+"\n"):]
	path := regexp.MustCompile(`data-mx-openui="([^"]*)"`).FindStringSubmatch(last)
	action := regexp.MustCompile(`data-mx-openui-action="([^"]*)"[^>]*>Other places<`).FindStringSubmatch(last)
	if path == nil || action == nil {
		t.Fatalf("no working button in %s", last)
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path[1], strings.NewReader(url.Values{"action": {action[1]}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()
	newHandler().ServeHTTP(recorder, r)
	if got := recorder.Body.String(); !strings.Contains(got, "Show me other places for 8 guests") {
		t.Errorf("status %d: %s", recorder.Code, got)
	}
}
