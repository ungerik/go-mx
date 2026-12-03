package magicui

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn/magicui"
)

// ScrollProgressDemo shows the page's scroll progress as a bar below the
// top of the viewport.
func ScrollProgressDemo() mx.Component {
	return html.DivClass("z-10 rounded-lg p-4",
		magicui.ScrollProgress(html.Class("top-[65px]")),
		html.H2Class("pb-4 font-bold", "Note: The scroll progress is shown below the navbar of the page."),
	)
}
