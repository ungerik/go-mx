## Unreleased (ungerik/openui-display)


### Added

- **`openui` module: user interfaces written by a language model.** The model
  answers in [OpenUI Lang](https://www.openui.com), and go-mx renders the
  answer with `shadcn` components while it arrives. `openui.Display` is a
  library of text, cards, callouts, tags, tables and charts, `openui.Define`
  adds a component from a Go struct and a render function,
  `Library.SystemPrompt` writes the instructions for the model, and
  `Stream.SendSSE` sends the interface over an `mx.SSEResponse`. A mistake of
  the model removes only the part it affects and is listed by
  `Stream.Problems`. Programs can only show things so far; forms, actions and
  live data are planned in [`openui/PLAN.md`](openui/PLAN.md). Its own nested
  module, `unger.software/go-mx/openui`, with an example in
  `openui/cmd/example-openui`.

- `shadcn.ChartOptions.RadialMax` sets the value that fills a whole ring of a
  radial chart, such as 100 for percentages. Without it the largest value
  still does.
