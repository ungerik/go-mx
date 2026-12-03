package magicui

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
	"unger.software/go-mx/shadcn/magicui"
)

// WarpBackgroundDemo is a congratulation card in a tunnel of light beams.
func WarpBackgroundDemo() mx.Component {
	return magicui.WarpBackground(magicui.WarpBackgroundOptions{Seed: 1},
		shadcn.Card(html.Class("w-80"),
			shadcn.CardContent(html.Class("flex flex-col gap-2 p-4"),
				shadcn.CardTitle("Congratulations on Your Promotion!"),
				shadcn.CardDescription("Your hard work and dedication have paid off. We're thrilled to see you take this next step in your career. Keep up the fantastic work!"),
			),
		),
	)
}
