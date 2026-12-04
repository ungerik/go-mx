package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// SkeletonDemo renders skeleton placeholders for an avatar and two text lines.
func SkeletonDemo() mx.Component {
	return html.DivClass("flex items-center space-x-4",
		shadcn.Skeleton(html.Class("size-12 rounded-full")),
		html.DivClass("space-y-2",
			shadcn.Skeleton(html.Class("h-4 w-[250px]")),
			shadcn.Skeleton(html.Class("h-4 w-[200px]")),
		),
	)
}
