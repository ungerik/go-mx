package examples

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// SwitchDemo renders a labeled toggle switch.
func SwitchDemo() mx.Component {
	return html.DivClass("flex items-center gap-2",
		shadcn.SwitchID("airplane-mode"),
		shadcn.LabelFor("airplane-mode", "Airplane Mode"),
	)
}

// SwitchDisabled renders a disabled labeled toggle switch.
func SwitchDisabled() mx.Component {
	return html.DivClass("flex items-center gap-2",
		shadcn.SwitchID("disabled-switch", html.Disabled),
		shadcn.LabelFor("disabled-switch", "Disabled"),
	)
}
