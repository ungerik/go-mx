package openui

import (
	_ "embed"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/hx"
)

// extensionName is the name of the htmx extension in js/openui.js, and of its
// swap style.
const extensionName = "mx-openui"

//go:embed js/openui.js
var scriptJS string

// Script returns the script that makes the interfaces of a [Handler] work in the
// browser. It belongs in the page once, after htmx and Idiomorph:
//
//	hx.ScriptFromCDN,
//	hx.ScriptSSEFromCDN,
//	hx.ScriptIdiomorphFromCDN,
//	openui.Script(),
//
// It sends one request at a time per interface. Each click keeps the values
// from the time of the click. When the response arrives, the script updates
// the page in place and leaves matching inputs with unsent edits alone.
// Under a Content-Security-Policy the inline script needs the hash of its
// text or a nonce.
func Script() *mx.Element { return html.ScriptJS(scriptJS) }

// SwapFrames returns the attributes of the element that shows the frames
// [Stream.SendSSE] sends as the given event. It is an element of its own inside of
// the one with the connection, because both need an hx-ext attribute:
//
//	html.Div(hx.Ext("sse"), hx.SSEConnect(url), hx.SSEClose("done"),
//		html.Div(openui.SwapFrames("frame")),
//	)
func SwapFrames(event string) []mx.Attrib {
	return []mx.Attrib{hx.Ext(extensionName), hx.SSESwap(event), html.Attrib("hx-swap", extensionName+" swap:0ms transition:false")}
}
