# Plan: full OpenUI support

What it takes to support [OpenUI](https://www.openui.com) completely in go-mx,
in steps that are each useful on their own. The open steps are tracked in
[`TODOS.md`](../TODOS.md) under `## openui`; this file holds the design behind
them.

**Status (2027-01-01):** steps 1 (display) and 4 (interaction) are implemented.
Steps 2, 3, 5 and 6 are open.

## Goal

A Go application can let a language model answer with a user interface instead
of prose, rendered on the server by go-mx, without React and without a
JavaScript build. "Full support" means:

- everything a program of OpenUI Lang 1.1 can express works: layout, state,
  forms, actions, queries, mutations and edits;
- the application decides which components, tools and links a model may use;
- the official conformance fixtures of the language pass, including the
  interaction cases, through go-mx's own renderer.

## Background

OpenUI Lang is a small language in which a model calls components by name, one
statement per line. The specification is in the
[`spec`](https://github.com/thesysdev/openui/tree/main/spec) directory of the
OpenUI repository. The official runtimes for the web need React, Vue, Svelte or
Angular in the browser. go-mx has the parts for a server-side one: the `shadcn`
components, `mx.SSEResponse` for streaming and `hx` for interaction.

## Decisions

1. **A nested module.** `unger.software/go-mx/openui` has its own `go.mod`, like
   `mcp`, so its dependency reaches only programs that import it.
2. **Build on [openui-go](https://github.com/Aniket-508/openui-go)** for the
   language: parser, streaming, evaluation, prompt. It is MIT-licensed, has no
   dependencies and passes the 71 official conformance cases (checked for
   v0.3.1). It is also new, at v0.x and essentially the work of one person.
   Therefore:
3. **No type of openui-go appears in the exported API.** It can be replaced by a
   fork or an own parser without breaking a caller. What it does for us is
   about 12,000 lines of code (excluding its tests).
4. **Components are Go functions with typed props.** `Define` derives the schema
   that checks a program, and the signature the model reads, from one Go struct,
   so they cannot disagree.
5. **The browser gets finished markup.** No client runtime interprets programs.
   Every frame is the whole interface, which makes a lost connection harmless.
6. **Model output is untrusted.** Text is escaped, props are type-checked, sizes
   are bounded, errors of components stay on the server, and nothing a program
   names is fetched or run unless the application allowed it.

## Step 1: display (done)

Programs that only show something: `Library`, `Define`, `SystemPrompt`,
`Stream` with `SendSSE`, `Problems`, and the `Display` library with text, cards,
callouts, tags, tables and charts. The example is `cmd/example-openui`.

Left out on purpose: anything that loads a URL, Markdown, and everything
interactive. A `Query` keeps its defaults and is reported as `tool-not-found`.

## Step 2: complete the display components

The components of the official library that show content and need no server
round trip: `CodeBlock` (with the `highlight` package), `TextCallout`, `Steps`,
`Tabs`, `Accordion`, `Carousel`, `Image` and `ImageGallery`, a Markdown text,
scatter and horizontal bar charts, and axis labels.

- **Images and links need an allowlist.** A model that was tricked by text it
  read can put data from the conversation into the URL of an image, and the
  browser sends it off by loading the image. The library takes a function that
  accepts or refuses each URL. Step 4 (interaction) added `Library.WithURLs`
  for `@OpenUrl`. Use the same check for future images and links.
- **Markdown needs a renderer the application chooses,** so that this module
  does not depend on goldmark; its HTML output has to be off.
- **Tabs, accordions and carousels still need to keep their state across frames.**
  `openui.SwapFrames` protects inputs with unsent edits. An update can still
  restore the server's markup, for instance closing a `<details>` the user
  opened. Preserve these choices explicitly or show all content until the
  stream ends.
- Numbers in tables and on axes need a format: a prop for currency, percent and
  decimals, formatted in the user's language.

**Done when** the display-only samples of the official benchmark render without
an `unknown-component` problem.

## Step 3: conversations

What a chat needs around a single answer:

- **Prose and interface in one answer** (inline mode): the model writes text with
  fenced programs in between, and `Stream` yields both in order.
- **Corrections:** send `FormatProblems` back to the model, a bounded number of
  times, and replace the faulty interface.
- **Edits:** the model answers with only the changed statements, which are merged
  into the program by name. openui-go has this as `Merge`.
- **Storing:** a stored answer is its program text, plus its state from step 4
  on. A library that changes must still render old programs, so the rule is to
  add props only at the end and to never remove one. A test helper compares two
  versions of a library.

**Done when** `cmd/example-openui` holds a conversation over several turns with a
recorded model, including a correction and an edit.

## Step 4: interaction (done)

State variables, inputs, forms, buttons and the actions `@Set`, `@Reset`,
`@ToAssistant` and `@OpenUrl`.

- **Where the state lives.** The server needs the program and its state when a
  click arrives. The application supplies a store with load and save by answer
  id. An in-memory one ships for development. A button that only opens an
  allowed URL renders as a plain link. For other buttons the browser sends a
  token and the server looks up the action in its copy of the program.
  A signed state in the page would need no store, but would show the state
  to the user, grow with it and let an old state be sent again.
- **One handler** checks the origin and asks the application whether the user
  may use the answer. It then loads the answer, applies the event and returns
  the new frame.
- **Swapping without losing focus.** A frame replaces the whole interface, which
  loses the focus, the cursor and the scroll position. That needs a morphing
  swap. It is done with htmx 2 and Idiomorph, called from an htmx extension of our
  own: the one Idiomorph ships is deprecated and evaluates strings as code. With
  htmx 4, its built-in swap could replace Idiomorph.
- **Inputs** reuse the `shadcn` form components. Inside a `Form`, the server
  checks the rules before a primary button sends a message or calls an
  application action.
- **Buttons stay disabled while the answer streams.** `@OpenUrl` passes an
  allowlist, `Library.WithURLs`.
- `Define` gets field types for actions and for values bound to a variable.
- **Which button was clicked.** Between a click and its request the interface can
  have changed. The browser sends a hash of what the action did when it was
  rendered and, when its place is unique and stable, a hash of that place.
  The server takes the button that does the same,
  wherever it is now, or else the one at the same place, if there was and is only
  one like it. Otherwise nothing happens and the user is told.
- **Stored before sent.** The handler saves changed state before delivering
  messages or application actions. Retrying a version conflict therefore
  does not repeat those callbacks.

**Done when** the 12 interaction cases of the conformance fixtures pass through
go-mx's handler, and the scripts are tested in headless Chrome. Both do. Three of
the cases use tools, which the test supplies, since step 5 (live data) is open.

## Step 5: live data

`Query`, `Mutation` and `@Run`: the program asks for data and changes it through
tools.

- **Tools are Go functions the application registers** by name, with a typed
  argument struct as in `Define`. A tool gets the request's context, so it acts
  with the rights of the user, never with those of the server. An adapter for the
  tools of an MCP server is optional and belongs into its own package.
- **A mutation asks the user first.** The model wrote the button, so its label can
  promise something else than the tool does. The confirmation shows the tool's
  own description and the arguments; an application can lift it per tool.
- Arguments are checked against the tool's schema. Calls have a timeout, a limit
  per answer and a smallest refresh interval.
- Results arrive over the answer's event stream. A failed query keeps the last
  good data.
- Restoring an answer starts its queries again. Store query results with
  the answer so each input or click can reuse them. Today
  `TestInteractionFixtures` in `handler_test.go` has to collapse consecutive
  identical tool calls before comparing them with the fixture.

**Done when** the example shows a table with a filter that queries again, and a
mutation with its confirmation.

## Step 6: conformance and stability

- Run the official fixtures against go-mx in CI, and watch new versions of the
  specification.
- Decide about the dependency: stay with openui-go, fork it, or write the parser.
  What counts is whether it follows the specification, how fast faults get fixed,
  and whether more than one person maintains it.
- Decide about an official-compatible library: the same names and signatures as
  the official components, so that prompts and stored programs can be shared
  with a React frontend.
- A guide in `docs/`, and a review of the exported API before it is frozen.

## Open questions

- **Which version line?** go-mx tags every module in lockstep. A v1.0.0 of this
  module would freeze an API whose language and dependency are still moving. It
  should be among the modules that stay at v0.x; see "Which modules get their
  own version line?" in `TODOS.md`.
- **How much does a real model get wrong?** Little, for current hosted models. On
  2026-12-27, four models answered 30 questions each with the prompt of
  `Display()`: Claude Haiku 5.5, Claude Sonnet 5.6, GPT-6.3 Astra and Gemini 4
  Neon. Ten of the questions asked for something the library lacks (a form, a
  map, links, tabs, …). 119 of the 120 programs had no problem; one of Haiku used
  `Tabs`, which does not exist, and lost that part. What the problem codes do not
  show was worse: percentages drawn as full rings, cells cut off, code without
  its indentation, a note that posed as a button. The components and the prompt
  were changed for it after the Claude runs, and Haiku no longer imitated a
  button or wrote Markdown when the affected questions were repeated. Wording
  matters: "Markdown is shown as typed" made it write more Markdown, not less.
  One of the four drew missing readings as 0; since a `Series` takes `null`, all
  four leave a gap. Of the 101 tables in the 120 answers none is cut off at 360,
  768 or 1024 pixels (down from 21 cut off at 360 px before, checked in Chrome),
  since a card with a wide table gets room or wraps and any table of two or more
  columns that still does not fit turns each row into a list.
  Open: small and local models, long conversations, and programs larger than one
  page. The questions went through the command line tools of the providers, which
  add between 1,000 and 27,000 tokens of their own to the prompt.
- **Is OpenUI Lang the right format?** Its advantage is fewer tokens than JSON:
  about half, by OpenUI's own benchmark, which nobody here has repeated. `Define`
  and the renderer do not depend on the format, so a JSON format could be added
  next to it.

## Not planned

- Running programs in the browser, or a JavaScript package.
- The integrations around the official project: chat platforms, LangChain, the
  hosted gateway and its observability.
- A client for model providers. The application passes in the text it streams.
