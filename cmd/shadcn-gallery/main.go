// Command shadcn-gallery serves a go-mx rebuild of the shadcn/ui component docs
// (https://ui.shadcn.com/docs/components): a sidebar of every ported component
// and one page per component showing each example as a live preview next to the
// Go source that produced it.
//
// Tailwind v4 is supplied by the @tailwindcss/browser CDN build, which compiles
// the shadcn theme tokens and scans the rendered DOM at runtime — so the gallery
// needs no node toolchain or build step. An internet connection is required for
// the CDN script to load.
//
// The same executable either serves the gallery over HTTP or writes it as static
// HTML files:
//
//	go run ./cmd/shadcn-gallery                      # serve on http://localhost:8080
//	go run ./cmd/shadcn-gallery -out ./dist          # write static files to ./dist, then exit
//	go run ./cmd/shadcn-gallery -static-highlight …   # either mode, highlighting the Code tab server-side
//	go run ./cmd/shadcn-gallery -home ../../index.html …   # link back to the site the gallery is part of
//
// In both modes -static-highlight chooses server-side (highlight package) over
// client-side (Shiki) Code-tab highlighting. The pages link to each other with
// relative URLs naming the index.html files, so the static output (-out) works
// served from any URL path, such as a GitHub Pages project page, and opened
// from disk.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"unger.software/go-mx"
	"unger.software/go-mx/cmd/shadcn-gallery/examples"
)

// docs is the ordered component catalog: the shadcn/ui pages, alphabetical
// like the shadcn/ui docs, followed by the Magic UI pages.
func docs() []ComponentDoc {
	return append(shadcnDocs(), magicUIDocs()...)
}

// shadcnDocs is the shadcn/ui part of the catalog.
func shadcnDocs() []ComponentDoc {
	return []ComponentDoc{
		{
			Slug:        "accordion",
			Title:       "Accordion",
			Description: "A vertically stacked set of interactive headings that each reveal a section of content.",
			Examples: []Example{
				{Name: "Demo", Func: examples.AccordionDemo},
			},
		},
		{
			Slug:        "alert",
			Title:       "Alert",
			Description: "Displays a callout for user attention.",
			Examples: []Example{
				{Name: "Default", Func: examples.AlertDefault},
				{Name: "Destructive", Func: examples.AlertDestructive},
			},
		},
		{
			Slug:        "alert-dialog",
			Title:       "Alert Dialog",
			Description: "A modal dialog that interrupts the user with important content and expects a response.",
			Examples: []Example{
				{Name: "Demo", Func: examples.AlertDialogDemo},
			},
		},
		{
			Slug:        "aspect-ratio",
			Title:       "Aspect Ratio",
			Description: "Displays content within a desired ratio.",
			Examples: []Example{
				{Name: "Demo", Func: examples.AspectRatioDemo},
			},
		},
		{
			Slug:        "attachment",
			Title:       "Attachment",
			Description: "A card for a file attached to a message, with upload states and actions.",
			Examples: []Example{
				{Name: "Demo", Func: examples.AttachmentDemo},
				{Name: "Vertical", Func: examples.AttachmentVertical},
				{Name: "Group", Func: examples.AttachmentGroupDemo},
			},
		},
		{
			Slug:        "avatar",
			Title:       "Avatar",
			Description: "An image element with a fallback for representing the user.",
			Examples: []Example{
				{Name: "Default", Func: examples.AvatarDemo},
				{Name: "Fallback", Func: examples.AvatarFallbackDemo},
			},
		},
		{
			Slug:        "badge",
			Title:       "Badge",
			Description: "Displays a badge or a component that looks like a badge.",
			Examples: []Example{
				{Name: "Default", Func: examples.BadgeDefault},
				{Name: "Secondary", Func: examples.BadgeSecondary},
				{Name: "Destructive", Func: examples.BadgeDestructive},
				{Name: "Outline", Func: examples.BadgeOutline},
				{Name: "All variants", Func: examples.BadgeRow},
			},
		},
		{
			Slug:        "breadcrumb",
			Title:       "Breadcrumb",
			Description: "Displays the path to the current resource using a hierarchy of links.",
			Examples: []Example{
				{Name: "Default", Func: examples.BreadcrumbDemo},
				{Name: "With ellipsis", Func: examples.BreadcrumbWithEllipsis},
			},
		},
		{
			Slug:        "bubble",
			Title:       "Bubble",
			Description: "Chat bubbles in seven variants, with reactions.",
			Examples: []Example{
				{Name: "Variants", Func: examples.BubbleVariants},
				{Name: "Align", Func: examples.BubbleAlign},
				{Name: "Reactions", Func: examples.BubbleReactionsDemo},
				{Name: "Suggestions", Func: examples.BubbleSuggestions},
			},
		},
		{
			Slug:        "button",
			Title:       "Button",
			Description: "Displays a button or a component that looks like a button.",
			Examples: []Example{
				{Name: "Default", Func: examples.ButtonDefault},
				{Name: "Secondary", Func: examples.ButtonSecondary},
				{Name: "Destructive", Func: examples.ButtonDestructive},
				{Name: "Outline", Func: examples.ButtonOutline},
				{Name: "Ghost", Func: examples.ButtonGhost},
				{Name: "Link", Func: examples.ButtonLink},
				{Name: "Sizes", Func: examples.ButtonSizes},
				{Name: "Disabled", Func: examples.ButtonDisabled},
			},
		},
		{
			Slug:        "button-group",
			Title:       "Button Group",
			Description: "A container that visually groups related buttons and controls.",
			Examples: []Example{
				{Name: "Demo", Func: examples.ButtonGroupDemo},
				{Name: "Vertical", Func: examples.ButtonGroupVerticalDemo},
				{Name: "With text and input", Func: examples.ButtonGroupWithText},
				{Name: "With separator", Func: examples.ButtonGroupWithSeparator},
			},
		},
		{
			Slug:        "calendar",
			Title:       "Calendar",
			Description: "A date field component that allows users to enter and edit date.",
			Examples: []Example{
				{Name: "Demo", Func: examples.CalendarDemo},
				{Name: "Range", Func: examples.CalendarRangeDemo, ShowSource: examples.RangeCalendar},
				{Name: "Month and year selector", Func: examples.CalendarDropdownDemo, ShowSource: examples.DropdownCalendar},
				{Name: "German booking", Func: examples.CalendarBookingDemo, ShowSource: examples.GermanBookingCalendar},
			},
		},
		{
			Slug:        "card",
			Title:       "Card",
			Description: "Displays a card with header, content, and footer.",
			Examples: []Example{
				{Name: "Demo", Func: examples.CardDemo},
			},
		},
		{
			Slug:        "carousel",
			Title:       "Carousel",
			Description: "A carousel with motion and swipe built using CSS scroll-snap.",
			Examples: []Example{
				{Name: "Demo", Func: examples.CarouselDemo},
			},
		},
		{
			Slug:        "chart",
			Title:       "Chart",
			Description: "Beautiful charts, drawn as SVG in Go — the bars, lines, areas, pies, radars and radial bars of upstream's Recharts examples.",
			Examples: []Example{
				{Name: "Bar", Func: examples.ChartBarDemo},
				{Name: "Bar stacked", Func: examples.ChartBarStacked},
				{Name: "Line", Func: examples.ChartLineDemo},
				{Name: "Area stacked", Func: examples.ChartAreaStacked},
				{Name: "Tooltip", Func: examples.ChartBarTooltip},
				{Name: "Missing values", Func: examples.ChartLineMissing},
				{Name: "Pie donut", Func: examples.ChartPieDonut},
				{Name: "Radar", Func: examples.ChartRadarDemo},
				{Name: "Radial", Func: examples.ChartRadialDemo},
			},
		},
		{
			Slug:        "checkbox",
			Title:       "Checkbox",
			Description: "A control that allows the user to toggle between checked and not checked.",
			Examples: []Example{
				{Name: "Demo", Func: examples.CheckboxDemo},
				{Name: "Checked", Func: examples.CheckboxChecked},
				{Name: "Disabled", Func: examples.CheckboxDisabled},
			},
		},
		{
			Slug:        "code-block",
			Title:       "Code Block",
			Description: "A framed code listing with a header, actions, a copy button, line numbers and diff lines.",
			Examples: []Example{
				{Name: "Demo", Func: examples.CodeBlockDemo},
				{Name: "Highlighted line numbers", Func: examples.CodeBlockHighlightedLines},
				{Name: "Diff", Func: examples.CodeBlockDiff},
				{Name: "Floating actions", Func: examples.CodeBlockFloating},
			},
		},
		{
			Slug:        "collapsible",
			Title:       "Collapsible",
			Description: "An interactive component which expands and collapses content.",
			Examples: []Example{
				{Name: "Demo", Func: examples.CollapsibleDemo},
			},
		},
		{
			Slug:        "combobox",
			Title:       "Combobox",
			Description: "Autocomplete input and command palette with a list of suggestions — a Popover composed with a Command, submitting the picked value as a form field.",
			Examples: []Example{
				{Name: "Demo", Func: examples.ComboboxDemo},
				{Name: "Form", Func: examples.ComboboxForm},
			},
		},
		{
			Slug:        "command",
			Title:       "Command",
			Description: "Fast, composable, unstyled command menu — type to filter.",
			Examples: []Example{
				{Name: "Demo", Func: examples.CommandDemo},
			},
		},
		{
			Slug:        "context-menu",
			Title:       "Context Menu",
			Description: "Displays a menu located at the pointer, triggered by a right-click.",
			Examples: []Example{
				{Name: "Demo", Func: examples.ContextMenuDemo},
			},
		},
		{
			Slug:        "data-table",
			Title:       "Data Table",
			Description: "Powerful table and datagrids — Table composed with a filter, column menu and pagination.",
			Examples: []Example{
				{Name: "Demo", Func: examples.DataTableDemo},
			},
		},
		{
			Slug:        "date-picker",
			Title:       "Date Picker",
			Description: "A date picker component with range and presets — a Popover composed with a Calendar.",
			Examples: []Example{
				{Name: "Demo", Func: examples.DatePickerDemo},
				{Name: "Basic", Func: examples.DatePickerBasic},
				{Name: "Range", Func: examples.DateRangePickerDemo},
				{Name: "Time picker", Func: examples.DatePickerTime},
				{Name: "Input", Func: examples.DatePickerInput},
				{Name: "With presets", Func: examples.DatePickerPresets},
				{Name: "RTL", Func: examples.DatePickerRTL},
			},
		},
		{
			Slug:        "dialog",
			Title:       "Dialog",
			Description: "A window overlaid on either the primary window or another dialog window, rendering the content underneath inert.",
			Examples: []Example{
				{Name: "Demo", Func: examples.DialogDemo},
			},
		},
		{
			Slug:        "drawer",
			Title:       "Drawer",
			Description: "A drawer that slides up from the bottom and can be dragged down to dismiss.",
			Examples: []Example{
				{Name: "Demo", Func: examples.DrawerDemo},
			},
		},
		{
			Slug:        "dropdown-menu",
			Title:       "Dropdown Menu",
			Description: "Displays a menu to the user — such as a set of actions or functions — triggered by a button.",
			Examples: []Example{
				{Name: "Demo", Func: examples.DropdownMenuDemo},
			},
		},
		{
			Slug:        "empty",
			Title:       "Empty",
			Description: "Displays an empty state with an icon, title, description and actions.",
			Examples: []Example{
				{Name: "Demo", Func: examples.EmptyDemo},
			},
		},
		{
			Slug:        "field",
			Title:       "Field",
			Description: "Form-field layout: label, control, description and error, with group and fieldset containers.",
			Examples: []Example{
				{Name: "Demo", Func: examples.FieldDemo},
				{Name: "Horizontal", Func: examples.FieldHorizontal},
				{Name: "Fieldset", Func: examples.FieldSetDemo},
				{Name: "Choice cards", Func: examples.FieldChoiceCard},
			},
		},
		{
			Slug:        "form",
			Title:       "Form",
			Description: "Building forms with labels, descriptions, and validation messages.",
			Examples: []Example{
				{Name: "Demo", Func: examples.FormDemo},
				{Name: "With error", Func: examples.FormWithError},
			},
		},
		{
			Slug:        "hover-card",
			Title:       "Hover Card",
			Description: "For sighted users to preview content available behind a link.",
			Examples: []Example{
				{Name: "Demo", Func: examples.HoverCardDemo},
			},
		},
		{
			Slug:        "input",
			Title:       "Input",
			Description: "Displays a form input field or a component that looks like an input field.",
			Examples: []Example{
				{Name: "Default", Func: examples.InputDefault},
				{Name: "Disabled", Func: examples.InputDisabled},
				{Name: "File", Func: examples.InputFile},
				{Name: "With label", Func: examples.InputWithLabel},
			},
		},
		{
			Slug:        "input-group",
			Title:       "Input Group",
			Description: "Displays an input with grouped addons: icons, text, buttons and keyboard hints.",
			Examples: []Example{
				{Name: "Demo", Func: examples.InputGroupDemo},
				{Name: "With button", Func: examples.InputGroupWithButton},
				{Name: "With kbd", Func: examples.InputGroupWithKbd},
				{Name: "With textarea", Func: examples.InputGroupWithTextarea},
			},
		},
		{
			Slug:        "input-otp",
			Title:       "Input OTP",
			Description: "Accessible one-time password component with copy paste functionality.",
			Examples: []Example{
				{Name: "Default", Func: examples.InputOTPDemo},
				{Name: "With separator", Func: examples.InputOTPWithSeparator},
			},
		},
		{
			Slug:        "item",
			Title:       "Item",
			Description: "A flexible media-object row with media, content and actions.",
			Examples: []Example{
				{Name: "Demo", Func: examples.ItemDemo},
				{Name: "Group", Func: examples.ItemGroupDemo},
				{Name: "Muted sizes", Func: examples.ItemMutedDemo},
			},
		},
		{
			Slug:        "kbd",
			Title:       "Kbd",
			Description: "Displays keyboard keys and shortcuts.",
			Examples: []Example{
				{Name: "Demo", Func: examples.KbdDemo},
				{Name: "Group", Func: examples.KbdGroupDemo},
			},
		},
		{
			Slug:        "label",
			Title:       "Label",
			Description: "Renders an accessible label associated with controls.",
			Examples: []Example{
				{Name: "Demo", Func: examples.LabelDemo},
			},
		},
		{
			Slug:        "marker",
			Title:       "Marker",
			Description: "A labelled row for status lines and dividers in a conversation.",
			Examples: []Example{
				{Name: "Demo", Func: examples.MarkerDemo},
				{Name: "Separator", Func: examples.MarkerSeparatorDemo},
				{Name: "Border", Func: examples.MarkerBorderDemo},
			},
		},
		{
			Slug:        "menubar",
			Title:       "Menubar",
			Description: "A visually persistent menu common in desktop applications that provides quick access to a consistent set of commands.",
			Examples: []Example{
				{Name: "Demo", Func: examples.MenubarDemo},
			},
		},
		{
			Slug:        "message",
			Title:       "Message",
			Description: "The layout of one chat turn: avatar, bubbles, header and footer.",
			Examples: []Example{
				{Name: "Demo", Func: examples.MessageDemo},
				{Name: "Header and footer", Func: examples.MessageHeaderFooter},
			},
		},
		{
			Slug:        "message-scroller",
			Title:       "Message Scroller",
			Description: "A scrolling chat transcript that follows new messages and offers a button back to the latest.",
			Examples: []Example{
				{Name: "Demo", Func: examples.MessageScrollerDemo},
			},
		},
		{
			Slug:        "native-select",
			Title:       "Native Select",
			Description: "A styled native select that looks the same in every browser.",
			Examples: []Example{
				{Name: "Demo", Func: examples.NativeSelectDemo},
				{Name: "Groups", Func: examples.NativeSelectGroups},
				{Name: "Sizes", Func: examples.NativeSelectSizes},
				{Name: "With field", Func: examples.NativeSelectWithField},
				{Name: "Disabled and invalid", Func: examples.NativeSelectStates},
			},
		},
		{
			Slug:        "navigation-menu",
			Title:       "Navigation Menu",
			Description: "A collection of links for navigating websites.",
			Examples: []Example{
				{Name: "Demo", Func: examples.NavigationMenuDemo},
			},
		},
		{
			Slug:        "pagination",
			Title:       "Pagination",
			Description: "Pagination with page navigation, next and previous links.",
			Examples: []Example{
				{Name: "Demo", Func: examples.PaginationDemo},
			},
		},
		{
			Slug:        "popover",
			Title:       "Popover",
			Description: "Displays rich content in a portal, triggered by a button.",
			Examples: []Example{
				{Name: "Demo", Func: examples.PopoverDemo},
			},
		},
		{
			Slug:        "progress",
			Title:       "Progress",
			Description: "Displays an indicator showing the completion progress of a task.",
			Examples: []Example{
				{Name: "Demo", Func: examples.ProgressDemo},
			},
		},
		{
			Slug:        "questionnaire",
			Title:       "Questionnaire",
			Description: "A multi-step questionnaire with single-choice, multiple-choice, freeform, and skippable questions.",
			Examples: []Example{
				{Name: "Demo", Func: examples.QuestionnaireDemo},
				{Name: "Multiple selection", Func: examples.QuestionnaireMultiple},
				{Name: "Skip and submit", Func: examples.QuestionnaireSkipSubmit},
				{Name: "Validation", Func: examples.QuestionnaireValidation},
			},
		},
		{
			Slug:        "radio-group",
			Title:       "Radio Group",
			Description: "A set of checkable buttons where no more than one can be checked at a time.",
			Examples: []Example{
				{Name: "Demo", Func: examples.RadioGroupDemo},
			},
		},
		{
			Slug:        "resizable",
			Title:       "Resizable",
			Description: "Accessible resizable panel groups and layouts with keyboard support.",
			Examples: []Example{
				{Name: "Demo", Func: examples.ResizableDemo},
			},
		},
		{
			Slug:        "scroll-area",
			Title:       "Scroll Area",
			Description: "Augments native scroll functionality for custom, cross-browser styling.",
			Examples: []Example{
				{Name: "Demo", Func: examples.ScrollAreaDemo},
				{Name: "Stick to bottom", Func: examples.ScrollAreaStickToBottom},
			},
		},
		{
			Slug:        "select",
			Title:       "Select",
			Description: "Displays a list of options for the user to pick from, triggered by a button.",
			Examples: []Example{
				{Name: "Demo", Func: examples.SelectDemo},
			},
		},
		{
			Slug:        "separator",
			Title:       "Separator",
			Description: "Visually or semantically separates content.",
			Examples: []Example{
				{Name: "Demo", Func: examples.SeparatorDemo},
			},
		},
		{
			Slug:        "sheet",
			Title:       "Sheet",
			Description: "Extends the Dialog component to display content that complements the main content of the screen.",
			Examples: []Example{
				{Name: "Demo", Func: examples.SheetDemo},
			},
		},
		{
			Slug:        "sidebar",
			Title:       "Sidebar",
			Description: "A composable, themeable and customizable sidebar that collapses to icons.",
			Examples: []Example{
				{Name: "Demo", Func: examples.SidebarDemo},
			},
		},
		{
			Slug:        "skeleton",
			Title:       "Skeleton",
			Description: "Use to show a placeholder while content is loading.",
			Examples: []Example{
				{Name: "Demo", Func: examples.SkeletonDemo},
			},
		},
		{
			Slug:        "slider",
			Title:       "Slider",
			Description: "An input where the user selects a value from within a given range.",
			Examples: []Example{
				{Name: "Default", Func: examples.SliderDemo},
				{Name: "Range", Func: examples.SliderRange},
			},
		},
		{
			Slug:        "sonner",
			Title:       "Sonner",
			Description: "An opinionated toast component — imperative toast() pushed into a Toaster region.",
			Examples: []Example{
				{Name: "Demo", Func: examples.SonnerDemo},
			},
		},
		{
			Slug:        "spinner",
			Title:       "Spinner",
			Description: "An indicator that shows something is loading.",
			Examples: []Example{
				{Name: "Demo", Func: examples.SpinnerDemo},
				{Name: "Sizes", Func: examples.SpinnerSizes},
				{Name: "In a button", Func: examples.SpinnerInButton},
			},
		},
		{
			Slug:        "switch",
			Title:       "Switch",
			Description: "A control that allows the user to toggle between checked and not checked.",
			Examples: []Example{
				{Name: "Default", Func: examples.SwitchDemo},
				{Name: "Disabled", Func: examples.SwitchDisabled},
			},
		},
		{
			Slug:        "table",
			Title:       "Table",
			Description: "A responsive table component.",
			Examples: []Example{
				{Name: "Demo", Func: examples.TableDemo},
			},
		},
		{
			Slug:        "tabs",
			Title:       "Tabs",
			Description: "A set of layered sections of content, known as tab panels, that are displayed one at a time.",
			Examples: []Example{
				{Name: "Demo", Func: examples.TabsDemo},
			},
		},
		{
			Slug:        "textarea",
			Title:       "Textarea",
			Description: "Displays a form textarea or a component that looks like a textarea.",
			Examples: []Example{
				{Name: "Default", Func: examples.TextareaDefault},
				{Name: "Disabled", Func: examples.TextareaDisabled},
				{Name: "With label", Func: examples.TextareaWithLabel},
			},
		},
		{
			Slug:        "toggle",
			Title:       "Toggle",
			Description: "A two-state button that can be either on or off.",
			Examples: []Example{
				{Name: "Default", Func: examples.ToggleDemo},
				{Name: "Outline", Func: examples.ToggleOutline},
				{Name: "Sizes", Func: examples.ToggleSizes},
				{Name: "Disabled", Func: examples.ToggleDisabled},
			},
		},
		{
			Slug:        "toggle-group",
			Title:       "Toggle Group",
			Description: "A set of two-state buttons that can be toggled on or off.",
			Examples: []Example{
				{Name: "Multiple", Func: examples.ToggleGroupDemo},
				{Name: "Single", Func: examples.ToggleGroupSingleDemo},
			},
		},
		{
			Slug:        "tooltip",
			Title:       "Tooltip",
			Description: "A popup that displays information related to an element when it receives focus or the mouse hovers over it.",
			Examples: []Example{
				{Name: "Demo", Func: examples.TooltipDemo},
			},
		},
		{
			Slug:        "trace",
			Title:       "Trace",
			Description: "A vertical trail of an agent's steps and tool calls.",
			Examples: []Example{
				{Name: "Demo", Func: examples.TraceDemo},
				{Name: "Tool calls", Func: examples.TraceToolCalls},
			},
		},
	}
}

func main() {
	addr := flag.String("addr", ":8080", "listen address when serving")
	out := flag.String("out", "",
		"if set, write the gallery as static HTML files into this directory and exit, instead of serving")
	flag.BoolVar(&staticHighlight, "static-highlight", false,
		"highlight the Code tab server-side with the highlight package instead of client-side Shiki")
	flag.StringVar(&homeHref, "home", "",
		"if set, the sidebar links to this home page of the site the gallery is published in, a URL relative to the gallery index (e.g. ../../index.html)")
	flag.Parse()

	reg := NewRegistry(docs())

	if *out != "" {
		if err := writeStatic(reg, *out); err != nil {
			log.Fatal(err)
		}
		return
	}

	mux := http.NewServeMux()
	index := func(w http.ResponseWriter, r *http.Request) {
		page(reg, "", "Components", indexContent(reg)).ServeHTTP(w, r)
	}
	mux.HandleFunc("GET /{$}", index)
	mux.HandleFunc("GET /index.html", index)
	mux.HandleFunc("GET /fragments/{path...}", func(w http.ResponseWriter, r *http.Request) {
		for _, f := range examples.Fragments() {
			if f.Path == r.PathValue("path") {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				if err := f.Func().Render(r.Context(), mx.NewCheckedWriter(w)); err != nil {
					log.Print(err)
				}
				return
			}
		}
		http.NotFound(w, r)
	})
	component := func(w http.ResponseWriter, r *http.Request) {
		d := reg.Lookup(r.PathValue("slug"))
		if d == nil {
			http.NotFound(w, r)
			return
		}
		page(reg, d.Slug, d.Title, componentContent(d)).ServeHTTP(w, r)
	}
	mux.HandleFunc("GET /components/{slug}", component)
	mux.HandleFunc("GET /components/{slug}/index.html", component)

	fmt.Printf("listening on %s\n", *addr)
	fmt.Printf("open http://localhost%s\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
