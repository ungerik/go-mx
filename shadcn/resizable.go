//go:generate go -C ../tools tool go-enum ../shadcn/$GOFILE

package shadcn

import (
	"fmt"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/svg"
)

// ResizeDirection selects whether a [ResizablePanelGroup] lays its panels out
// in a row (horizontal, the default for "") or a column (vertical).
type ResizeDirection string //#enum

const (
	// ResizeHorizontal lays the panels out in a row, resized along the x-axis (the default).
	ResizeHorizontal ResizeDirection = "horizontal"
	// ResizeVertical lays the panels out in a column, resized along the y-axis.
	ResizeVertical ResizeDirection = "vertical"
)

// Valid indicates if r is any of the valid values for ResizeDirection
func (r ResizeDirection) Valid() bool {
	switch r {
	case
		ResizeHorizontal,
		ResizeVertical:
		return true
	}
	return false
}

// Validate returns an error if r is none of the valid values for ResizeDirection
func (r ResizeDirection) Validate() error {
	if !r.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.ResizeDirection", r)
	}
	return nil
}

// ValidOr returns r if it is any of the valid values for ResizeDirection, else defaultVal
func (r ResizeDirection) ValidOr(defaultVal ResizeDirection) ResizeDirection {
	if r.Valid() {
		return r
	}
	return defaultVal
}

// Enums returns all valid values for ResizeDirection
func (ResizeDirection) Enums() []ResizeDirection {
	return []ResizeDirection{
		ResizeHorizontal,
		ResizeVertical,
	}
}

// EnumStrings returns all valid values for ResizeDirection as strings
func (ResizeDirection) EnumStrings() []string {
	return []string{
		"horizontal",
		"vertical",
	}
}

// String implements the fmt.Stringer interface for ResizeDirection
func (r ResizeDirection) String() string {
	return string(r)
}

// resizeScript drags a [ResizableHandle] to resize its two adjacent panels by
// adjusting their flex-basis. shadcn wraps react-resizable-panels; CSS has no
// declarative split-pane resize, so this one small pointer-drag handler is the
// native equivalent (the same tradeoff as the Slider's drag script). A 24px
// minimum keeps either panel from collapsing to nothing.
const resizeScript = /*js*/ `if(!window.resizeStart){window.resizeStart=function(e,h){e.preventDefault();var g=h.parentElement;var horiz=g.dataset.direction!=='vertical';var prev=h.previousElementSibling,next=h.nextElementSibling;if(!prev||!next)return;var start=horiz?e.clientX:e.clientY;var ps=horiz?prev.offsetWidth:prev.offsetHeight;var ns=horiz?next.offsetWidth:next.offsetHeight;function mv(ev){var d=(horiz?ev.clientX:ev.clientY)-start;var np=ps+d,nn=ns-d;if(np<24||nn<24)return;prev.style.flex='1 1 '+np+'px';next.style.flex='1 1 '+nn+'px';}function up(){document.removeEventListener('pointermove',mv);document.removeEventListener('pointerup',up);}document.addEventListener('pointermove',mv);document.addEventListener('pointerup',up);};}`

// ResizablePanelGroup is the flex container of [ResizablePanel]s and
// [ResizableHandle]s. The shared resizeScript is appended once. direction may be
// "" for the default (horizontal).
func ResizablePanelGroup(direction ResizeDirection, attribsChildren ...any) *mx.Element {
	dir := string(direction.ValidOr(ResizeHorizontal))
	e := html.Div(append(attribsChildren, html.ScriptJS(resizeScript))...)
	if e.AttribIndex("data-direction") < 0 {
		e.Attribs = append(e.Attribs, html.DataAttr("direction", dir))
	}
	return StyleSlot(e, "resizable-panel-group",
		"group/resizable flex h-full w-full data-[direction=vertical]:flex-col")
}

// ResizablePanel is one resizable region. It defaults to flex: 1 1 0 (equal
// share); pass html.Style("flex: 1 1 30%") to set a different initial size.
func ResizablePanel(attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("style") < 0 {
		e.Attribs = append(e.Attribs, html.Style("flex: 1 1 0"))
	}
	return StyleSlot(e, "resizable-panel", "overflow-hidden")
}

// ResizableHandle is the draggable divider between two panels. It carries a
// grip and adapts its orientation/cursor to the group direction. Default
// onpointerdown starts the resize drag.
func ResizableHandle(attribsChildren ...any) *mx.Element {
	e := html.Div(attribsChildren...)
	if e.AttribIndex("onpointerdown") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("onpointerdown", "resizeStart(event,this)"))
	}
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("separator"))
	}
	if len(e.Children) == 0 {
		e.Children = mx.Components{
			html.DivClass("bg-border z-10 flex h-4 w-3 items-center justify-center rounded-xs border group-data-[direction=vertical]/resizable:h-3 group-data-[direction=vertical]/resizable:w-4 group-data-[direction=vertical]/resizable:rotate-90",
				icon("grip-vertical", "size-2.5",
					svg.Circle(svg.CX(9), svg.CY(12), svg.R(1)), svg.Circle(svg.CX(9), svg.CY(5), svg.R(1)), svg.Circle(svg.CX(9), svg.CY(19), svg.R(1)),
					svg.Circle(svg.CX(15), svg.CY(12), svg.R(1)), svg.Circle(svg.CX(15), svg.CY(5), svg.R(1)), svg.Circle(svg.CX(15), svg.CY(19), svg.R(1))),
			),
		}
	}
	// Upstream's vega handle uses a plain pill (h-6 w-1 rounded-lg); this port
	// keeps the bordered grip-vertical icon to preserve existing markup.
	return StyleSlot(e, "resizable-handle",
		"bg-border ring-offset-background relative flex w-px shrink-0 cursor-col-resize items-center justify-center after:absolute after:inset-y-0 after:left-1/2 after:w-1 after:-translate-x-1/2 focus-visible:ring-1 focus-visible:ring-ring focus-visible:outline-hidden group-data-[direction=vertical]/resizable:h-px group-data-[direction=vertical]/resizable:w-full group-data-[direction=vertical]/resizable:cursor-row-resize group-data-[direction=vertical]/resizable:after:left-0 group-data-[direction=vertical]/resizable:after:h-1 group-data-[direction=vertical]/resizable:after:w-full group-data-[direction=vertical]/resizable:after:translate-x-0 group-data-[direction=vertical]/resizable:after:-translate-y-1/2")
}
