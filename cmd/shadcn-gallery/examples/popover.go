package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// PopoverDemo renders an outline trigger button that opens a popover with content.
func PopoverDemo() mx.Component {
	return shadcn.Popover(
		shadcn.PopoverTrigger("demo-popover",
			html.Class(shadcn.ButtonClasses(shadcn.ButtonOutline, shadcn.SizeDefault)),
			"Open popover"),
		shadcn.PopoverContent("demo-popover", "",
			html.DivClass("grid gap-2",
				html.Element("h4", html.Class("leading-none font-medium"), "Dimensions"),
				html.PClass("text-sm text-muted-foreground", "Set the dimensions for the layer."),
			),
		),
	)
}
