package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// ProgressDemo renders a progress bar filled to 66 percent.
func ProgressDemo() mx.Component {
	return html.DivClass("w-full max-w-md",
		shadcn.Progress(66),
	)
}
