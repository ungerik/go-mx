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
// package, and [Interactive] adds buttons, forms and inputs to it. [Define] adds a
// component of your own from a Go struct and a render function.
//
// # Interaction
//
// A [Handler] makes interfaces interactive. It keeps each program and what the
// user did to it in a [Store], takes the clicks and inputs at one path,
// and answers with the changed interface, which [Script] puts into the page.
// A button that only opens an allowed URL is a plain link. For other buttons
// the browser sends a token and the server looks up the action. A click can
// change a variable without calling the model, send a message to the model
// ([HandlerOptions.OnMessage]), run an application action ([DefineAction])
// or open a URL ([Library.WithURLs]).
//
// Use the same library for [Library.SystemPrompt] and [HandlerOptions].Library.
// [Handler.NewStream] creates a stream whose [Stream.SendSSE] saves the program
// before sending the final frame. Put [SwapFrames] on a child of the element
// with the SSE connection. Use [Handler.Render] to restore a saved answer.
//
// A Query keeps its defaults and reports that the tool does not exist.
// PLAN.md in this directory describes the steps that are left.
//
// # Model output is untrusted
//
// Text of a program is always escaped, props are checked against the types of
// the library, and the size of a program and of a frame is bounded. No component
// of [Display] or [Interactive] loads a URL, because one the model chose, such as
// an image's, can carry data from the conversation to another server. For the same
// reason an @OpenUrl only works with a URL that [Library.WithURLs] allows. What a
// button or an input says was written by the model too, so an action of the
// application has to check what it is asked to do.
// A component you define yourself has to keep to this: treat every prop as
// text a stranger wrote.
//
// [OpenUI Lang]: https://www.openui.com
package openui
