package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// TextareaDefault renders a default textarea with placeholder text.
func TextareaDefault() mx.Component {
	return shadcn.Textarea(html.Placeholder("Type your message here."), html.Class("max-w-sm"))
}

// TextareaDisabled renders a disabled textarea.
func TextareaDisabled() mx.Component {
	return shadcn.Textarea(html.Placeholder("Type your message here."), html.Disabled, html.Class("max-w-sm"))
}

// TextareaWithLabel renders a textarea paired with a label.
func TextareaWithLabel() mx.Component {
	return html.DivClass("grid w-full max-w-sm gap-1.5",
		shadcn.LabelFor("message", "Your message"),
		shadcn.TextareaID("message", html.Placeholder("Type your message here.")),
	)
}
