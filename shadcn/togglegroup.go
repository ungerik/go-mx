//go:generate go -C ../tools tool go-enum ../shadcn/$GOFILE

package shadcn

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
)

// ToggleGroupOrientation selects whether a [ToggleGroup] lays its items out
// horizontally or vertically. It implements [mx.Attrib], rendering as
// data-orientation="…" — pass it directly in [ToggleGroup]'s arguments.
type ToggleGroupOrientation string //#enum

const (
	// ToggleGroupHorizontal lays items out in a row (the default).
	ToggleGroupHorizontal ToggleGroupOrientation = "horizontal"
	// ToggleGroupVertical stacks items in a column.
	ToggleGroupVertical ToggleGroupOrientation = "vertical"
)

// Valid indicates if o is any of the valid values for ToggleGroupOrientation
func (o ToggleGroupOrientation) Valid() bool {
	switch o {
	case
		ToggleGroupHorizontal,
		ToggleGroupVertical:
		return true
	}
	return false
}

// Validate returns an error if o is none of the valid values for ToggleGroupOrientation
func (o ToggleGroupOrientation) Validate() error {
	if !o.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.ToggleGroupOrientation", o)
	}
	return nil
}

// ValidOr returns o if it is any of the valid values for ToggleGroupOrientation, else defaultVal
func (o ToggleGroupOrientation) ValidOr(defaultVal ToggleGroupOrientation) ToggleGroupOrientation {
	if o.Valid() {
		return o
	}
	return defaultVal
}

// Enums returns all valid values for ToggleGroupOrientation
func (ToggleGroupOrientation) Enums() []ToggleGroupOrientation {
	return []ToggleGroupOrientation{
		ToggleGroupHorizontal,
		ToggleGroupVertical,
	}
}

// EnumStrings returns all valid values for ToggleGroupOrientation as strings
func (ToggleGroupOrientation) EnumStrings() []string {
	return []string{
		"horizontal",
		"vertical",
	}
}

// String implements the fmt.Stringer interface for ToggleGroupOrientation
func (o ToggleGroupOrientation) String() string {
	return string(o)
}

// AttribName implements [mx.Attrib].
func (ToggleGroupOrientation) AttribName() string { return "data-orientation" }

// AttribValue implements [mx.Attrib].
func (o ToggleGroupOrientation) AttribValue(context.Context) (string, error) {
	if err := o.Validate(); err != nil {
		return "", err
	}
	return string(o), nil
}

// ToggleGroupSpacing returns an [mx.Attrib] that sets a [ToggleGroup]'s item
// spacing (in Tailwind spacing units, 0 for joined items, e.g. 2 for separated
// pills, matching upstream's spacing prop). A negative value defers an error
// to render time.
func ToggleGroupSpacing(spacing int) mx.Attrib {
	if spacing < 0 {
		return mx.ErrAttribf("data-spacing", "shadcn: ToggleGroupSpacing requires a non-negative integer, got %d", spacing)
	}
	return mx.NewAttrib("data-spacing", strconv.Itoa(spacing))
}

// ToggleGroupType selects exclusive- vs independent-pressed behavior. shadcn's
// Radix Root exposes the same choice as a type="single"/"multiple" prop.
type ToggleGroupType string //#enum

const (
	// ToggleGroupSingle allows at most one item in the group to be pressed at a time (the default).
	ToggleGroupSingle ToggleGroupType = "single"
	// ToggleGroupMultiple allows any number of items in the group to be pressed independently.
	ToggleGroupMultiple ToggleGroupType = "multiple"
)

// Valid indicates if t is any of the valid values for ToggleGroupType
func (t ToggleGroupType) Valid() bool {
	switch t {
	case
		ToggleGroupSingle,
		ToggleGroupMultiple:
		return true
	}
	return false
}

// Validate returns an error if t is none of the valid values for ToggleGroupType
func (t ToggleGroupType) Validate() error {
	if !t.Valid() {
		return fmt.Errorf("invalid value %#v for type shadcn.ToggleGroupType", t)
	}
	return nil
}

// ValidOr returns t if it is any of the valid values for ToggleGroupType, else defaultVal
func (t ToggleGroupType) ValidOr(defaultVal ToggleGroupType) ToggleGroupType {
	if t.Valid() {
		return t
	}
	return defaultVal
}

// Enums returns all valid values for ToggleGroupType
func (ToggleGroupType) Enums() []ToggleGroupType {
	return []ToggleGroupType{
		ToggleGroupSingle,
		ToggleGroupMultiple,
	}
}

// EnumStrings returns all valid values for ToggleGroupType as strings
func (ToggleGroupType) EnumStrings() []string {
	return []string{
		"single",
		"multiple",
	}
}

// String implements the fmt.Stringer interface for ToggleGroupType
func (t ToggleGroupType) String() string {
	return string(t)
}

// toggleGroupClickScript is the once-emitted client function that drives
// item presses. It reads the parent group's data-type at click time so the
// same handler covers both modes: in single mode it clears every sibling's
// aria-pressed and sets this one; in multiple mode it flips this one in place.
// Items opt out by passing any hx-* attribute (see [ToggleGroupItem]) — then
// htmx drives the state change instead.
const toggleGroupClickScript = /*js*/ `if(!window.toggleGroupClick){window.toggleGroupClick=function(btn){var g=btn.closest('[data-slot="toggle-group"]');if(!g)return;if(g.getAttribute('data-type')==='single'){g.querySelectorAll('[data-slot="toggle-group-item"]').forEach(function(b){if(b.closest('[data-slot="toggle-group"]')===g)b.setAttribute('aria-pressed','false');});btn.setAttribute('aria-pressed','true');}else{btn.setAttribute('aria-pressed',btn.getAttribute('aria-pressed')==='true'?'false':'true');}};}`

// ToggleGroup renders a shadcn/ui toggle group as a <div role="group">. id is
// a stable identifier (validated) used as the data-toggle-group attribute that
// the shared toggleGroupClick script targets via Element.closest. variant and
// size are reused by [ToggleGroupItem]; an empty or unknown value resolves to
// the default. An empty or unknown groupType resolves to single: Radix has no
// implicit default, but a single-mode group is the more common shadcn use.
//
// The group emits its variant/size as data-variant / data-size so shadcn's
// data-[variant=outline]:* selectors (carried on both the root and the items)
// continue to match. The toggleGroupClick script is appended once per group
// instance, guarded with if(!window.toggleGroupClick).
func ToggleGroup(groupType ToggleGroupType, variant ToggleVariant, size ToggleSize, id string, attribsChildren ...any) *mx.Element {
	if err := validateID(id); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Div(append(slices.Clip(attribsChildren), html.ScriptJS(toggleGroupClickScript))...)
	if e.AttribIndex("role") < 0 {
		e.Attribs = append(e.Attribs, html.Role("group"))
	}
	if e.AttribIndex("data-orientation") < 0 {
		e.Attribs = append(e.Attribs, ToggleGroupHorizontal)
	}
	var spacingAttr mx.Attrib
	for i := len(e.Attribs) - 1; i >= 0; i-- {
		a := e.Attribs[i]
		if !mx.IsNilAttrib(a) && a.AttribName() == "data-spacing" {
			spacingAttr = a
			break
		}
	}
	if spacingAttr == nil {
		e.Attribs = append(e.Attribs, ToggleGroupSpacing(0))
	} else {
		switch s := spacingAttr.(type) {
		case mx.Attribute, mx.ConstAttrib:
			if v, err := s.AttribValue(context.Background()); err == nil {
				if n, err := strconv.Atoi(v); err == nil && n > 0 {
					mergeStyle(e, "--gap: "+strconv.Itoa(n))
				}
			}
		case mx.ErrAttrib:
			// Deferred error will be reported by Element.Render.
		default:
			mergeStyleFunc(e, func(ctx context.Context) (string, error) {
				v, err := spacingAttr.AttribValue(ctx)
				if err != nil {
					return "", err
				}
				n, err := strconv.Atoi(v)
				if err == nil && n > 0 {
					return "--gap: " + strconv.Itoa(n), nil
				}
				return "--gap: 0", nil
			})
		}
	}
	e.Attribs = append(e.Attribs,
		html.DataAttr("type", string(groupType.ValidOr(ToggleGroupSingle))),
		html.DataAttr("variant", string(variant.ValidOr(ToggleDefault))),
		html.DataAttr("size", string(size.ValidOr(ToggleSizeDefault))),
		html.DataAttr("toggle-group", id),
	)
	return StyleSlot(e, "toggle-group",
		"group/toggle-group flex w-fit flex-row items-center [--gap:0] gap-[--spacing(var(--gap))] rounded-md data-[spacing=0]:data-[variant=outline]:shadow-xs data-[orientation=vertical]:flex-col data-[orientation=vertical]:items-stretch")
}

// toggleGroupItemJoinClasses are the join classes shadcn applies on top of
// toggleVariants() for items in a ToggleGroup. When the enclosing group has
// data-spacing="0" (the default), items pack together along the group's
// orientation; with positive spacing ([ToggleGroupSpacing]), each item keeps
// its own rounded corners, borders, and shadow. first-of-type/last-of-type
// replace upstream's first:/last: because ToggleGroup appends its inline
// <script> as the last child of the container, which would otherwise prevent
// the last <button> from matching :last-child.
const toggleGroupItemJoinClasses = "min-w-0 flex-1 shrink-0 focus:z-10 focus-visible:z-10 " +
	"group-data-[spacing=0]/toggle-group:shadow-none group-data-[spacing=0]/toggle-group:rounded-none group-data-[spacing=0]/toggle-group:px-2 group-data-[spacing=0]/toggle-group:has-data-[icon=inline-end]:pr-1.5 group-data-[spacing=0]/toggle-group:has-data-[icon=inline-start]:pl-1.5 " +
	"group-data-[orientation=horizontal]/toggle-group:group-data-[spacing=0]/toggle-group:first-of-type:rounded-l-md group-data-[orientation=horizontal]/toggle-group:group-data-[spacing=0]/toggle-group:last-of-type:rounded-r-md " +
	"group-data-[orientation=vertical]/toggle-group:group-data-[spacing=0]/toggle-group:first-of-type:rounded-t-md group-data-[orientation=vertical]/toggle-group:group-data-[spacing=0]/toggle-group:last-of-type:rounded-b-md " +
	"group-data-[orientation=horizontal]/toggle-group:group-data-[spacing=0]/toggle-group:data-[variant=outline]:border-l-0 group-data-[orientation=horizontal]/toggle-group:group-data-[spacing=0]/toggle-group:data-[variant=outline]:first-of-type:border-l " +
	"group-data-[orientation=vertical]/toggle-group:group-data-[spacing=0]/toggle-group:data-[variant=outline]:border-t-0 group-data-[orientation=vertical]/toggle-group:group-data-[spacing=0]/toggle-group:data-[variant=outline]:first-of-type:border-t"

// ToggleGroupItem renders one item in a [ToggleGroup] as a <button>, styled
// with [ToggleClasses] plus join classes. groupID must match the [ToggleGroup]
// id (validated; emitted as data-toggle-group on the item too, for symmetry
// and CSS targeting). value identifies this item.
//
// variant and size should match the [ToggleGroup]'s — shadcn's React context
// flows them down; in this port the caller passes them explicitly. Both may be
// "" for the default.
//
// Defaults (overridable): type="button", aria-pressed="false", data-variant,
// data-size, data-toggle-group-value, data-toggle-group. When no caller
// onclick and no htmx attribute are present, ToggleGroupItem adds a default
// onclick that calls the shared toggleGroupClick(this); pass any hx.*
// attribute (e.g. hx.Post(...)) to drive the press server-side instead.
func ToggleGroupItem(groupID, value string, variant ToggleVariant, size ToggleSize, attribsChildren ...any) *mx.Element {
	if err := validateID(groupID); err != nil {
		return mx.NewErrElement(err)
	}
	e := html.Button(attribsChildren...)
	if e.AttribIndex("type") < 0 {
		e.Attribs = append(e.Attribs, html.Type("button"))
	}
	if e.AttribIndex("aria-pressed") < 0 {
		e.Attribs = append(e.Attribs, html.Attrib("aria-pressed", "false"))
	}
	e.Attribs = append(e.Attribs,
		html.DataAttr("variant", string(variant.ValidOr(ToggleDefault))),
		html.DataAttr("size", string(size.ValidOr(ToggleSizeDefault))),
		html.DataAttr("toggle-group", groupID),
		html.DataAttr("toggle-group-value", value),
	)
	if e.AttribIndex("onclick") < 0 && !hasHX(e) {
		e.Attribs = append(e.Attribs, html.OnClick("toggleGroupClick(this)"))
	}
	return StyleSlot(e, "toggle-group-item", Cn(ToggleClasses(variant, size), toggleGroupItemJoinClasses))
}
