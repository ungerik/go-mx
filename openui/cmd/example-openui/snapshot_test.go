package main

import (
	"strings"
	"testing"

	"unger.software/go-mx/internal/snapshot"
)

func TestWriteSnapshot(t *testing.T) {
	snap := &snapshot.Options{Dir: t.TempDir(), Command: "openui/cmd/example-openui"}
	err := writeSnapshot(snap, newHandler())
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"index.html":     `data-chart="pie"`,
		"customers.html": "Acme GmbH",
		"lunch.html":     "About €200 in total",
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
