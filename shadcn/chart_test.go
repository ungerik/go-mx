package shadcn

import (
	"context"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"unger.software/go-mx"
)

// chartSample is upstream's example data: desktop and mobile visitors per
// month.
var chartSample = ChartData{
	Categories: []string{"January", "February", "March"},
	Series: []ChartSeries{
		{Key: "desktop", Label: "Desktop", Values: []float64{186, 305, 237}},
		{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120}},
	},
}

func TestChartBar(t *testing.T) {
	out := render(t, Chart(ChartBar, chartSample, ChartOptions{Label: "Visitors"}))
	for _, want := range []string{
		`data-slot="chart"`,
		`data-chart="bar"`,
		// The series colors default to the theme's chart variables.
		`style="--color-desktop: var(--chart-1); --color-mobile: var(--chart-2);"`,
		`fill="var(--color-desktop)"`,
		`<title>February: Desktop 305</title>`,
		`<title>March: Mobile 120</title>`,
		`aria-hidden="true"`,
		// The axes: categories and round value ticks from 0 to 350.
		`>January</text>`,
		`>350</text>`,
		// The data table read instead of the SVG.
		`<table class="sr-only"><caption>Visitors</caption>`,
		`<th scope="col">Desktop</th>`,
		`<th scope="row">February</th><td>305</td><td>200</td>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
	if c := strings.Count(out, "<rect "); c != 6 {
		t.Errorf("want a bar per series and category, got %d", c)
	}
}

func TestChartOptions(t *testing.T) {
	out := render(t, Chart(ChartBar, chartSample, ChartOptions{
		HideGrid: true, HideYAxis: true, Legend: true, Stacked: true,
		FormatCategory: func(c string) string { return c[:3] },
		FormatValue:    func(v float64) string { return "≈" + strconv.FormatFloat(v, 'f', -1, 64) },
	}))
	if strings.Contains(out, "<line ") {
		t.Errorf("HideGrid draws no grid lines: %s", out)
	}
	if !strings.Contains(out, `>Jan</text>`) || strings.Contains(out, `>January</text>`) {
		t.Errorf("FormatCategory shortens the axis labels: %s", out)
	}
	// The tooltips and the table keep the full category.
	if !strings.Contains(out, `<title>January: Desktop ≈186</title>`) {
		t.Errorf("tooltips use the full category and FormatValue: %s", out)
	}
	if !strings.Contains(out, `data-slot="chart-legend"`) || !strings.Contains(out, `background-color: var(--color-mobile)`) {
		t.Errorf("Legend shows the series with their colors: %s", out)
	}
	// Stacked bars round only the top segment.
	if c := strings.Count(out, ` rx="`); c != 3 {
		t.Errorf("want the 3 top segments rounded, got %d", c)
	}
}

func TestChartLineAndArea(t *testing.T) {
	line := render(t, Chart(ChartLine, chartSample, ChartOptions{Curve: ChartCurveMonotone, Dots: true}))
	if !strings.Contains(line, ` C`) || !strings.Contains(line, `fill="none"`) {
		t.Errorf("a monotone line is a cubic path: %s", line)
	}
	if c := strings.Count(line, `r="4"`); c != 6 {
		t.Errorf("Dots draws a dot per point, got %d", c)
	}
	// Without Dots each point still carries its tooltip on a transparent
	// target.
	plain := render(t, Chart(ChartLine, chartSample, ChartOptions{}))
	if c := strings.Count(plain, `fill="transparent"`); c != 6 || !strings.Contains(plain, `<title>January: Mobile 80</title>`) {
		t.Errorf("tooltip targets: %s", plain)
	}
	area := render(t, Chart(ChartArea, chartSample, ChartOptions{Stacked: true, Curve: ChartCurveStep}))
	if c := strings.Count(area, `fill-opacity="0.4"`); c != 2 {
		t.Errorf("want an area per series, got %d", c)
	}
	if !strings.Contains(area, " H") || !strings.Contains(area, " Z") {
		t.Errorf("a step area is a closed path of steps: %s", area)
	}
	// Stacked, the largest stack (505) sets the range.
	if !strings.Contains(area, `>600</text>`) {
		t.Errorf("a stacked area reaches the largest sum: %s", area)
	}
}

func TestChartInvalidData(t *testing.T) {
	for name, data := range map[string]ChartData{
		"value count": {Categories: []string{"a", "b"}, Series: []ChartSeries{{Values: []float64{1}}}},
		"infinite":    {Categories: []string{"a"}, Series: []ChartSeries{{Values: []float64{math.Inf(1)}}}},
		"-infinite":   {Categories: []string{"a"}, Series: []ChartSeries{{Values: []float64{math.Inf(-1)}}}},
		// A color ending its declaration would add declarations of its own
		// to the style attribute.
		"series color":   {Categories: []string{"a"}, Series: []ChartSeries{{Color: "red; background: blue", Values: []float64{1}}}},
		"category color": {Categories: []string{"a"}, Series: []ChartSeries{{Values: []float64{1}}}, CategoryColors: []string{"}"}},
		// One that opens a function swallows the declarations after it.
		"unbalanced color": {Categories: []string{"a"}, Series: []ChartSeries{{Color: "rgb(1 2 3", Values: []float64{1}}, {Values: []float64{1}}}},
		// Values whose sums, scale or coordinates a float64 cannot hold.
		"huge": {Categories: []string{"a"}, Series: []ChartSeries{{Values: []float64{1e308}}}},
		"tiny": {Categories: []string{"a"}, Series: []ChartSeries{{Values: []float64{1e-320}}}},
	} {
		var b strings.Builder
		if err := Chart(ChartBar, data, ChartOptions{}).Render(context.Background(), mx.NewCheckedWriter(&b)); err == nil {
			t.Errorf("%s: want a render error", name)
		}
	}
	// A radar chart's maximum too small for a tick step fails the render
	// like a bar chart's, rather than panicking on an empty tick list.
	radar := ChartData{Categories: []string{"a", "b", "c"}, Series: []ChartSeries{{Values: []float64{1e-320, 0, 0}}}}
	if err := Chart(ChartRadar, radar, ChartOptions{}).Render(context.Background(), mx.NewCheckedWriter(&strings.Builder{})); err == nil {
		t.Error("tiny radar: want a render error")
	}
	// A key is an id, which panics when invalid, as other ids do (see
	// PanicOnInvalidID).
	func() {
		defer func() {
			if recover() == nil {
				t.Error("an invalid key must panic")
			}
		}()
		Chart(ChartBar, ChartData{Categories: []string{"a"}, Series: []ChartSeries{{Key: "a b", Values: []float64{1}}}}, ChartOptions{})
	}()
	// A key left empty and a missing label and color get defaults.
	out := render(t, Chart(ChartBar, ChartData{Categories: []string{"a"}, Series: []ChartSeries{{Values: []float64{-3}}}}, ChartOptions{}))
	if !strings.Contains(out, `--color-series-1: var(--chart-1)`) || !strings.Contains(out, `<title>a: series-1 -3</title>`) {
		t.Errorf("defaults: %s", out)
	}
}

// Stacked bars stack positive and negative values apart, as Recharts'
// diverging stacks do: a negative segment hangs from the zero line and the
// next positive one sits on the positive stack, not on the net sum.
func TestChartStackedMixedSigns(t *testing.T) {
	out := render(t, Chart(ChartBar, ChartData{Categories: []string{"A"}, Series: []ChartSeries{
		{Key: "a", Values: []float64{20}},
		{Key: "b", Values: []float64{-10}},
		{Key: "c", Values: []float64{5}},
	}}, ChartOptions{Stacked: true}))
	if !strings.Contains(out, `>-10</text>`) || !strings.Contains(out, `>25</text>`) {
		t.Errorf("the axis spans the negative stack and the positive one: %s", out)
	}
	type span struct{ top, bottom float64 }
	var bars []span
	for _, m := range regexp.MustCompile(`<rect [^>]*y="([0-9.]+)"[^>]*height="([0-9.]+)"`).FindAllStringSubmatch(out, -1) {
		y, _ := strconv.ParseFloat(m[1], 64)
		h, _ := strconv.ParseFloat(m[2], 64)
		bars = append(bars, span{y, y + h})
	}
	if len(bars) != 3 {
		t.Fatalf("want 3 bars, got %d: %s", len(bars), out)
	}
	a, b, c := bars[0], bars[1], bars[2]
	if math.Abs(b.top-a.bottom) > 0.01 {
		t.Errorf("the negative segment must start at the zero line %v, starts at %v", a.bottom, b.top)
	}
	if math.Abs(c.bottom-a.top) > 0.01 {
		t.Errorf("the second positive segment must sit on the first at %v, sits at %v", a.top, c.bottom)
	}
}

func TestChartTicks(t *testing.T) {
	for _, tt := range []struct {
		lo, hi float64
		want   []float64
	}{
		{0, 305, []float64{0, 50, 100, 150, 200, 250, 300, 350}},
		{0, 1, []float64{0, 0.2, 0.4, 0.6, 0.8, 1}},
		{-30, 80, []float64{-40, -20, 0, 20, 40, 60, 80}},
		{0, 0, []float64{0, 0.2, 0.4, 0.6, 0.8, 1}},
	} {
		if got := chartTicks(tt.lo, tt.hi, 5); !slices.Equal(got, tt.want) {
			t.Errorf("chartTicks(%v, %v) = %v, want %v", tt.lo, tt.hi, got, tt.want)
		}
	}
}

// A stack rounds the bar that ends it on each side of zero, not the last
// series: a zero-height bar of the last series leaves the corners to the
// bar below it, and a negative stack rounds its own end.
func TestChartStackedRounding(t *testing.T) {
	out := render(t, Chart(ChartBar, ChartData{Categories: []string{"A", "B"}, Series: []ChartSeries{
		{Key: "a", Values: []float64{5, 5}},
		{Key: "b", Values: []float64{-2, 3}},
		{Key: "c", Values: []float64{0, 3}},
	}}, ChartOptions{Stacked: true}))
	var rounded []string
	for _, m := range regexp.MustCompile(`<rect [^>]*>\s*<title>([^<]*)</title>`).FindAllStringSubmatch(out, -1) {
		if strings.Contains(m[0], ` rx="`) {
			rounded = append(rounded, m[1])
		}
	}
	want := []string{"A: a 5", "A: b -2", "B: c 3"}
	if strings.Join(rounded, ",") != strings.Join(want, ",") {
		t.Errorf("rounded %q, want %q: %s", rounded, want, out)
	}
}

func TestChartTangentIsMonotone(t *testing.T) {
	points := [][2]float64{{0, 0}, {1, 10}, {2, 10}, {3, 0}}
	if got := chartTangent(points, 1); got != 0 {
		t.Errorf("a flat neighbor gives a zero tangent, got %v", got)
	}
	if got := chartTangent([][2]float64{{0, 0}, {1, 1}, {2, 3}}, 1); got <= 1 || got >= 2 {
		t.Errorf("the tangent lies between the neighboring slopes, got %v", got)
	}
}

// browsers is upstream's pie data: visitors per browser, one series.
var browsers = ChartData{
	Categories: []string{"Chrome", "Safari", "Firefox"},
	Series:     []ChartSeries{{Key: "visitors", Label: "Visitors", Values: []float64{275, 200, 0}}},
}

func TestChartPolar(t *testing.T) {
	pie := render(t, Chart(ChartPie, browsers, ChartOptions{Legend: true}))
	// A slice per category with a value, colored per category.
	if c := strings.Count(pie, "<path "); c != 2 {
		t.Errorf("want 2 slices, got %d: %s", c, pie)
	}
	for _, want := range []string{`fill="var(--chart-1)"`, `fill="var(--chart-2)"`, `<title>Safari: 200</title>`, `data-chart="pie"`,
		`background-color: var(--chart-3)`, ">Firefox</div>"} {
		if !strings.Contains(pie, want) {
			t.Errorf("pie lacks %s: %s", want, pie)
		}
	}
	donut := render(t, Chart(ChartPie, ChartData{Categories: []string{"a"}, Series: []ChartSeries{{Values: []float64{1}}}, CategoryColors: []string{"red"}}, ChartOptions{Donut: 0.6}))
	if !strings.Contains(donut, `fill="red"`) || strings.Count(donut, " A") != 2 {
		t.Errorf("a donut slice has an outer and an inner arc: %s", donut)
	}
	radial := render(t, Chart(ChartRadial, browsers, ChartOptions{}))
	if c := strings.Count(radial, "<circle "); c != 3 {
		t.Errorf("want a track per category, got %d: %s", c, radial)
	}
	if !strings.Contains(radial, `stroke-linecap="round"`) || !strings.Contains(radial, `<title>Chrome: 275</title>`) {
		t.Errorf("radial: %s", radial)
	}
	// 50 of 100 ends at the bottom of the ring, 50 as the largest value next
	// to its start at the top.
	half := ChartData{Categories: []string{"a"}, Series: []ChartSeries{{Values: []float64{50}}}}
	for _, tt := range []struct {
		max  float64
		half bool
	}{{0, false}, {100, true}, {20, false}} {
		got := render(t, Chart(ChartRadial, half, ChartOptions{RadialMax: tt.max}))
		if strings.Contains(got, " 0 0 1 150,") != tt.half {
			t.Errorf("RadialMax %v: want half a ring %v: %s", tt.max, tt.half, got)
		}
	}
	radar := render(t, Chart(ChartRadar, chartSample, ChartOptions{Dots: true}))
	if c := strings.Count(radar, "<polygon "); c < 3 {
		t.Errorf("want grid and series polygons, got %d: %s", c, radar)
	}
	for _, want := range []string{`>January</text>`, `fill-opacity="0.6"`, `<title>March: Mobile 120</title>`, `r="4"`} {
		if !strings.Contains(radar, want) {
			t.Errorf("radar lacks %s: %s", want, radar)
		}
	}
}

// The styled tooltip replaces the native ones with a card per category that
// shows on hover with CSS alone.
func TestChartTooltip(t *testing.T) {
	out := render(t, Chart(ChartBar, chartSample, ChartOptions{Tooltip: true}))
	if strings.Contains(out, "<title>") {
		t.Errorf("no native tooltips with the styled one: %s", out)
	}
	if c := strings.Count(out, `class="group/chart-band"`); c != 3 {
		t.Errorf("want a band per category, got %d", c)
	}
	for _, want := range []string{"group-hover/chart-band:opacity-100", `>February</text>`, `>305</text>`, `>Mobile</text>`} {
		if !strings.Contains(out, want) {
			t.Errorf("tooltip lacks %s: %s", want, out)
		}
	}
	if line := render(t, Chart(ChartLine, chartSample, ChartOptions{Tooltip: true})); !strings.Contains(line, `class="stroke-border" stroke="currentColor"`) {
		t.Errorf("a line chart's tooltip has a cursor line: %s", line)
	}
}

// oneSeries returns the data of one series with a value per letter-named category.
func oneSeries(values ...float64) ChartData {
	data := ChartData{Series: []ChartSeries{{Key: "t", Label: "T", Values: values}}}
	for i := range values {
		data.Categories = append(data.Categories, string(rune('A'+i)))
	}
	return data
}

// chartPaths returns the path data of the paths with the attribute attr.
func chartPaths(out, attr string) []string {
	var paths []string
	for _, m := range regexp.MustCompile(`<path d="([^"]*)"[^>]*>`).FindAllStringSubmatch(out, -1) {
		if strings.Contains(m[0], attr) {
			paths = append(paths, m[1])
		}
	}
	return paths
}

// No kind of chart may let the NaN of a missing value reach its markup, call
// FormatValue with it, or fail, wherever the missing values are.
func TestChartMissingValuesAllKinds(t *testing.T) {
	nan := math.NaN()
	for name, values := range map[string][][]float64{
		"start":        {{nan, 2, 3, 4}, {1, 2, 3, 4}},
		"end":          {{1, 2, 3, nan}, {1, 2, 3, 4}},
		"two in a row": {{1, nan, nan, 4}, {1, 2, 3, 4}},
		"lone value":   {{nan, 2, nan, 4}, {-1, nan, -3, nan}},
		"series":       {{nan, nan, nan, nan}, {1, 2, 3, 4}},
		"category":     {{1, nan, 3, 4}, {1, nan, 3, 4}},
		"everything":   {{nan, nan, nan, nan}, {nan, nan, nan, nan}},
		"one category": {{nan}, {1}},
		"no category":  {{}, {}},
	} {
		data := oneSeries(values[0]...)
		data.Series = append(data.Series, ChartSeries{Key: "u", Label: "U", Values: values[1]})
		for _, kind := range ChartBar.Enums() {
			for _, curve := range ChartCurveLinear.Enums() {
				for flags := range 8 {
					out := render(t, Chart(kind, data, ChartOptions{
						Curve: curve, Stacked: flags&1 != 0, Dots: flags&2 != 0, Tooltip: flags&4 != 0, Legend: true,
						FormatValue: func(v float64) string {
							if math.IsNaN(v) {
								t.Errorf("%s %s: FormatValue called with NaN", name, kind)
							}
							return strconv.FormatFloat(v, 'f', -1, 64)
						},
					}))
					if strings.Contains(out, "NaN") {
						t.Fatalf("%s %s %s: NaN in %s", name, kind, curve, out)
					}
					if strings.Contains(out, `d=""`) {
						t.Errorf("%s %s %s: empty path in %s", name, kind, curve, out)
					}
				}
			}
		}
	}
}

func TestChartMissingLineAndArea(t *testing.T) {
	nan := math.NaN()
	// HideYAxis fixes the plot area: x from 12 to 468 and y from 240 for 0
	// to 12 for the top tick 4.
	opts := ChartOptions{HideYAxis: true}
	line := render(t, Chart(ChartLine, oneSeries(4, 2, nan, 2, 4), opts))
	if got, want := chartPaths(line, `fill="none"`), []string{"M12,12 L126,126 M354,126 L468,12"}; !slices.Equal(got, want) {
		t.Errorf("a line is interrupted: got %q, want %q", got, want)
	}
	// The category keeps its place on the axis, without a point.
	if !strings.Contains(line, `<text x="240" y="260">C</text>`) || strings.Contains(line, "<title>C:") {
		t.Errorf("the category of a missing value stays on the axis: %s", line)
	}
	if c := strings.Count(line, "<circle "); c != 4 {
		t.Errorf("want a tooltip target per value, got %d", c)
	}
	area := render(t, Chart(ChartArea, oneSeries(4, 2, nan, 2, 4), opts))
	if got, want := chartPaths(area, "fill-opacity"), []string{"M12,12 L126,126 L126,240 L12,240 Z M354,126 L468,12 L468,240 L354,240 Z"}; !slices.Equal(got, want) {
		t.Errorf("an area is interrupted: got %q, want %q", got, want)
	}
	// Missing values at both ends, two in a row.
	ends := render(t, Chart(ChartLine, oneSeries(nan, nan, 4, 2, nan), opts))
	if got, want := chartPaths(ends, `fill="none"`), []string{"M240,12 L354,126"}; !slices.Equal(got, want) {
		t.Errorf("missing values at the ends: got %q, want %q", got, want)
	}
	// A curve sees only the values of its run: the smooth one arrives at the
	// last value with the slope of the segment before it, and the steps end
	// there.
	for curve, want := range map[ChartCurve]string{
		ChartCurveMonotone: "M12,12 C50,50 88,88 126,126",
		ChartCurveStep:     "M12,12 H69 V126 H126",
	} {
		opts.Curve = curve
		got := chartPaths(render(t, Chart(ChartLine, oneSeries(4, 2, nan, nan, nan), opts)), `fill="none"`)
		if !slices.Equal(got, []string{want}) {
			t.Errorf("%s: got %q, want %q", curve, got, want)
		}
	}
}

// A value between two gaps has no line, so it is drawn as a dot of its own,
// unless Dots draws one anyway.
func TestChartMissingLoneValue(t *testing.T) {
	nan := math.NaN()
	data := oneSeries(4, nan, 2, nan, 4)
	for _, kind := range []ChartKind{ChartLine, ChartArea} {
		out := render(t, Chart(kind, data, ChartOptions{}))
		if c := strings.Count(out, `r="3" fill="var(--color-t)"`); c != 3 {
			t.Errorf("%s: want 3 lone dots, got %d: %s", kind, c, out)
		}
		if strings.Contains(out, "<path ") {
			t.Errorf("%s: lone values have no line: %s", kind, out)
		}
		dots := render(t, Chart(kind, data, ChartOptions{Dots: true}))
		if strings.Contains(dots, `r="3"`) || strings.Count(dots, `r="4"`) != 3 {
			t.Errorf("%s: Dots draws the dots: %s", kind, dots)
		}
	}
	// In a radar the first and the last category are neighbors.
	radar := render(t, Chart(ChartRadar, oneSeries(4, nan, 2, nan, 4), ChartOptions{}))
	if c := strings.Count(radar, `r="3"`); c != 1 {
		t.Errorf("radar: want 1 lone dot, got %d: %s", c, radar)
	}
	if got := chartPaths(radar, `fill="none"`); len(got) != 1 || strings.Count(got[0], "L") != 1 {
		t.Errorf("radar: want a line from the last to the first category, got %q", got)
	}
}

func TestChartMissingBar(t *testing.T) {
	nan := math.NaN()
	data := ChartData{Categories: []string{"A", "B"}, Series: []ChartSeries{
		{Key: "a", Values: []float64{1, 1}},
		{Key: "b", Values: []float64{nan, 1}},
		{Key: "c", Values: []float64{1, nan}},
	}}
	grouped := render(t, Chart(ChartBar, data, ChartOptions{}))
	if c := strings.Count(grouped, "<rect "); c != 4 {
		t.Errorf("want a bar per value, got %d: %s", c, grouped)
	}
	// Stacked to 2, the plot area's 228px hold two bars of 114: in A, c sits
	// on a, and in B the missing c leaves the rounding to b.
	stacked := render(t, Chart(ChartBar, data, ChartOptions{Stacked: true}))
	for _, want := range []string{
		`y="12" width="[0-9.]+" height="114" rx="4">\s*<title>A: c 1</title>`,
		`y="126" width="[0-9.]+" height="114">\s*<title>A: a 1</title>`,
		`y="12" width="[0-9.]+" height="114" rx="4">\s*<title>B: b 1</title>`,
	} {
		if !regexp.MustCompile(want).MatchString(stacked) {
			t.Errorf("stacked bars lack %s: %s", want, stacked)
		}
	}
	// A negative bar stacks on the negative ones only, whatever is missing.
	negative := render(t, Chart(ChartBar, ChartData{Categories: []string{"A"}, Series: []ChartSeries{
		{Key: "a", Values: []float64{nan}}, {Key: "b", Values: []float64{-1}}, {Key: "c", Values: []float64{nan}},
	}}, ChartOptions{Stacked: true}))
	if !strings.Contains(negative, `height="228" rx="4"`) {
		t.Errorf("a negative bar between missing ones: %s", negative)
	}
}

// The areas above a missing value continue and close up, and their base meets
// the lines below them along the whole curve.
func TestChartMissingStackedArea(t *testing.T) {
	nan := math.NaN()
	data := ChartData{Categories: []string{"A", "B", "C", "D", "E"}, Series: []ChartSeries{
		{Key: "a", Values: []float64{1, 2, nan, 2, 1}},
		{Key: "b", Values: []float64{1, 1, 1, 1, 1}},
	}}
	out := render(t, Chart(ChartArea, data, ChartOptions{Stacked: true, HideYAxis: true}))
	// The value axis reaches 3, 76px per unit.
	want := []string{
		"M12,164 L126,88 L126,240 L12,240 Z M354,88 L468,164 L468,240 L354,240 Z",
		"M12,88 L126,12 L240,164 L354,12 L468,88 L468,164 L354,88 L240,240 L126,88 L12,164 Z",
	}
	if got := chartPaths(out, "fill-opacity"); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// A run is cut out of the curve through all categories, so the line of a
	// up to the gap is the start of the one with 0 in its place.
	curved := ChartOptions{Stacked: true, HideYAxis: true, Curve: ChartCurveMonotone}
	gap := chartPaths(render(t, Chart(ChartArea, data, curved)), `fill="none"`)
	data.Series[0].Values = []float64{1, 2, 0, 2, 1}
	zero := chartPaths(render(t, Chart(ChartArea, data, curved)), `fill="none"`)
	if first, _, _ := strings.Cut(gap[0], " M"); !strings.HasPrefix(zero[0], first+" C") {
		t.Errorf("the curve before the gap %q must be the start of %q", first, zero[0])
	}
}

func TestChartMissingPolar(t *testing.T) {
	nan := math.NaN()
	data := oneSeries(3, nan, 1, 0)
	pie := render(t, Chart(ChartPie, data, ChartOptions{Legend: true}))
	if c := strings.Count(pie, "<path "); c != 2 || !strings.Contains(pie, ">B</div>") {
		t.Errorf("want 2 slices and B in the legend, got %d slices: %s", c, pie)
	}
	// 0 keeps its empty track, a missing value has none, and the rings after
	// it keep their place.
	radial := render(t, Chart(ChartRadial, data, ChartOptions{}))
	full := render(t, Chart(ChartRadial, oneSeries(3, 2, 1, 0), ChartOptions{}))
	radii := func(out string) (r []string) {
		for _, m := range regexp.MustCompile(`<circle [^>]* r="([0-9.]+)"`).FindAllStringSubmatch(out, -1) {
			r = append(r, m[1])
		}
		return r
	}
	if got, all := radii(radial), radii(full); len(all) != 4 || !slices.Equal(got, slices.Delete(all, 1, 2)) {
		t.Errorf("radial tracks: got %v of %v", got, all)
	}
	// The outline of a radar series opens at the gap and has no fill.
	radar := render(t, Chart(ChartRadar, data, ChartOptions{HideGrid: true}))
	if strings.Contains(radar, "<polygon ") {
		t.Errorf("a radar series with a gap is not closed: %s", radar)
	}
	if got := chartPaths(radar, `fill="none"`); len(got) != 1 || strings.Count(got[0], "L") != 2 {
		t.Errorf("radar: want one line through C, D and A, got %q", got)
	}
}

// The value axis is that of the values that are there, and a chart without
// any gets the one of an empty chart.
func TestChartMissingRange(t *testing.T) {
	nan := math.NaN()
	axis := func(values ...float64) []string {
		var ticks []string
		for _, m := range regexp.MustCompile(`dy="0.32em">([^<]*)</text>`).FindAllStringSubmatch(render(t, Chart(ChartLine, oneSeries(values...), ChartOptions{})), -1) {
			ticks = append(ticks, m[1])
		}
		return ticks
	}
	if got, want := axis(nan, 305, nan, -20), axis(305, -20); len(got) == 0 || !slices.Equal(got, want) {
		t.Errorf("ticks %q, want %q", got, want)
	}
	if got, want := axis(nan, nan), []string{"0", "0.2", "0.4", "0.6", "0.8", "1"}; !slices.Equal(got, want) {
		t.Errorf("ticks without values %q, want %q", got, want)
	}
}

func TestChartMissingTexts(t *testing.T) {
	out := render(t, Chart(ChartLine, oneSeries(4, math.NaN(), 0), ChartOptions{Tooltip: true}))
	if c := strings.Count(out, `tabular-nums">–</text>`); c != 1 {
		t.Errorf("the styled tooltip shows one dash, got %d: %s", c, out)
	}
	if !strings.Contains(out, `<th scope="row">B</th><td></td>`) || !strings.Contains(out, `<th scope="row">C</th><td>0</td>`) {
		t.Errorf("the table has an empty cell for the missing value and 0 for 0: %s", out)
	}
}

// A series without any value draws nothing, and the others show all of theirs.
// A category without any value keeps its label.
func TestChartMissingWholeSeriesAndCategory(t *testing.T) {
	nan := math.NaN()
	shape := regexp.MustCompile(`<(?:path|polygon|rect|circle) [^>]*var\(--color-t\)`)
	group := regexp.MustCompile(`(?s)<g (?:fill|stroke)="var\(--color-t\)"[^>]*>(.*?)</g>`)
	for _, kind := range []ChartKind{ChartBar, ChartLine, ChartArea, ChartRadar} {
		for _, opts := range []ChartOptions{{}, {Stacked: true}, {Dots: true}} {
			data := oneSeries(nan, nan, nan)
			data.Series = append(data.Series, ChartSeries{Key: "u", Values: []float64{1, 2, 3}})
			out := render(t, Chart(kind, data, opts))
			drawn := group.FindStringSubmatch(out)
			if shape.MatchString(out) || drawn != nil && strings.TrimSpace(drawn[1]) != "" {
				t.Errorf("%s %+v: a series without values is drawn: %s", kind, opts, out)
			}
			if c := strings.Count(out, "<title>"); c != 3 {
				t.Errorf("%s: want the 3 values of the other series, got %d", kind, c)
			}
			data = oneSeries(1, nan, 3)
			data.Series = append(data.Series, ChartSeries{Key: "u", Values: []float64{1, nan, 3}})
			out = render(t, Chart(kind, data, opts))
			if c := strings.Count(out, "<title>"); c != 4 || strings.Contains(out, "<title>B:") {
				t.Errorf("%s: want 4 values and none in B, got %d: %s", kind, c, out)
			}
			if !strings.Contains(out, ">B</text>") {
				t.Errorf("%s: B stays on the axis: %s", kind, out)
			}
		}
	}
}

// In a chart of one category no value has a line, so one next to a missing
// value of another series is drawn as a dot.
func TestChartMissingOneCategory(t *testing.T) {
	data := oneSeries(math.NaN())
	data.Series = append(data.Series, ChartSeries{Key: "u", Values: []float64{5}})
	for _, kind := range []ChartKind{ChartLine, ChartArea, ChartRadar} {
		out := render(t, Chart(kind, data, ChartOptions{}))
		if !strings.Contains(out, `r="3" fill="var(--color-u)"`) {
			t.Errorf("%s: the only value is invisible: %s", kind, out)
		}
		if out := render(t, Chart(kind, data, ChartOptions{Dots: true})); strings.Contains(out, `r="3"`) || strings.Count(out, `r="4"`) != 1 {
			t.Errorf("%s: Dots draws the dot: %s", kind, out)
		}
		// Without a missing value nothing is added.
		if out := render(t, Chart(kind, oneSeries(5), ChartOptions{})); strings.Contains(out, `r="3"`) {
			t.Errorf("%s: a chart without gaps has a lone dot: %s", kind, out)
		}
	}
}

// Each point of an open radar line stays on the spoke of its category.
func TestChartMissingRadarSpokes(t *testing.T) {
	nan := math.NaN()
	// Of the 300px square a spoke is 120px long, up, right, down and left.
	for _, tt := range []struct {
		values []float64
		want   string
	}{
		{[]float64{1, nan, 1, 1}, "M150,270 L30,150 L150,30"},
		{[]float64{nan, 1, 1, 1}, "M270,150 L150,270 L30,150"},
		{[]float64{1, 1, 1, nan}, "M150,30 L270,150 L150,270"},
		{[]float64{nan, 0, 0, 1}, "M150,150 L150,150 L30,150"},
	} {
		out := render(t, Chart(ChartRadar, oneSeries(tt.values...), ChartOptions{}))
		if got := chartPaths(out, `fill="none"`); !slices.Equal(got, []string{tt.want}) {
			t.Errorf("%v: got %q, want %q", tt.values, got, tt.want)
		}
	}
	// A run of zeros has no length, so its round caps make it visible.
	zeros := render(t, Chart(ChartRadar, oneSeries(nan, 0, 0, nan), ChartOptions{}))
	if got := chartPaths(zeros, `stroke-linecap="round"`); !slices.Equal(got, []string{"M150,150 L150,150"}) {
		t.Errorf("zeros next to a gap: got %q", got)
	}
}

// The base of a curved area follows the line below it also where its own run
// ends, so there is neither a sliver between them nor an overlap.
func TestChartMissingStackedCurveBase(t *testing.T) {
	data := ChartData{Categories: []string{"A", "B", "C", "D"}, Series: []ChartSeries{
		{Key: "a", Values: []float64{1, 2, 4, 5}},
		{Key: "b", Values: []float64{1, 1, 1, math.NaN()}},
	}}
	base := func() string {
		out := render(t, Chart(ChartArea, data, ChartOptions{Stacked: true, HideYAxis: true, Curve: ChartCurveMonotone}))
		_, back, _ := strings.Cut(chartPaths(out, "fill-opacity")[1], " L")
		return strings.TrimSuffix(back, " Z")
	}
	short := base()
	data.Series[1].Values[3] = 0 // the value axis is that of the gap
	// The base runs backwards, so the one of the whole series starts with the
	// segment that the shorter one lacks.
	if full := base(); len(full) <= len(short) || !strings.HasSuffix(full, short) {
		t.Errorf("base %q is not the end of %q", short, full)
	}
}

// The cells of the data table go through mx.AsComponent like other children.
func TestChartTableAsComponent(t *testing.T) {
	asComponent := mx.AsComponent
	defer func() { mx.AsComponent = asComponent }()
	mx.AsComponent = func(v any) mx.Component {
		if v == "42" {
			v = "forty-two"
		}
		return asComponent(v)
	}
	if out := render(t, Chart(ChartBar, oneSeries(42), ChartOptions{})); !strings.Contains(out, "<td>forty-two</td>") {
		t.Errorf("the cell bypasses mx.AsComponent: %s", out)
	}
}
