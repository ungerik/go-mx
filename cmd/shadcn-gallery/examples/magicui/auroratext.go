package magicui

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn/magicui"
)

// AuroraTextDemo is a headline with one word in aurora colors.
func AuroraTextDemo() mx.Component {
	return html.H1(html.Class("text-4xl font-bold tracking-tighter md:text-5xl lg:text-7xl"),
		"Ship ",
		magicui.AuroraText(magicui.AuroraTextOptions{}, "beautiful"),
	)
}
