package shadcn

import (
	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// textareaClasses is shadcn/ui's textarea class string reconstructed from
// bases/base/ui/textarea.tsx + style-vega.css. Also the base of
// [InputGroupTextarea].
const textareaClasses = "border-input dark:bg-input/30 focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 rounded-md border bg-transparent px-2.5 py-2 text-base shadow-xs transition-[color,box-shadow] focus-visible:ring-3 aria-invalid:ring-3 md:text-sm flex field-sizing-content min-h-16 w-full outline-none placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50"

// Textarea renders a shadcn/ui textarea as a styled <textarea>.
func Textarea(attribsChildren ...any) *mx.Element {
	return StyleSlot(html.TextArea(attribsChildren...), "textarea", textareaClasses)
}

// TextareaID renders a [Textarea] with the given id, to link a [Label] or
// [LabelFor], as a shortcut for Textarea(html.ID(id), attribsChildren...).
func TextareaID(id string, attribsChildren ...any) *mx.Element {
	return Textarea(append([]any{html.ID(id)}, attribsChildren...)...)
}
