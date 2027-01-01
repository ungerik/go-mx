// Command example-openui shows a user interface that a language model writes,
// rendered with go-mx while the answer is still arriving.
//
// It needs no model and no API key: it replays built-in sample answers in
// small chunks, the way a model streams them. The left side shows the OpenUI
// Lang program as it arrives, the right side the interface the openui package
// renders from it.
//
//	go run ./openui/cmd/example-openui
//
// Then browse to http://localhost:8080. The team lunch has sliders, a form and
// buttons, which work once the answer is complete; below the interface the page
// shows what a click sends to the model. The last answer has mistakes in it, to
// show that the rest of the interface renders and what the application could
// send back to the model.
//
// To connect a real model, replace [replay] with a function that sends
// openui.Interactive().SystemPrompt and the user's question to it and yields the
// text of its streamed answer. With -prompt the command prints that system
// prompt and exits.
//
// With -snapshot DIR it writes static pages of the finished interfaces instead
// of serving (see snapshot.go); the documentation site publishes them.
package main

import (
	"context"
	"flag"
	"fmt"
	"iter"
	"log"
	"net/http"
	"net/url"
	"time"
	"uuid"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/hx"
	"unger.software/go-mx/internal/shadcntheme"
	"unger.software/go-mx/internal/snapshot"
	"unger.software/go-mx/openui"
	"unger.software/go-mx/shadcn"
)

// interfaces stores the answers and takes the clicks and inputs of their
// interfaces.
var interfaces = newInterfaces()

func newInterfaces() *openui.Handler {
	handler, err := openui.NewHandler(openui.HandlerOptions{
		Library: openui.Interactive(),
		// For development only: an application keeps the answers next to the
		// conversation, in its database.
		Store: openui.NewMemoryStore(),
		Path:  "/openui",
		Authorize: func(r *http.Request, answerID string) (bool, error) {
			// Here the id is random and only known to the page that shows the
			// answer. An application with users looks up whose answer it is.
			return true, nil
		},
		OnMessage: showMessage,
	})
	if err != nil {
		panic(err) // the options are fixed
	}
	return handler
}

// showMessage shows what the model would get. A chat application would add the
// message to the conversation here, and return it together with the element that
// streams the next answer.
func showMessage(r *http.Request, message openui.Message) (mx.Component, error) {
	return html.Div(hx.SwapOOB(hx.SwapBeforeEnd, "#messages"),
		html.Div(html.Class("mt-6 rounded-lg border border-dashed p-4 text-sm"),
			html.PClass("font-medium", "Message to the model"),
			html.PreClass("mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap", message.ForModel()),
		),
	), nil
}

// The events of the stream: the interface, the program it is rendered from,
// the problems of the finished program, and the end.
const (
	eventUI       = "ui"
	eventProgram  = "program"
	eventProblems = "problems"
	eventDone     = "done"
)

// chunkBytes and chunkInterval pace the replay at about the speed of a model.
// chunkInterval is a var so tests can drain the stream without waiting.
const chunkBytes = 6

var chunkInterval = 15 * time.Millisecond

// replay yields the sample answer in chunks. The error is there for a real
// model, whose connection can fail.
func replay(ctx context.Context, answer string) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		for answer != "" {
			select {
			case <-ctx.Done():
				yield("", ctx.Err())
				return
			case <-time.After(chunkInterval):
			}
			n := min(chunkBytes, len(answer))
			if !yield(answer[:n], nil) {
				return
			}
			answer = answer[n:]
		}
	}
}

// streamHandler renders the answer selected by the request while it arrives.
//
// Every event replaces what the one before it showed, so a browser that
// reconnects after a dropped connection simply sees the answer again.
func streamHandler(w http.ResponseWriter, r *http.Request) {
	selected, ok := recordingOf(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	response, err := mx.NewSSEResponse(w, nil)
	if err != nil {
		mx.RespondNonContextError(w, r, err)
		return
	}
	defer response.Close()

	ctx := r.Context()
	stream := interfaces.NewStream(uuid.New().String())
	// The program is shown next to the interface, so it is sent along: a
	// chat application would leave this out and pass the chunks as they are.
	chunks := func(yield func(string, error) bool) {
		text := ""
		for chunk, err := range replay(ctx, selected.answer) {
			text += chunk
			if err == nil {
				err = response.Send(ctx, eventProgram, mx.Text(text))
			}
			if !yield(chunk, err) {
				return
			}
		}
	}
	err = stream.SendSSE(ctx, response, eventUI, chunks)
	if err != nil {
		// Shown as a generic text; the error itself goes to mx.ReportError.
		_ = response.SendError(ctx, err)
	} else {
		_ = response.Send(ctx, eventProblems, problemList(stream.Problems()))
	}
	// Without this event the browser would reconnect and start over.
	_ = response.Send(ctx, eventDone, nil)
}

// recordingOf returns the recording the request's answer parameter names, the
// first one when it is empty.
func recordingOf(r *http.Request) (recording, bool) {
	name := r.URL.Query().Get("answer")
	if name == "" {
		return recordings[0], true
	}
	for _, rec := range recordings {
		if rec.name == name {
			return rec, true
		}
	}
	return recording{}, false
}

func pageHandler(w http.ResponseWriter, r *http.Request) {
	selected, ok := recordingOf(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	mx.ComponentHTTPHandler(page(selected), mx.DefaultWriterFactory,
		http.Header{"Content-Type": {mx.ContentTypeHTML}})(w, r)
}

func pageURL(rec recording) string { return "/?answer=" + url.QueryEscape(rec.name) }

// page is the document around the stream.
func page(selected recording) mx.Component {
	var links mx.Components
	for _, rec := range recordings {
		variant := shadcn.ButtonOutline
		var current mx.Attrib
		if rec.name == selected.name {
			variant = shadcn.ButtonDefault
			current = html.Attrib("aria-current", "page")
		}
		links = append(links, html.AHRef(pageURL(rec), current,
			html.Class(shadcn.ButtonClasses(variant, shadcn.SizeSM)), rec.question))
	}
	return &html.Document{
		Lang:  "en",
		Title: "go-mx OpenUI example",
		HeadCustom: mx.Components{
			html.MetaName("viewport", "width=device-width, initial-scale=1"),
			hx.ScriptFromCDN,
			hx.ScriptSSEFromCDN,
			hx.ScriptIdiomorphFromCDN,
			openui.Script(),
			shadcntheme.Head(),
		},
		BodyAttribs: []mx.Attrib{html.Class("min-h-screen bg-background text-foreground antialiased")},
		BodyChildren: mx.Components{
			html.Main(html.Class("mx-auto flex max-w-7xl flex-col gap-6 p-4 sm:p-6"),
				html.Header(
					html.H1Class("text-2xl font-semibold tracking-tight", "An interface written by a language model"),
					html.PClass("mt-1 text-muted-foreground",
						"The model answers in OpenUI Lang, and go-mx renders its answer while it arrives. These are built-in sample answers."),
				),
				html.Nav(html.Attrib("aria-label", "Questions"), html.Class("flex flex-wrap gap-2"), links),
				html.Div(
					hx.Ext("sse"),
					hx.SSEConnect("/stream?answer="+url.QueryEscape(selected.name)),
					hx.SSEClose(eventDone),
					html.Class("grid items-start gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]"),
					html.Section(html.Attrib("aria-labelledby", "program"), html.Class("min-w-0"),
						html.H2(html.ID("program"), html.Class("mb-2 text-sm font-medium"), "What the model writes"),
						html.Pre(html.Class("max-h-[70vh] overflow-auto rounded-lg border bg-muted p-4 font-mono text-xs whitespace-pre-wrap"),
							html.Code(hx.SSESwap(eventProgram))),
					),
					html.Section(html.Attrib("aria-labelledby", "interface"), html.Class("min-w-0"),
						html.H2(html.ID("interface"), html.Class("mb-2 text-sm font-medium"), "What the user sees"),
						html.Div(openui.SwapFrames(eventUI)),
						html.Div(html.ID("messages"), html.Attrib("aria-live", "polite")),
						html.Div(hx.SSESwap(eventProblems)),
						html.Div(html.Role("alert"), html.Class("mt-4 text-destructive"), hx.SSESwap(mx.SSEEventError)),
					),
				),
			),
		},
	}
}

// problemList shows what a chat application would send back to the model, or
// log.
func problemList(problems []openui.Problem) mx.Component {
	if len(problems) == 0 {
		return nil
	}
	return html.Div(html.Class("mt-6 rounded-lg border border-dashed p-4 text-sm"),
		html.PClass("font-medium", "Problems to send back to the model"),
		html.PreClass("mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap", openui.FormatProblems(problems)),
	)
}

func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /stream", streamHandler)
	mux.Handle("POST /openui", interfaces)
	mux.HandleFunc("GET /{$}", pageHandler)
	return mux
}

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	prompt := flag.Bool("prompt", false, "print the system prompt that teaches a model to answer like the samples, and exit")
	snap := snapshot.RegisterFlags(flag.CommandLine, "openui/cmd/example-openui")
	flag.Parse()

	switch {
	case *prompt:
		fmt.Println(openui.Interactive().SystemPrompt(openui.PromptOptions{Examples: []string{recordings[0].answer}}))
		return
	case snap.Enabled():
		err := writeSnapshot(snap, newHandler())
		if err != nil {
			log.Fatal(err)
		}
		return
	}

	// What the client is shown a generic text for, the server logs.
	mx.ReportError = func(_ context.Context, err error) { log.Printf("hidden from the client: %v", err) }

	log.Printf("listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, newHandler()))
}
