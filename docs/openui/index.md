---
title: openui for go-mx
---

# The `openui` package

Lets a language model answer with a user interface instead of prose. The model
writes a small program in [OpenUI Lang](https://www.openui.com), and `openui`
parses, type-checks, and renders it on the server with go-mx's
[`shadcn`](../shadcn/) components while the answer is still arriving. The model
can only call the components you register — it never writes HTML.

`openui` is a nested Go module (`unger.software/go-mx/openui`) so its language
dependency stays out of programs that do not import it:

```bash
go get unger.software/go-mx unger.software/go-mx/openui
```

For a display-only stream, pass the model's chunks to `SendSSE`.

```go
func sendAnswer(ctx context.Context, response *mx.SSEResponse, chunks iter.Seq2[string, error]) error {
    stream := openui.Display().NewStream()
    return stream.SendSSE(ctx, response, "ui", chunks)
}
```

For buttons and forms, use [an interactive handler](how-to.html#how-to-make-interfaces-interactive)
to save the program and process clicks.

The **[Examples](../examples/)** section shows static snapshots with inputs
and buttons disabled. To try the team lunch form, run
`go run ./openui/cmd/example-openui` from a checkout. No API key is needed.

This documentation follows the [Diátaxis](https://diataxis.fr) framework.

## Tutorial

New to `openui`? Start here.

- **[Build a streaming OpenUI interface](tutorial.html)** — from an empty Go
  module to a live streaming dashboard over SSE, plus a custom component and
  error inspection.

## How-to guides

Task-oriented recipes for integrating `openui` into an application.

- **[How to use `openui`](how-to.html)** — production Tailwind v4 setup,
  streaming over SSE with `hx.SSESwap`, defining custom and data components,
  customizing `Display`, handling model mistakes with `FormatProblems`, storing
  and re-rendering answers, making interfaces interactive, allowing links,
  registering application actions, translating labels, rendering without SSE,
  and tuning prompts and frame intervals.

## Reference

The complete API and component reference lives in the package README, kept next
to the code so it stays accurate:

- **[`openui` package reference](../../openui/README.md)** — exported API,
  prop rules for `Define`, `DefineData` and `DefineAction`, the `Display` and
  `Interactive` component signatures, problem codes and safety limits.
- **[Roadmap (`PLAN.md`)](https://github.com/ungerik/go-mx/blob/main/openui/PLAN.md)** —
  planned steps toward full OpenUI Lang 1.1 support (images/Markdown,
  multi-turn conversations, and live queries/mutations).
- **[Full API on pkg.go.dev](https://pkg.go.dev/unger.software/go-mx/openui)**

## Explanation

Why `openui` interprets OpenUI Lang on the server instead of in the browser:

- **[Why `openui` renders LLM interfaces on the server](explanation.html)** —
  single-struct schema and prompt derivation, keeping `openui-go` internal,
  per-component fault isolation and `lastGood` streaming, security boundaries
  and amplification budgets, server-side responsive tables, trade-offs, and
  alternatives considered.
- **[Why server-rendered HTML at all?](../why-go-mx.html)**
