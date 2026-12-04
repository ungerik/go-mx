package magicui

import (
	"unger.software/go-mx"
	"unger.software/go-mx/shadcn/magicui"
)

// SparklesTextDemo lets sparkles twinkle over a bold text.
func SparklesTextDemo() mx.Component {
	return magicui.SparklesText(magicui.SparklesTextOptions{Seed: 1}, "Magic UI")
}
