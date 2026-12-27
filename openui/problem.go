package openui

import (
	"cmp"

	oui "github.com/Aniket-508/openui-go/openui-lang"
)

// Problem is something a model got wrong in a program. Everything it does not
// concern renders anyway.
//
// Its texts are written for the model and may quote the program, so they are
// neither a message for the user nor markup.
type Problem struct {
	// Code is one of the error codes of section 8.2 of the OpenUI Lang
	// specification, such as "unknown-component", "type-mismatch" or
	// "render-error", or "too-deep" or "too-large" for a program beyond a
	// limit.
	Code string
	// Statement is the name of the statement the problem is in, Component the
	// component it concerns and Path the place in the component's props. Each
	// is empty when unknown.
	Statement, Component, Path string
	// Message describes the problem, and Hint, when there is one, how to
	// avoid it, such as the signature of the component.
	Message, Hint string
	// Fatal reports that nothing renders because of the problem.
	Fatal bool
	// Warning reports that the program renders completely in spite of the
	// problem.
	Warning bool
}

// Problems that only this package finds.
var (
	programTooLarge = Problem{
		Code:    "too-large",
		Message: "the program is too long and was cut off",
	}
	noProgram = Problem{
		Code:    "parse-failed",
		Message: "the answer holds no program",
		Hint:    "Answer with openui-lang statements only",
		Fatal:   true,
	}
	frameTooLarge = Problem{
		Code:    "too-large",
		Message: "the interface is too large and parts of it were left out",
		Hint:    "Show less data, or summarize it",
	}
)

// FormatProblems writes problems one per line in the form the OpenUI
// specification has for the model that wrote the program, to ask it for a
// corrected answer.
func FormatProblems(problems []Problem) string {
	lang := make([]oui.Problem, len(problems))
	for i, p := range problems {
		// The line starts with the statement, or the component when it was
		// written inside another statement.
		lang[i] = oui.Problem{
			Code:        p.Code,
			StatementID: cmp.Or(p.Statement, p.Component),
			Component:   p.Component,
			Path:        p.Path,
			Message:     p.Message,
			Hint:        p.Hint,
		}
	}
	return oui.FormatProblems(lang)
}

func problemFromLang(p oui.Problem) Problem {
	return Problem{
		Code:      p.Code,
		Statement: p.StatementID,
		Component: p.Component,
		Path:      p.Path,
		Message:   p.Message,
		Hint:      p.Hint,
		Fatal:     p.Fatal(),
		Warning:   p.Severity == "warning",
	}
}
