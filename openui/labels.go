package openui

import (
	"cmp"
	"context"
)

// Labels holds the texts this package shows by itself, without a program
// having written them. Install those of a request with [ContextWithLabels]. An
// empty field falls back to that of [DefaultLabels], and then to English.
type Labels struct {
	// Changed is shown when a click could not be carried out because the button
	// is no longer there, for instance after a click in another tab.
	Changed string
	// Failed is shown when a click or an input could not be sent or carried
	// out.
	Failed string
	// Partly is shown when a click was carried out, but not completely, so that
	// clicking again would repeat a part of it.
	Partly string
	// Choose is the first option of a Select without a placeholder.
	Choose string
	// Validation translates the message of a validation rule, such as "This
	// field is required" or "Must be at least 3 characters". Nil keeps it. See
	// section 5.4 of the OpenUI Lang specification for all messages.
	Validation func(message string) string
}

// DefaultLabels holds the texts used when the context carries no [Labels].
// Assign to it during initialization, before the first render.
var DefaultLabels = englishLabels

var englishLabels = Labels{
	Changed: "This has changed in the meantime. Please look at it again.",
	Failed:  "That did not work. Please try again.",
	Partly:  "Only a part of that worked. Please check what has changed before you try again.",
	Choose:  "Choose…",
}

type ctxKeyLabels struct{}

// ContextWithLabels returns a context that carries labels, for the requests of
// one language.
func ContextWithLabels(ctx context.Context, labels Labels) context.Context {
	return context.WithValue(ctx, ctxKeyLabels{}, labels)
}

// LabelsFromContext returns the [Labels] of [ContextWithLabels] with every empty
// field filled from [DefaultLabels].
func LabelsFromContext(ctx context.Context) Labels {
	l, _ := ctx.Value(ctxKeyLabels{}).(Labels)
	l.Changed = cmp.Or(l.Changed, DefaultLabels.Changed, englishLabels.Changed)
	l.Failed = cmp.Or(l.Failed, DefaultLabels.Failed, englishLabels.Failed)
	l.Partly = cmp.Or(l.Partly, DefaultLabels.Partly, englishLabels.Partly)
	l.Choose = cmp.Or(l.Choose, DefaultLabels.Choose, englishLabels.Choose)
	if l.Validation == nil {
		l.Validation = DefaultLabels.Validation
	}
	return l
}

func (l Labels) validation(message string) string {
	if l.Validation == nil {
		return message
	}
	return l.Validation(message)
}
