package openui

import (
	"cmp"
	"slices"
	"strings"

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
	// "render-error", "too-deep" or "too-large" for a program beyond a limit,
	// or one of this package: "unresolved-reference" for a name without a
	// statement, "unused-statement" for a statement that is shown nowhere,
	// "incomplete" for a program that ends in the middle of a statement and
	// "not-allowed" for a URL that [Library.WithURLs] refuses.
	Code string
	// Statement is the name of the statement the problem is in, Component the
	// component it concerns and Path the place in the component's props. Each
	// is empty when unknown.
	Statement, Component, Path string
	// Message describes the problem, and Hint, when there is one, how to
	// avoid it, such as the signature of the component.
	Message, Hint string
	// Fatal reports that nothing renders because of the problem. When
	// nothing renders, one problem is fatal.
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
	incomplete = Problem{
		Code:    "incomplete",
		Message: "the program ends in the middle of a statement",
		Hint:    "Write a shorter program",
	}
)

func unresolvedReference(name string) Problem {
	return Problem{
		Code:      "unresolved-reference",
		Statement: name,
		Message:   "the name is used, but no statement defines it, or it is part of itself",
		Hint:      "Define every name that is used",
	}
}

func unusedStatement(name string) Problem {
	return Problem{
		Code:      "unused-statement",
		Statement: name,
		Message:   "the statement is not shown, because nothing that is shown uses it",
		Hint:      "Use every statement, starting from root",
	}
}

// markFatal marks the problem that kept a program from rendering at all: the
// last one that left out the root component, after those of its arguments, or
// else the last one that left out any.
func (l *Library) markFatal(problems []Problem) {
	fatal, ofRoot := len(problems)-1, false
	for i, p := range problems {
		if p.Fatal {
			return
		}
		if root := p.Statement == "root"; l.leavesOutComponent(p) && (root || !ofRoot) {
			fatal, ofRoot = i, root
		}
	}
	if fatal >= 0 {
		problems[fatal].Fatal = true
	}
}

// leavesOutComponent reports whether the component p concerns is left out for
// it, rather than only an argument or nothing.
func (l *Library) leavesOutComponent(p Problem) bool {
	switch {
	case p.Warning, p.Code == "excess-args", p.Code == "unused-statement", p.Code == "incomplete", p.Code == "not-allowed":
		return false
	case p.Path == "" || l.components[p.Component] == nil:
		return true
	}
	name, _, _ := strings.Cut(strings.TrimPrefix(p.Path, "/"), "/")
	return !slices.ContainsFunc(l.components[p.Component].props, func(arg prop) bool { return arg.name == name && arg.optional })
}

// maxProblems bounds what [Stream.Problems] returns. A program can repeat a
// mistake thousands of times, and a model is asked to correct the list.
const maxProblems = 100

// limitProblems removes repeated problems and those beyond maxProblems, but
// never the fatal one.
func limitProblems(problems []Problem) []Problem {
	var limited []Problem
	known := make(map[Problem]bool)
	for _, p := range problems {
		switch {
		case known[p]:
		case len(limited) < maxProblems:
			known[p] = true
			limited = append(limited, p)
		case p.Fatal:
			limited[maxProblems-1] = p
		}
	}
	return limited
}

// dropsStatements reports whether p left out a component before its arguments
// were looked at, so that statements only it uses count as unused.
func dropsStatements(p Problem) bool {
	switch p.Code {
	case "unknown-component", "missing-required", "null-required":
		return true
	}
	return false
}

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
