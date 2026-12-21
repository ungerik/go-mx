package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// DropdownMenuDemo renders an outline trigger that opens a dropdown menu with a label, grouped items, shortcuts, and a separator.
func DropdownMenuDemo() mx.Component {
	return shadcn.DropdownMenu(
		shadcn.DropdownMenuTrigger("demo-dropdown",
			html.Class(shadcn.ButtonClasses(shadcn.ButtonOutline, shadcn.SizeDefault)),
			"Open"),
		shadcn.DropdownMenuContent("demo-dropdown", "",
			shadcn.DropdownMenuLabel("My Account"),
			shadcn.DropdownMenuSeparator(),
			shadcn.DropdownMenuGroup(
				shadcn.DropdownMenuItem("Profile", shadcn.DropdownMenuShortcut("⇧⌘P")),
				shadcn.DropdownMenuItem("Billing", shadcn.DropdownMenuShortcut("⌘B")),
				shadcn.DropdownMenuItem("Settings", shadcn.DropdownMenuShortcut("⌘S")),
			),
			shadcn.DropdownMenuSeparator(),
			shadcn.DropdownMenuCheckboxItem(false, shadcn.MenuLocalState, "Show notifications"),
			shadcn.DropdownMenuItem("Log out", shadcn.DropdownMenuShortcut("⇧⌘Q")),
		),
	)
}
