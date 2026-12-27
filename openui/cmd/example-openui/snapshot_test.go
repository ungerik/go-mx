package main

import (
	"strings"
	"testing"

	"unger.software/go-mx/internal/snapshot"
)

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
