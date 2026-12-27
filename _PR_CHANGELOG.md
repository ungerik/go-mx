## Unreleased (ungerik/openui-display)


### Added

- **`openui` module: user interfaces written by a language model.** The model
  answers in [OpenUI Lang](https://www.openui.com), and go-mx renders the
  answer with `shadcn` components while it arrives. `openui.Display` provides
  text, cards, callouts, tags, responsive tables (which switch to label/value
  lists in narrow spaces) and charts (with `null` gaps in series);
  `openui.Define` and `openui.DefineData` add components from Go structs;
  `Library.SystemPrompt` builds the instructions for the model; and
  `Stream.SendSSE` streams frames over an `mx.SSEResponse` (`Library.Render`
  renders a stored answer). A mistake drops only the affected component and is
  listed by `Stream.Problems` (formatted for the model by `FormatProblems`),
  while unexpected component errors go to `mx.ReportError`. Programs are capped
  at 1 MiB and frames at 4,096 components, 20,000 data values, 4 MiB of text
  and 4 MiB of markup (less when deeply nested); queries never run and no
  display component takes a URL. Production Tailwind CSS builds need a second
  `@source` line for this module. Display only so far; forms, actions and live
  data are planned in [`openui/PLAN.md`](openui/PLAN.md). Install with
  `go get unger.software/go-mx/openui` or run `go run ./openui/cmd/example-openui`
  from a checkout (pass `-prompt` to print the system prompt).

- `shadcn.ChartOptions.RadialMax` sets the value that fills a whole ring of a
  radial chart, such as 100 for percentages. Leaving it 0 (or below the largest
  value) still uses the largest value.
