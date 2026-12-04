package magicui

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn/magicui"
)

// ComicTextDemo shows "BOOM!" in comic lettering.
func ComicTextDemo() mx.Component {
	return html.DivClass("space-y-8 text-center",
		magicui.ComicText(magicui.ComicTextOptions{FontSize: 5}, "BOOM!"),
	)
}
