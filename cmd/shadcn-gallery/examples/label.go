package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// LabelDemo renders a label associated with a checkbox.
func LabelDemo() mx.Component {
	return html.DivClass("flex items-center gap-2",
		shadcn.CheckboxID("terms"),
		shadcn.LabelFor("terms", "Accept terms and conditions"),
	)
}
