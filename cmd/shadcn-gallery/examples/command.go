package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// CommandDemo renders a command palette with a search input and grouped, shortcut-labeled items.
func CommandDemo() mx.Component {
	return shadcn.Command(html.Class("max-w-md rounded-lg border shadow-md"),
		shadcn.CommandInput(html.Placeholder("Type a command or search...")),
		shadcn.CommandList(
			shadcn.CommandEmpty("No results found."),
			shadcn.CommandGroup("Suggestions",
				shadcn.CommandItem("Calendar"),
				shadcn.CommandItem("Search Emoji"),
				shadcn.CommandItem("Calculator"),
			),
			shadcn.CommandSeparator(),
			shadcn.CommandGroup("Settings",
				shadcn.CommandItem("Profile", shadcn.CommandShortcut("⌘P")),
				shadcn.CommandItem("Billing", shadcn.CommandShortcut("⌘B")),
				shadcn.CommandItem("Settings", shadcn.CommandShortcut("⌘S")),
			),
		),
	)
}
