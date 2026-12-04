package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// SelectDemo renders a select dropdown with a single group of fruit options.
func SelectDemo() mx.Component {
	return shadcn.Select(html.Name("fruit"), html.Class("w-[180px]"),
		shadcn.SelectGroup("Fruits",
			shadcn.SelectOption("apple", "Apple"),
			shadcn.SelectOption("banana", "Banana"),
			shadcn.SelectOption("blueberry", "Blueberry"),
			shadcn.SelectOption("grapes", "Grapes"),
			shadcn.SelectOption("pineapple", "Pineapple"),
		),
	)
}
