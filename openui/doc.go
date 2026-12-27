// Package openui renders user interfaces that a language model writes in
// [OpenUI Lang], the compact language of the OpenUI project, as go-mx
// components, while the model's answer is still arriving.
//
// The model never writes HTML. It writes a program that calls the components
// of a [Library], and only those:
//
//	root = Card([title, chart])
//	title = CardHeader("Monthly revenue")
//	chart = BarChart(["Jan", "Feb"], [Series("Revenue", [210, 223])])
//
// A program goes through three steps:
//
//   - [Library.SystemPrompt] writes the instructions that teach the model the
//     language and the library's components.
//   - A [Stream] takes the answer chunk by chunk and renders a frame of the
//     interface at any time; [Stream.SendSSE] sends the frames to the browser
//     over an [mx.SSEResponse]. [Library.Render] renders a complete, stored
//     answer.
//   - [Stream.Problems] lists what the model got wrong. The rest of the
//     interface renders anyway.
//
// [Display] is a ready-made library of display components built on the shadcn
// package. [Define] adds a component of your own from a Go struct and a
// render function.
//
// # Display only
//
// This version renders what a program shows and runs nothing. A program that
// declares a Query keeps the defaults it names and gets a problem saying that
// the tool does not exist; no component takes an action. PLAN.md in this
// directory describes the steps towards interactive programs.
//
// # Model output is untrusted
//
// Text of a program is always escaped, props are checked against the types of
// the library, and the size of a program and of a frame is bounded. [Display]
// has no component that takes a URL, because loading a URL the model chose,
// such as an image's, can carry data from the conversation to another server.
// A component you define yourself has to keep to this: treat every prop as
// text a stranger wrote.
//
// [OpenUI Lang]: https://www.openui.com
package openui
