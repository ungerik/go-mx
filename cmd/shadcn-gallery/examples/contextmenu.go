package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// ContextMenuDemo renders a right-click target that opens a context menu with items, shortcuts, and checkbox items.
func ContextMenuDemo() mx.Component {
	return shadcn.ContextMenu(
		shadcn.ContextMenuTrigger("demo-contextmenu",
			html.Class("flex h-[150px] w-[300px] items-center justify-center rounded-md border border-dashed text-sm"),
			"Right-click here"),
		shadcn.ContextMenuContent("demo-contextmenu",
			shadcn.ContextMenuItem("Back", shadcn.ContextMenuShortcut("⌘[")),
			shadcn.ContextMenuItem("Forward", shadcn.ContextMenuShortcut("⌘]")),
			shadcn.ContextMenuItem("Reload", shadcn.ContextMenuShortcut("⌘R")),
			shadcn.ContextMenuSeparator(),
			shadcn.ContextMenuCheckboxItem(true, "Show Bookmarks"),
			shadcn.ContextMenuCheckboxItem(false, "Show Full URLs"),
		),
	)
}
