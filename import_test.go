package mx_test

import (
	"encoding/json"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestImportInvariant enforces the four-layer architecture from the
// ReflectFormHandler design (D1): mx must not import html, hx, or
// shadcn. html must not import hx or shadcn. hx must not import
// shadcn.
//
// logview sits above all four — it composes html, hx and shadcn — so
// nothing below it may import it back. shadcn/magicui is an add-on built
// on shadcn, so shadcn must not import it.
//
// Catching a violation here is cheap; catching it after a release
// requires renaming and re-exporting types. The test uses `go list
// -json` so the dependency graph comes from the toolchain instead of
// hand-rolled AST walking.
func TestImportInvariant(t *testing.T) {
	t.Parallel()

	cases := []struct {
		pkg       string
		forbidden []string
	}{
		{
			pkg: "unger.software/go-mx",
			forbidden: []string{
				"unger.software/go-mx/html",
				"unger.software/go-mx/hx",
				"unger.software/go-mx/shadcn",
				"unger.software/go-mx/logview",
			},
		},
		{
			pkg: "unger.software/go-mx/html",
			forbidden: []string{
				"unger.software/go-mx/hx",
				"unger.software/go-mx/shadcn",
				"unger.software/go-mx/logview",
			},
		},
		{
			pkg: "unger.software/go-mx/hx",
			forbidden: []string{
				"unger.software/go-mx/shadcn",
				"unger.software/go-mx/logview",
			},
		},
		{
			pkg: "unger.software/go-mx/shadcn",
			forbidden: []string{
				"unger.software/go-mx/logview",
				"unger.software/go-mx/shadcn/magicui",
			},
		},
		{
			pkg:       "unger.software/go-mx/highlight",
			forbidden: []string{"unger.software/go-mx/logview"},
		},
	}

	for _, c := range cases {
		t.Run(c.pkg, func(t *testing.T) {
			imps := packageImports(t, c.pkg)
			for _, f := range c.forbidden {
				if slices.Contains(imps, f) {
					t.Errorf("%s must not import %s — direct import found", c.pkg, f)
				}
			}
		})
	}
}

// packageImports returns the (non-test) direct imports of pkg as
// reported by `go list -json`.
func packageImports(t *testing.T, pkg string) []string {
	t.Helper()
	out, err := exec.Command("go", "list", "-json", pkg).Output()
	if err != nil {
		var stderr string
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = string(ee.Stderr)
		}
		t.Fatalf("go list -json %s: %v\n%s", pkg, err, stderr)
	}
	var info struct {
		ImportPath string
		Imports    []string
	}
	dec := json.NewDecoder(strings.NewReader(string(out)))
	if err := dec.Decode(&info); err != nil {
		t.Fatalf("decode go list output: %v", err)
	}
	return info.Imports
}
