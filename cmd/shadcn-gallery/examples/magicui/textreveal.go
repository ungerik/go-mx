package magicui

import (
	"unger.software/go-mx"
	"unger.software/go-mx/shadcn/magicui"
)

// TextRevealDemo reveals a sentence word by word while the page scrolls.
func TextRevealDemo() mx.Component {
	return magicui.TextReveal("Magic UI will change the way you design.")
}
