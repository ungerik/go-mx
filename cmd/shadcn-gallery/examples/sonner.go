package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// SonnerDemo renders a button that triggers a Sonner toast, plus the toaster container.
func SonnerDemo() mx.Component {
	return html.Div(
		shadcn.Button(shadcn.ButtonOutline, shadcn.SizeDefault,
			html.OnClick("toast('Event has been created', {description: 'Sunday, June 14, 2026 at 9:00 AM'})"),
			"Show Toast"),
		shadcn.Toaster(),
	)
}
