package magicui

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn/magicui"
)

// WordRotateDemo alternates between two words.
func WordRotateDemo() mx.Component {
	return magicui.WordRotate(magicui.WordRotateOptions{Words: []string{"Word", "Rotate"}},
		html.Class("text-4xl font-bold text-black dark:text-white"),
	)
}
