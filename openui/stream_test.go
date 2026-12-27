package openui

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// report uses every component of the display library.
const report = `root = Stack([head, note, row, charts, Separator(), tags, tbl], "column", "l")
head = CardHeader("Quarterly report", "Third quarter")
note = Callout("success", "Revenue is up", "8% more than in the second quarter")
row = Stack([kpi, kpi2], "row", "m", "stretch", "between", true)
kpi = Card([CardHeader("Revenue"), TextContent("€1.42M", "large-heavy")])
kpi2 = Card([CardHeader("Unpaid"), TextContent("41", "large-heavy")], "sunk")
charts = Stack([bars, lines, areas, radar, pie, rings], "row", "m", "stretch", "start", true)
months = ["Jul", "Aug", "Sep"]
bars = BarChart(months, [Series("Net", [410, 480.5, 530]), Series("Tax", [82, 96, 106])], "stacked")
lines = LineChart(months, [Series("Net", [410, 480.5, 530])], "natural")
areas = AreaChart(months, [Series("Net", [410, 480.5, 530])], "step")
radar = RadarChart(months, [Series("Net", [410, 480.5, 530])])
pie = PieChart([Slice("Acme", 41), Slice("Globex", 28)], "donut")
rings = RadialChart([Slice("Acme", 41), Slice("Globex", 28)])
tags = TagBlock(["finance", "q3"])
tbl = Table([Col("Customer"), Col("Net", "number"), Col("Paid")], [["Acme", 582000.5, true], ["Globex", 397600, null]])
`

func TestReportHasNoProblems(t *testing.T) {
	comp, problems := Display().Render(t.Context(), report)
	if len(problems) > 0 {
		t.Errorf("problems:\n%s", FormatProblems(problems))
	}
	got := markup(t, comp)
	for _, want := range []string{"Quarterly report", "€1.42M", `data-chart="bar"`, `data-chart="line"`, `data-chart="area"`, `data-chart="radar"`, `data-chart="pie"`, `data-chart="radial"`, ">582000.5<", ">true<", `role="separator"`, `role="note"`} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing", want)
		}
	}
}

// TestStreamEqualsRender pushes a program in chunks of different sizes and
// renders a frame after each: no frame may fail, and the last one is what
// Render gives for the whole text.
func TestStreamEqualsRender(t *testing.T) {
	whole, _ := Display().Render(t.Context(), report)
	want := markup(t, whole)
	for _, size := range []int{1, 7, 64} {
		stream := Display().NewStream()
		frames := 0
		for rest := report; rest != ""; {
			n := min(size, len(rest))
			stream.Push(rest[:n])
			rest = rest[n:]
			if frame, changed := stream.Frame(t.Context()); changed {
				frames++
				markup(t, frame)
			}
			if problems := stream.Problems(); problems != nil {
				t.Fatalf("problems of an unfinished program: %+v", problems)
			}
		}
		stream.End()
		stream.Push("ignored = 1")
		frame, _ := stream.Frame(t.Context())
		if markup(t, frame) != want {
			t.Errorf("chunks of %d bytes end in another interface than the whole program", size)
		}
		if frames < 10 {
			t.Errorf("only %d frames for chunks of %d bytes", frames, size)
		}
		if stream.Text() != report {
			t.Error("Text is not the program")
		}
		if _, changed := stream.Frame(t.Context()); changed {
			t.Error("a frame without news counts as changed")
		}
	}
}

// TestIncompleteChartKeepsItsLastGoodFrame checks that data arriving in part
// neither removes a chart that already showed nor fails the frame.
func TestIncompleteChartKeepsItsLastGoodFrame(t *testing.T) {
	stream := Display().NewStream()
	push := func(chunk string) string {
		stream.Push(chunk)
		frame, _ := stream.Frame(t.Context())
		return markup(t, frame)
	}
	if got := push("root = Stack([title, chart])\ntitle = TextContent(\"Sales\")\nchart = BarChart([\"a\", \"b\"], [one, two])\n"); !strings.Contains(got, "Sales") || strings.Contains(got, "<svg") {
		t.Fatalf("frame without data: %s", got)
	}
	if got := push("one = Series(\"First\", [1, 2])\n"); !strings.Contains(got, "First") {
		t.Fatalf("frame with one series: %s", got)
	}
	if got := push("two = Series(\"Second\", [3"); !strings.Contains(got, "First") || strings.Contains(got, "Second") {
		t.Errorf("frame with half a series: %s", got)
	}
	// The program ends there: the chart is wrong now, not unfinished.
	stream.End()
	frame, changed := stream.Frame(t.Context())
	if got := markup(t, frame); !changed || strings.Contains(got, "<svg") || !strings.Contains(got, "Sales") {
		t.Errorf("last frame: %s", got)
	}
	if codes(stream.Problems()) != "incomplete render-error" {
		t.Errorf("problems %+v", stream.Problems())
	}
}

// TestInlineChartKeepsItsLastGoodFrame: the same for a chart without a statement of
// its own.
func TestInlineChartKeepsItsLastGoodFrame(t *testing.T) {
	const program = `root = Stack([Card([CardHeader("Rev"), BarChart(["a", "b"], [Series("One", [1, 2]), Series("Two", [3, 4])])]), LineChart(["a"], [Series("Three", [5])])])`
	stream := Display().NewStream()
	shown := false
	for i := range program {
		stream.Push(program[i : i+1])
		frame, _ := stream.Frame(t.Context())
		chart := strings.Contains(markup(t, frame), `data-chart="bar"`)
		if shown && !chart {
			t.Fatalf("the chart is gone after %s", program[:i+1])
		}
		shown = shown || chart
	}
	if !shown {
		t.Error("the chart never showed")
	}
}

// TestInlineChartsKeepTheirOwnFrames: a statement that arrives in front of them
// does not make one show the data of the other.
func TestInlineChartsKeepTheirOwnFrames(t *testing.T) {
	stream := Display().NewStream()
	stream.Push(`root = Stack([x, BarChart(["A", "B"], [Series("Sales", [10])]), BarChart(["C"], [Series("Costs", [20])])])` + "\n")
	stream.Frame(t.Context())
	stream.Push("x = Separator()\n")
	frame, _ := stream.Frame(t.Context())
	if n := strings.Count(markup(t, frame), `data-chart="bar"`); n != 1 {
		t.Errorf("%d charts, want only the one of the costs", n)
	}
}

// TestStreamForgetsWhatIsGone: only the markup of the last frame is kept.
func TestStreamForgetsWhatIsGone(t *testing.T) {
	stream := Display().NewStream()
	stream.Push("root = Stack([a0])\na0 = TextContent(\"x\")\n")
	for i := range 20 {
		stream.Push(fmt.Sprintf("a%d = Stack([a%d])\nroot = Stack([a%d])\n", i+1, 0, i+1))
		stream.Frame(t.Context())
	}
	if n := len(stream.lastGood); n != 3 {
		t.Errorf("%d entries kept for 3 components", n)
	}
}

// TestTooLargeDataIsLeftOut renders short programs that ask for enormous interfaces: what is
// too large is left out before it is built, and the rest stays.
func TestTooLargeDataIsLeftOut(t *testing.T) {
	columns := "[" + strings.TrimSuffix(strings.Repeat(`Col(""), `, 200), ", ") + "]"
	row := "[" + strings.TrimSuffix(strings.Repeat("1, ", 200), ", ") + "]"
	for name, large := range map[string]string{
		"cells":  "x = Table(" + columns + ", [" + strings.TrimSuffix(strings.Repeat("r, ", 200), ", ") + "])\nr = " + row,
		"points": "x = LineChart(l, [" + strings.TrimSuffix(strings.Repeat(`Series("", v), `, 200), ", ") + "])\nl = [" + strings.TrimSuffix(strings.Repeat(`"", `, 200), ", ") + "]\nv = " + row,
		"markup": "x = Stack([" + strings.TrimSuffix(strings.Repeat("big, ", 60), ", ") + "])\nbig = TextContent(\"" + strings.Repeat("w", 100_000) + "\")",
	} {
		t.Run(name, func(t *testing.T) {
			comp, problems := Display().Render(t.Context(), "root = Stack([Card([a]), x, b])\na = TextContent(\"before\")\n"+large+"\nb = TextContent(\"after\")\n")
			got := markup(t, comp)
			if !strings.Contains(got, "before") || len(got) > maxFrameBytes+1<<20 {
				t.Errorf("%d bytes of markup, with what came before: %v", len(got), strings.Contains(got, "before"))
			}
			if codes(problems) != "too-large" || problems[0].Fatal {
				t.Errorf("problems %+v", problems)
			}
		})
	}
}

// TestErrorWhileStreamingIsReportedOnce: a panic is a bug even when only unfinished
// data triggers it, but every frame would repeat it.
func TestErrorWhileStreamingIsReportedOnce(t *testing.T) {
	defer func(report func(context.Context, error)) { mx.ReportError = report }(mx.ReportError)
	reports := 0
	mx.ReportError = func(context.Context, error) { reports++ }
	lib, err := NewLibrary("Box", Define("Box", "", func(p struct {
		Items []string `openui:"items"`
	}) mx.Component {
		return html.Span(p.Items[2])
	}))
	if err != nil {
		t.Fatal(err)
	}
	stream := lib.NewStream()
	for _, chunk := range []string{`root = Box(["a"`, `, "b"`, `, "c"`, `])`} {
		stream.Push(chunk)
		stream.Frame(t.Context())
	}
	stream.End()
	frame, _ := stream.Frame(t.Context())
	if got := markup(t, frame); got != "<span>c</span>" || reports != 1 || len(stream.Problems()) > 0 {
		t.Errorf("rendered %s after %d reports with problems %+v", got, reports, stream.Problems())
	}
}

func TestFencedProgram(t *testing.T) {
	stream := Display().NewStream()
	for chunk := range strings.SplitAfterSeq("Here it is:\n```openui\nroot = Stack([TextContent(\"Hi\")])\n```\n", "\n") {
		stream.Push(chunk)
		stream.Frame(t.Context())
	}
	stream.End()
	frame, _ := stream.Frame(t.Context())
	if got := markup(t, frame); !strings.Contains(got, "Hi") || strings.Contains(got, "Here") {
		t.Errorf("rendered %q", got)
	}
}

// chunksOf yields text in chunks of size bytes, one every interval, then err
// if it is not nil.
func chunksOf(text string, size int, interval time.Duration, err error) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		for rest := text; rest != ""; {
			n := min(size, len(rest))
			time.Sleep(interval)
			if !yield(rest[:n], nil) {
				return
			}
			rest = rest[n:]
		}
		if err != nil {
			yield("", err)
		}
	}
}

func TestSendSSE(t *testing.T) {
	send := func(t *testing.T, interval time.Duration, chunkErr error) (body string, stream *Stream, err error) {
		t.Helper()
		recorder := httptest.NewRecorder()
		response, err := mx.NewSSEResponse(recorder, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Close()
		stream = Display().NewStream()
		stream.FrameInterval = interval
		err = stream.SendSSE(t.Context(), response, "ui", chunksOf(report, 16, 10*time.Millisecond, chunkErr))
		return recorder.Body.String(), stream, err
	}
	synctest.Test(t, func(t *testing.T) {
		every, _, err := send(t, -1, nil)
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		some, stream, err := send(t, 0, nil)
		if err != nil {
			t.Fatal(err)
		}
		most := int(time.Since(start)/DefaultFrameInterval) + 2
		if n := strings.Count(some, "event: ui\n"); n < 5 || n > most || n >= strings.Count(every, "event: ui\n") {
			t.Errorf("%d frames, want at most %d and fewer than the %d without an interval", n, most, strings.Count(every, "event: ui\n"))
		}
		if len(stream.Problems()) > 0 {
			t.Errorf("problems %+v", stream.Problems())
		}
		whole, _ := Display().Render(t.Context(), report)
		last := strings.TrimSpace(some[strings.LastIndex(some, "event: ui\n")+len("event: ui\n"):])
		if last != "data: "+markup(t, whole) {
			t.Error("the last event is not the whole interface")
		}

		broken := errors.New("connection to the model lost")
		body, stream, err := send(t, 0, broken)
		if !errors.Is(err, broken) || !strings.Contains(body, "Quarterly report") {
			t.Errorf("error %v after %d bytes", err, len(body))
		}
		if stream.Problems() != nil {
			t.Error("an interrupted answer is reported as the model's mistake")
		}
	})
}

// TestSendSSEStopsWhenCanceled: a model that answers in prose never gives a frame
// whose sending would fail.
func TestSendSSEStopsWhenCanceled(t *testing.T) {
	response, err := mx.NewSSEResponse(httptest.NewRecorder(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Close()
	ctx, cancel := context.WithCancel(t.Context())
	chunks := 0
	stream := Display().NewStream()
	err = stream.SendSSE(ctx, response, "ui", func(yield func(string, error) bool) {
		for chunks < 100 && yield("prose ", nil) {
			if chunks++; chunks == 3 {
				cancel()
			}
		}
	})
	// The fourth chunk had arrived when it stopped, so it is part of the text.
	if !errors.Is(err, context.Canceled) || chunks != 3 {
		t.Errorf("error %v after %d chunks", err, chunks)
	}
	if want := strings.Repeat("prose ", 4); stream.Text() != want {
		t.Errorf("Text is %q, want %q", stream.Text(), want)
	}
}

// TestSendSSERendersOncePerInterval: also while the answer shows nothing new.
func TestSendSSERendersOncePerInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		renders := 0
		lib, err := NewLibrary("Box", Define("Box", "", func(struct{}) mx.Component { renders++; return html.Span() }))
		if err != nil {
			t.Fatal(err)
		}
		response, err := mx.NewSSEResponse(httptest.NewRecorder(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Close()
		err = lib.NewStream().SendSSE(t.Context(), response, "ui", chunksOf("root = Box()\n"+strings.Repeat("# still writing\n", 100), 8, 10*time.Millisecond, nil))
		if err != nil {
			t.Fatal(err)
		}
		if most := 200*10/100 + 3; renders < 2 || renders > most {
			t.Errorf("%d renders, want at most %d", renders, most)
		}
	})
}
