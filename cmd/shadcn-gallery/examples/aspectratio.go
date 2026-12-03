package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// AspectRatioDemo renders an image constrained to a 16:9 aspect ratio.
func AspectRatioDemo() mx.Component {
	return html.DivClass("w-full max-w-md",
		shadcn.AspectRatio(16.0/9.0, html.Class("bg-muted rounded-md"),
			html.Img("https://images.unsplash.com/photo-1588345921523-c2dcdb7f1dcd?w=800&dpr=2&q=80",
				html.Alt("Photo by Drew Beamer"),
				html.Class("h-full w-full rounded-md object-cover"),
			),
		),
	)
}
