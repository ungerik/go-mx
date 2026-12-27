package openui

import (
	"strings"
	"testing"
)

// TestRadialChartShowsPercentages: 50 is half a ring, not a full one for being
// the largest value.
func TestRadialChartShowsPercentages(t *testing.T) {
	for args, half := range map[string]bool{
		`[Slice("a", 50)]`:      true,
		`[Slice("a", 50)], 50`:  false,
		`[Slice("a", 10)], 20`:  true,
		`[Slice("a", 500)]`:     false,
		`[Slice("a", 50)], 200`: false,
	} {
		comp, problems := Display().Render(t.Context(), "root = Stack([RadialChart("+args+")])")
		if len(problems) > 0 {
			t.Errorf("RadialChart(%s) has problems %+v", args, problems)
		}
		// The arc of half a ring ends below the center, at x = 150.
		if got := markup(t, comp); strings.Contains(got, " 0 0 1 150,") != half {
			t.Errorf("RadialChart(%s): want half a ring %v: %s", args, half, got)
		}
	}
}

func TestDisplayKeepsTextReadable(t *testing.T) {
	comp, _ := Display().Render(t.Context(), `root = Stack([TextContent("if x {\n\treturn\n}"), Table([Col("Why"), Col("Net", "number")], [["a sentence of some length", 1], ["16 Jul 1969", 2]])])`)
	got := markup(t, comp)
	for want, count := range map[string]int{
		"whitespace-pre-wrap": 1, // keeps the indentation of code
		"{\n\treturn":         1,
		"whitespace-normal":   1, // the sentence wraps
		"whitespace-nowrap":   5, // the heads, the date and the numbers do not
	} {
		if n := strings.Count(got, want); n != count {
			t.Errorf("%q occurs %d times, want %d: %s", want, n, count, got)
		}
	}
}

// TestMissingChartValueIsAGap: null keeps its label and is not drawn as 0.
func TestMissingChartValueIsAGap(t *testing.T) {
	for _, chart := range []string{"BarChart", "LineChart", "AreaChart", "RadarChart"} {
		comp, problems := Display().Render(t.Context(), `root = Stack([`+chart+`(["Mon", "Tue", "Wed", "Thu"], [Series("Temperature", [21, null, 23, 24])])])`)
		if len(problems) > 0 {
			t.Errorf("%s has problems %+v", chart, problems)
			continue
		}
		got := markup(t, comp)
		if !strings.Contains(got, ">Tue<") || strings.Contains(got, "NaN") {
			t.Errorf("%s: want the label of the missing value and no NaN: %s", chart, got)
		}
		// The data table for screen readers has an empty cell for it.
		if strings.Contains(got, "<td>0</td>") || !strings.Contains(got, "<td></td>") {
			t.Errorf("%s: want an empty cell, not 0: %s", chart, got)
		}
	}
}

// TestTableTurnsIntoListsWhereItIsTooNarrow checks which forms of a table are
// in the markup and from which width of its container on the table is shown.
func TestTableTurnsIntoListsWhereItIsTooNarrow(t *testing.T) {
	for _, test := range []struct{ name, columns, row, wantTable, wantList string }{
		{"one column stays a table", `[Col("A")]`, `["x"]`, "", ""},
		{"two columns", `[Col("A"), Col("B")]`, `["x", 1]`, "@max-[12rem]:hidden", "@min-[12rem]:hidden"},
		{"no rows", `[Col("A"), Col("B"), Col("C")]`, ``, "", ""},
		{"short cells", `[Col("A"), Col("B"), Col("C")]`, `["x", "y", "z"]`, "@max-[12rem]:hidden", "@min-[12rem]:hidden"},
		{"long text wraps", `[Col("A"), Col("B"), Col("C")]`, `["x", "a sentence that is much longer than a cell", "z"]`, "@max-[12rem]:hidden", "@min-[12rem]:hidden"},
		{"a long word does not", `[Col("A"), Col("B"), Col("C")]`, `["x", "https://example.com/a/long/path/to/a/page", "z"]`, "@max-sm:hidden", "@sm:hidden"},
		{"many columns", `[Col("A"), Col("B"), Col("C"), Col("D"), Col("E"), Col("F"), Col("G"), Col("H")]`, `["x", ` + strings.Repeat(`"WWWWWWWWWWWWWWWW", `, 3) + strings.Repeat(`"nnnnnnnnnnnnnnnn", `, 3) + `"z"]`, "@max-6xl:hidden", "@6xl:hidden"},
		{"Chinese characters are wide", `[Col("A"), Col("B"), Col("C")]`, `["x", "国国国国国国国国国国国国国国国国", "z"]`, "@max-xs:hidden", "@xs:hidden"},
		{"Korean and emoji", `[Col("A"), Col("B"), Col("C")]`, `["x", "서울특별시강남구역삼동", "⭐⭐⭐⭐⭐"]`, "@max-xs:hidden", "@xs:hidden"},
		{"Chinese text wraps anywhere", `[Col("A"), Col("B"), Col("C")]`, `["x", "` + strings.Repeat("国", 40) + `", "z"]`, "@max-[12rem]:hidden", "@min-[12rem]:hidden"},
		{"wider than every step", `[Col("A"), Col("B"), Col("C")]`, `["x", "` + strings.Repeat("w", 200) + `", "z"]`, "@max-7xl:hidden", "@7xl:hidden"},
	} {
		comp, problems := Display().Render(t.Context(), `root = Stack([Table(`+test.columns+`, [`+test.row+`])])`)
		if len(problems) > 0 {
			t.Errorf("%s: problems %+v", test.name, problems)
		}
		got := markup(t, comp)
		if test.wantTable == "" {
			if strings.Contains(got, "<ul") || !strings.Contains(got, `data-slot="narrow-table"`) {
				t.Errorf("%s: want only a table: %s", test.name, got)
			}
			continue
		}
		for _, want := range []string{
			`-table" class="@container w-full"`, `<div class="` + test.wantTable + `">`, " " + test.wantList + `">`,
			`>A</dt>`, `>x</dd>`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %s in %s", test.name, want, got)
			}
		}
	}
}

// TestStackMakesRoomForTables: a table has no width of its own, so what holds one
// takes the whole width of a column, and a row of them wraps.
func TestStackMakesRoomForTables(t *testing.T) {
	for args, want := range map[string]string{
		`"column", "m", "start"`: "*:has-data-[slot=wide-table]:w-full",
		`"row"`:                  "has-data-[slot=narrow-table]:flex-wrap has-data-[slot=wide-table]:flex-wrap",
	} {
		comp, _ := Display().Render(t.Context(), `root = Stack([Card([Table([Col("A"), Col("B"), Col("C")], [[1, 2, 3]])])], `+args+`)`)
		if got := markup(t, comp); !strings.Contains(got, want) || !strings.Contains(got, `data-slot="wide-table"`) {
			t.Errorf("Stack(…, %s): missing %s in %s", args, want, got)
		}
	}
}
