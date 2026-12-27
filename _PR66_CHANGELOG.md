<!-- ship-request: {"bump": "minor", "reason": "adds the openui module and ChartOptions.RadialMax"} -->
## Unreleased (ungerik/openui-display)


### Added

- **`openui` module: user interfaces written by a language model.** The nested
  module `unger.software/go-mx/openui` renders
  [OpenUI Lang](https://www.openui.com) answers with `shadcn` components while
  they stream over `mx.SSEResponse`. Display only so far (forms, actions and
  live data are planned in [`openui/PLAN.md`](openui/PLAN.md)). Install with
  `go get unger.software/go-mx unger.software/go-mx/openui`, guide the model
  with `Library.SystemPrompt` and stream with `Stream.SendSSE`
  (`Library.Render` renders a stored answer), or run
  `go run ./openui/cmd/example-openui` from a checkout.
  - **Display library:** `openui.Display` provides layout, text, cards,
    callouts, tags, responsive tables and charts.
  - **Own components:** `openui.Define` and `openui.DefineData` turn Go structs
    into typed components, deriving their schemas and prompt signatures.
  - **Mistakes of the model:** a failing component is dropped while the rest
    renders; `Stream.Problems` and `FormatProblems` report mistakes for the
    model, and unexpected component errors go to `mx.ReportError`.
  - **Limits and safety:** text is escaped, program and frame sizes are
    bounded, queries never run and no display component takes a URL.
  - **Production builds:** Tailwind CSS v4 needs a second `@source` line for
    this module next to `shadcn` (see [`openui/README.md`](openui/README.md)).

- `shadcn.ChartOptions.RadialMax` sets the value that fills a whole ring of a
  radial chart, such as 100 for percentages. Leaving it 0 (or below the largest
  value) still uses the largest value.
