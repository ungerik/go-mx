package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// HoverCardDemo renders a link trigger that reveals a hover card with an avatar and details.
func HoverCardDemo() mx.Component {
	return shadcn.HoverCard(
		shadcn.HoverCardTrigger("demo-hovercard", 0, 0,
			shadcn.Button(shadcn.ButtonLink, shadcn.SizeDefault, "@nextjs")),
		shadcn.HoverCardContent("demo-hovercard", "", 0, 0,
			html.DivClass("flex justify-between gap-4",
				shadcn.Avatar(
					shadcn.AvatarImage(html.Src("https://github.com/vercel.png")),
					shadcn.AvatarFallback("VC"),
				),
				html.DivClass("space-y-1",
					html.Element("h4", html.Class("text-sm font-semibold"), "@nextjs"),
					html.PClass("text-sm", "The React Framework – created and maintained by @vercel."),
				),
			),
		),
	)
}
