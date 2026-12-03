package magicui

import (
	"unger.software/go-mx"
	"unger.software/go-mx/shadcn/magicui"
)

// InteractiveHoverButtonDemo is a pill button whose dot floods it on hover
// while the label slides over to make room for an arrow.
func InteractiveHoverButtonDemo() mx.Component {
	return magicui.InteractiveHoverButton("Hover Me")
}
