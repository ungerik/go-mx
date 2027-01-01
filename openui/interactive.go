//go:generate go -C ../tools tool go-enum ../openui/$GOFILE

package openui

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"sync"
	"time"

	oui "github.com/Aniket-508/openui-go/openui-lang"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// Interactive returns the library of [Display] with buttons, forms and inputs.
// Without a [Handler], inputs and buttons are disabled. A button that only
// opens an allowed URL becomes a plain link once the program is complete.
//
// An @OpenUrl of a program opens nothing until [Library.WithURLs] allows URLs.
var Interactive = sync.OnceValue(func() *Library {
	lib, err := NewLibrary("Stack", InteractiveComponents()...)
	if err != nil {
		panic(err) // the components are fixed, and tested
	}
	return lib
})

// InteractiveComponents returns the components of [Interactive], to build a
// library that adds some, leaves some out or replaces some.
func InteractiveComponents() []Component {
	return append(DisplayComponents(),
		Define("Button", `Button. Without an action it sends its label to you. variant: "primary" (default) for the main action, "secondary" or "tertiary" for others. In a Form, a primary button that sends something checks the rules of the inputs first`, renderButton),
		Define("Buttons", "Row of Buttons that belong together", renderButtons),
		Define("Form", `Inputs that are filled in together. name identifies it. buttons is a Buttons whose primary button sends the form: its message reaches you with the values of all inputs in the Form, by name, so never repeat them in the message`, renderForm),
		Define("FormControl", "Input with its label and an optional hint. Every input in a Form is inside of one", renderFormControl),
		Define("Input", `Single line of text. value is the initial text, or a $variable to use the text elsewhere in the interface while the user types. rules are only checked in a Form`, renderInput),
		Define("TextArea", "Text of several lines", renderTextArea),
		Define("Select", "Choice of one option from a menu, for more than about five options. value is the value of an item", renderSelect),
		DefineData[selectItemProps]("SelectItem", "Option of a Select. value is what you receive, label what the user sees"),
		Define("RadioGroup", "Choice of one option from a short list that is visible at once. value is the value of an item", renderRadioGroup),
		DefineData[radioItemProps]("RadioItem", "Option of a RadioGroup. value is what you receive"),
		Define("CheckBoxGroup", `Choice of any number of options. value says which are on, by their names: {news: true}`, renderCheckBoxGroup),
		DefineData[checkBoxItemProps]("CheckBoxItem", "Option of a CheckBoxGroup. name is what you receive"),
		Define("SwitchGroup", `Settings that are on or off. value says which are on, by their names: {news: true}`, renderSwitchGroup),
		DefineData[switchItemProps]("SwitchItem", "Setting of a SwitchGroup. name is what you receive"),
		Define("Slider", "Choice of a number in a range, when the exact value does not matter much", renderSlider),
		Define("DatePicker", "Choice of a day. value is a date such as 2026-03-31", renderDatePicker),
	)
}

type buttonVariant string //#enum

const (
	buttonPrimary   buttonVariant = "primary"
	buttonSecondary buttonVariant = "secondary"
	buttonTertiary  buttonVariant = "tertiary"
)

// Valid indicates if b is any of the valid values for buttonVariant
func (b buttonVariant) Valid() bool {
	switch b {
	case
		buttonPrimary,
		buttonSecondary,
		buttonTertiary:
		return true
	}
	return false
}

// Validate returns an error if b is none of the valid values for buttonVariant
func (b buttonVariant) Validate() error {
	if !b.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.buttonVariant", b)
	}
	return nil
}

// ValidOr returns b if it is any of the valid values for buttonVariant, else defaultVal
func (b buttonVariant) ValidOr(defaultVal buttonVariant) buttonVariant {
	if b.Valid() {
		return b
	}
	return defaultVal
}

// Enums returns all valid values for buttonVariant
func (buttonVariant) Enums() []buttonVariant {
	return []buttonVariant{
		buttonPrimary,
		buttonSecondary,
		buttonTertiary,
	}
}

// EnumStrings returns all valid values for buttonVariant as strings
func (buttonVariant) EnumStrings() []string {
	return []string{
		"primary",
		"secondary",
		"tertiary",
	}
}

// String implements the fmt.Stringer interface for buttonVariant
func (b buttonVariant) String() string {
	return string(b)
}

type buttonType string //#enum

const (
	buttonNormal      buttonType = "normal"
	buttonDestructive buttonType = "destructive"
)

// Valid indicates if b is any of the valid values for buttonType
func (b buttonType) Valid() bool {
	switch b {
	case
		buttonNormal,
		buttonDestructive:
		return true
	}
	return false
}

// Validate returns an error if b is none of the valid values for buttonType
func (b buttonType) Validate() error {
	if !b.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.buttonType", b)
	}
	return nil
}

// ValidOr returns b if it is any of the valid values for buttonType, else defaultVal
func (b buttonType) ValidOr(defaultVal buttonType) buttonType {
	if b.Valid() {
		return b
	}
	return defaultVal
}

// Enums returns all valid values for buttonType
func (buttonType) Enums() []buttonType {
	return []buttonType{
		buttonNormal,
		buttonDestructive,
	}
}

// EnumStrings returns all valid values for buttonType as strings
func (buttonType) EnumStrings() []string {
	return []string{
		"normal",
		"destructive",
	}
}

// String implements the fmt.Stringer interface for buttonType
func (b buttonType) String() string {
	return string(b)
}

type buttonSize string //#enum

const (
	buttonExtraSmall buttonSize = "extra-small"
	buttonSmall      buttonSize = "small"
	buttonMedium     buttonSize = "medium"
	buttonLarge      buttonSize = "large"
)

// Valid indicates if b is any of the valid values for buttonSize
func (b buttonSize) Valid() bool {
	switch b {
	case
		buttonExtraSmall,
		buttonSmall,
		buttonMedium,
		buttonLarge:
		return true
	}
	return false
}

// Validate returns an error if b is none of the valid values for buttonSize
func (b buttonSize) Validate() error {
	if !b.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.buttonSize", b)
	}
	return nil
}

// ValidOr returns b if it is any of the valid values for buttonSize, else defaultVal
func (b buttonSize) ValidOr(defaultVal buttonSize) buttonSize {
	if b.Valid() {
		return b
	}
	return defaultVal
}

// Enums returns all valid values for buttonSize
func (buttonSize) Enums() []buttonSize {
	return []buttonSize{
		buttonExtraSmall,
		buttonSmall,
		buttonMedium,
		buttonLarge,
	}
}

// EnumStrings returns all valid values for buttonSize as strings
func (buttonSize) EnumStrings() []string {
	return []string{
		"extra-small",
		"small",
		"medium",
		"large",
	}
}

// String implements the fmt.Stringer interface for buttonSize
func (b buttonSize) String() string {
	return string(b)
}

type buttonProps struct {
	Label   string        `openui:"label"`
	Action  Action        `openui:"action,optional"`
	Variant buttonVariant `openui:"variant,optional"`
	Type    buttonType    `openui:"type,optional"`
	Size    buttonSize    `openui:"size,optional"`
}

func renderButton(p buttonProps) mx.Component {
	variant := shadcn.ButtonDefault
	switch {
	case p.Type == buttonDestructive:
		variant = shadcn.ButtonDestructive
	case p.Variant == buttonSecondary:
		variant = shadcn.ButtonSecondary
	case p.Variant == buttonTertiary:
		variant = shadcn.ButtonGhost
	}
	size, minHeight := shadcn.SizeDefault, "min-h-9"
	switch p.Size {
	case buttonExtraSmall:
		size, minHeight = shadcn.SizeXS, "min-h-6"
	case buttonSmall:
		size, minHeight = shadcn.SizeSM, "min-h-8"
	case buttonLarge:
		size, minHeight = shadcn.SizeLG, "min-h-10"
	}
	// A label can be long, and a button does not wrap by itself.
	wrap := "h-auto max-w-full py-1 whitespace-normal " + minHeight
	if href, ok := p.Action.Link(); ok {
		return shadcn.StyleSlot(
			html.A(html.HRef(href), html.TargetBlank, html.Rel("noopener", "noreferrer"), p.Label),
			"button",
			shadcn.Cn(shadcn.ButtonClasses(variant, size), wrap),
		)
	}
	return shadcn.Button(variant, size, p.Action.Attribs(), html.Class(wrap), p.Label)
}

type buttonsProps struct {
	Buttons   mx.Components `openui:"buttons"`
	Direction direction     `openui:"direction,optional"`
}

func renderButtons(p buttonsProps) mx.Component {
	classes := "flex flex-row flex-wrap gap-2"
	if p.Direction == directionColumn {
		classes = "flex flex-col items-stretch gap-2"
	}
	return shadcn.StyleSlot(html.Div(p.Buttons), "buttons", classes)
}

type formProps struct {
	Name    string        `openui:"name"`
	Buttons mx.Component  `openui:"buttons"`
	Fields  mx.Components `openui:"fields,optional"`
}

// renderForm does not use a <form>: what the browser sends is up to the
// script, and the interface can be inside of a form of the page.
func renderForm(p formProps) mx.Component {
	return shadcn.StyleSlot(html.Div(html.Role("group"), p.Fields, p.Buttons), "form", "flex w-full flex-col gap-6")
}

type formControlProps struct {
	Label string  `openui:"label"`
	Input Control `openui:"input"`
	Hint  string  `openui:"hint,optional"`
}

func renderFormControl(p formControlProps) mx.Component {
	label := mx.Components{mx.Text(p.Label)}
	if p.Input.Required {
		label = append(label, html.Span(html.Attrib("aria-hidden", "true"), html.Class("text-destructive"), "*"))
	}
	var title mx.Component
	if p.Input.Group {
		title = shadcn.FieldTitle(html.ID(p.Input.LabelID()), label)
	} else {
		title = shadcn.FieldLabelFor(p.Input.ID, html.ID(p.Input.LabelID()), label)
	}
	field := shadcn.Field(shadcn.FieldVertical, title, p.Input.Component)
	if p.Hint != "" {
		field.Children = append(field.Children, shadcn.FieldDescription(html.ID(p.Input.HintID()), p.Hint))
	}
	if p.Input.Error != "" {
		field.Attribs = append(field.Attribs, html.DataAttr("invalid", "true"))
		field.Children = append(field.Children, shadcn.FieldError(html.ID(p.Input.ErrorID()), p.Input.Error))
	}
	return field
}

// withError returns input with the message of the rule its value breaks, which
// only an input outside of a FormControl shows itself.
func withError[T FieldValue](f Field[T], input mx.Component) mx.Component {
	message := f.Error()
	if message == "" {
		return input
	}
	return html.DivClass("flex w-full flex-col gap-2", input, shadcn.FieldError(html.ID(f.ErrorID()), message))
}

// inputType has no password: an interface a model wrote is not the place to ask
// for one.
type inputType string //#enum

const (
	inputText   inputType = "text"
	inputEmail  inputType = "email"
	inputNumber inputType = "number"
	inputURL    inputType = "url"
)

// Valid indicates if i is any of the valid values for inputType
func (i inputType) Valid() bool {
	switch i {
	case
		inputText,
		inputEmail,
		inputNumber,
		inputURL:
		return true
	}
	return false
}

// Validate returns an error if i is none of the valid values for inputType
func (i inputType) Validate() error {
	if !i.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.inputType", i)
	}
	return nil
}

// ValidOr returns i if it is any of the valid values for inputType, else defaultVal
func (i inputType) ValidOr(defaultVal inputType) inputType {
	if i.Valid() {
		return i
	}
	return defaultVal
}

// Enums returns all valid values for inputType
func (inputType) Enums() []inputType {
	return []inputType{
		inputText,
		inputEmail,
		inputNumber,
		inputURL,
	}
}

// EnumStrings returns all valid values for inputType as strings
func (inputType) EnumStrings() []string {
	return []string{
		"text",
		"email",
		"number",
		"url",
	}
}

// String implements the fmt.Stringer interface for inputType
func (i inputType) String() string {
	return string(i)
}

type inputProps struct {
	Name        string        `openui:"name"`
	Placeholder string        `openui:"placeholder,optional"`
	Type        inputType     `openui:"type,optional"`
	Rules       Rules         `openui:"rules,optional"`
	Value       Field[string] `openui:"value,optional"`
}

// htmlNumber matches what an <input type="number"> can show.
var htmlNumber = regexp.MustCompile(`^-?([0-9]+(\.[0-9]+)?|\.[0-9]+)([eE][-+]?[0-9]+)?$`)

func renderInput(p inputProps) mx.Component {
	value := p.Value.Value()
	if p.Type == inputNumber && value != "" && !htmlNumber.MatchString(value) {
		value = "" // as the browser shows it
		p.Value.shows(oui.String(""))
	}
	attribs := append(p.Value.Attribs(),
		html.Type(string(p.Type.ValidOr(inputText))),
		html.Value(value),
		// The names are the model's, and mean nothing to the browser.
		html.AutoCompleteOff,
	)
	if p.Type == inputNumber {
		attribs = append(attribs, html.Step("any"))
	}
	if p.Placeholder != "" {
		attribs = append(attribs, html.Placeholder(p.Placeholder))
	}
	return withError(p.Value, shadcn.Input(attribs...))
}

type textAreaProps struct {
	Name        string        `openui:"name"`
	Placeholder string        `openui:"placeholder,optional"`
	Rows        float64       `openui:"rows,optional"`
	Rules       Rules         `openui:"rules,optional"`
	Value       Field[string] `openui:"value,optional"`
}

func renderTextArea(p textAreaProps) mx.Component {
	attribs := append(p.Value.Attribs(), html.Rows(int(min(max(cmp.Or(p.Rows, 3), 1), 30))))
	if p.Placeholder != "" {
		attribs = append(attribs, html.Placeholder(p.Placeholder))
	}
	// The browser drops a line break at the beginning of a <textarea>.
	return withError(p.Value, shadcn.Textarea(attribs, "\n"+p.Value.Value()))
}

type selectItemProps struct {
	Value string `openui:"value"`
	Label string `openui:"label"`
}

type selectProps struct {
	Name        string            `openui:"name"`
	Items       []selectItemProps `openui:"items"`
	Placeholder string            `openui:"placeholder,optional"`
	Rules       Rules             `openui:"rules,optional"`
	Value       Field[string]     `openui:"value,optional"`
}

func renderSelect(p selectProps) mx.Component {
	var options mx.Components
	values := make([]string, len(p.Items))
	known := false
	for i, item := range p.Items {
		values[i] = item.Value
		attribs := []mx.Attrib{html.Value(item.Value)}
		if p.Value.IsSet() && item.Value == p.Value.Value() && !known {
			attribs = append(attribs, html.Selected)
			known = true
		}
		options = append(options, shadcn.NativeSelectOption(item.Value, attribs, item.Label))
	}
	p.Value.Choices(values...)
	attribs := []mx.Attrib{html.Value("")}
	if !known {
		attribs = append(attribs, html.Selected)
	}
	if p.Value.Required() {
		attribs = append(attribs, html.Disabled)
	}
	caption := mx.ComponentFunc(func(ctx context.Context, w mx.Writer) error {
		return mx.Text(cmp.Or(p.Placeholder, LabelsFromContext(ctx).Choose)).Render(ctx, w)
	})
	options = append(mx.Components{shadcn.NativeSelectOption("", attribs, caption)}, options...)
	return withError(p.Value, shadcn.NativeSelect("", p.Value.Attribs(), options))
}

type radioItemProps struct {
	Label       string `openui:"label"`
	Description string `openui:"description"`
	Value       string `openui:"value"`
}

type radioGroupProps struct {
	Name  string           `openui:"name"`
	Items []radioItemProps `openui:"items"`
	Rules Rules            `openui:"rules,optional"`
	Value Field[string]    `openui:"value,optional"`
}

func renderRadioGroup(p radioGroupProps) mx.Component {
	var options mx.Components
	values := make([]string, len(p.Items))
	for i, item := range p.Items {
		values[i] = item.Value
		input := shadcn.RadioGroupItem(p.Value.Name(), item.Value, p.Value.OptionAttribs(item.Value)...)
		options = append(options, option(input, p.Value.OptionID(item.Value), item.Label, item.Description))
	}
	p.Value.Choices(values...)
	return withError(p.Value, shadcn.RadioGroup(p.Value.Name(), p.Value.GroupAttribs(), options))
}

// option returns a radio button, checkbox or switch with its label.
func option(input mx.Component, id, label, description string) mx.Component {
	if description == "" {
		return shadcn.Field(shadcn.FieldHorizontal, input, shadcn.FieldLabelFor(id, html.Class("font-normal"), label))
	}
	return shadcn.Field(shadcn.FieldHorizontal, input,
		shadcn.FieldContent(shadcn.FieldLabelFor(id, label), shadcn.FieldDescription(description)),
	)
}

type checkBoxItemProps struct {
	Label       string `openui:"label"`
	Description string `openui:"description"`
	Name        string `openui:"name"`
}

type checkBoxGroupProps struct {
	Name  string                 `openui:"name"`
	Items []checkBoxItemProps    `openui:"items"`
	Rules Rules                  `openui:"rules,optional"`
	Value Field[map[string]bool] `openui:"value,optional"`
}

func renderCheckBoxGroup(p checkBoxGroupProps) mx.Component {
	var options mx.Components
	names := make([]string, len(p.Items))
	for i, item := range p.Items {
		names[i] = item.Name
		input := shadcn.Checkbox(p.Value.OptionAttribs(item.Name)...)
		options = append(options, option(input, p.Value.OptionID(item.Name), item.Label, item.Description))
	}
	return optionGroup(p.Value, "checkbox-group", names, options)
}

type switchItemProps struct {
	Label       string `openui:"label"`
	Description string `openui:"description"`
	Name        string `openui:"name"`
}

type switchGroupProps struct {
	Name  string                 `openui:"name"`
	Items []switchItemProps      `openui:"items"`
	Value Field[map[string]bool] `openui:"value,optional"`
}

func renderSwitchGroup(p switchGroupProps) mx.Component {
	var options mx.Components
	names := make([]string, len(p.Items))
	for i, item := range p.Items {
		names[i] = item.Name
		input := shadcn.Switch(p.Value.OptionAttribs(item.Name)...)
		options = append(options, option(input, p.Value.OptionID(item.Name), item.Label, item.Description))
	}
	return optionGroup(p.Value, "switch-group", names, options)
}

func optionGroup(f Field[map[string]bool], slot string, names []string, options mx.Components) mx.Component {
	f.Choices(names...)
	return withError(f, shadcn.StyleSlot(html.Div(html.Role("group"), f.GroupAttribs(), options), slot, "grid w-full gap-3"))
}

type sliderProps struct {
	Name  string         `openui:"name"`
	Min   float64        `openui:"min"`
	Max   float64        `openui:"max"`
	Step  float64        `openui:"step,optional"`
	Rules Rules          `openui:"rules,optional"`
	Value Field[float64] `openui:"value,optional"`
}

func renderSlider(p sliderProps) mx.Component {
	if p.Max <= p.Min {
		return mx.NewErrElement(mx.FormMessage("max has to be greater than min"))
	}
	if p.Step <= 0 {
		p.Step = 1
		if p.Max-p.Min <= 1 {
			p.Step = (p.Max - p.Min) / 100
		}
	}
	value, shown := p.Min, "–"
	if p.Value.IsSet() {
		value = onSlider(p.Value.Value(), p.Min, p.Max, p.Step)
		if value != p.Value.Value() {
			p.Value.shows(oui.Number(value))
		}
		shown = strconv.FormatFloat(value, 'f', -1, 64)
	}
	return withError(p.Value, html.DivClass("flex w-full items-center gap-3",
		shadcn.Slider(p.Min, p.Max, p.Step, []float64{value}, cmp.Or(p.Value.Name(), "slider"), p.Value.Attribs()),
		// The screen reader announces the value of the slider itself.
		html.Span(html.Attrib("aria-hidden", "true"), html.Class("min-w-8 text-right text-sm tabular-nums"), shown),
	))
}

// onSlider returns the value nearest to v that a slider can have.
func onSlider(v, lowest, highest, step float64) float64 {
	v = min(max(v, lowest), highest)
	steps := math.Round((v - lowest) / step)
	if lowest+steps*step > highest+step*1e-9 {
		steps--
	}
	on := lowest + steps*step
	if math.Abs(on-v) <= step*1e-9 {
		return v
	}
	// Without the noise of the multiplication, such as 0.30000000000000004.
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(on, 'g', 12, 64), 64)
	if err != nil {
		return on
	}
	return min(max(rounded, lowest), highest)
}

type datePickerProps struct {
	Name  string        `openui:"name"`
	Rules Rules         `openui:"rules,optional"`
	Value Field[string] `openui:"value,optional"`
}

func renderDatePicker(p datePickerProps) mx.Component {
	value := p.Value.Value()
	if _, err := time.Parse(time.DateOnly, value); value != "" && err != nil {
		value = "" // as the browser shows it
		p.Value.shows(oui.String(""))
	}
	return withError(p.Value, shadcn.Input(append(p.Value.Attribs(),
		html.Type("date"),
		html.Value(value),
		html.Class("w-fit"),
	)...))
}
