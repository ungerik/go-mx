//go:generate go -C ../tools tool go-enum ../openui/$GOFILE

package openui

import (
	"cmp"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"unger.software/go-mx"
	"unger.software/go-mx/html"
	"unger.software/go-mx/shadcn"
)

// Display returns the library of display components: text, cards, callouts,
// tags, tables and charts, laid out by nested stacks. Stack is its root.
//
// The components are built on the shadcn package, so the page needs its theme
// and a Tailwind CSS build that also scans this package.
var Display = sync.OnceValue(func() *Library {
	lib, err := NewLibrary("Stack", DisplayComponents()...)
	if err != nil {
		panic(err) // the components are fixed, and tested
	}
	return lib
})

// DisplayComponents returns the components of [Display], to build a library
// that adds some, leaves some out or replaces some.
func DisplayComponents() []Component {
	return []Component{
		Define("Stack", `Lays out its children in a column (the default) or a row. For a grid of cards use direction "row" with wrap true`, renderStack),
		Define("Card", `Framed container that groups what belongs together, usually starting with a CardHeader. variant: "card" (default), "sunk" (recessed) or "clear" (no frame)`, renderCard),
		Define("CardHeader", "Title of a card or section, with an optional subtitle", renderCardHeader),
		Define("TextContent", `Paragraph of plain text. It cannot format single words, so never write Markdown in it: asterisks and backticks would stay visible. Use size "small-heavy" for a paragraph in bold and "large-heavy" for a headline or a key figure`, renderTextContent),
		Define("Callout", "Highlighted note. The title has to say what it is about, since the variant only sets the color", renderCallout),
		Define("TagBlock", "Row of short labels", renderTagBlock),
		Define("Separator", "Horizontal line between sections", renderSeparator),
		Define("Table", "Data table. Every row has one cell per column, null for an empty one", renderTable),
		DefineData[columnProps]("Col", `Column of a Table. type "number" aligns its cells to the right`),
		Define("BarChart", "Vertical bars that compare values across categories. Every series has one value per label", renderBarChart),
		Define("LineChart", "Lines that show a trend over ordered labels such as months. Every series has one value per label", renderLineChart),
		Define("AreaChart", "Filled areas that show volume over ordered labels. Every series has one value per label", renderAreaChart),
		Define("RadarChart", "Compares a few series over three or more dimensions, the labels", renderRadarChart),
		DefineData[seriesProps]("Series", "Named values of a chart. Use null for a value that is missing or unknown, never 0: the chart shows a gap and the label stays"),
		Define("PieChart", "Parts of a whole, for up to about six slices", renderPieChart),
		Define("RadialChart", "Rings that each show a percentage, such as progress towards a goal. A full ring is 100, or max for values that are not percentages", renderRadialChart),
		DefineData[sliceProps]("Slice", "Named value of a PieChart or RadialChart, not negative"),
	}
}

type direction string //#enum

const (
	directionColumn direction = "column"
	directionRow    direction = "row"
)

// Valid indicates if d is any of the valid values for direction
func (d direction) Valid() bool {
	switch d {
	case
		directionColumn,
		directionRow:
		return true
	}
	return false
}

// Validate returns an error if d is none of the valid values for direction
func (d direction) Validate() error {
	if !d.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.direction", d)
	}
	return nil
}

// ValidOr returns d if it is any of the valid values for direction, else defaultVal
func (d direction) ValidOr(defaultVal direction) direction {
	if d.Valid() {
		return d
	}
	return defaultVal
}

// Enums returns all valid values for direction
func (direction) Enums() []direction {
	return []direction{
		directionColumn,
		directionRow,
	}
}

// EnumStrings returns all valid values for direction as strings
func (direction) EnumStrings() []string {
	return []string{
		"column",
		"row",
	}
}

// String implements the fmt.Stringer interface for direction
func (d direction) String() string {
	return string(d)
}

type gapSize string //#enum

const (
	gapNone gapSize = "none"
	gapXS   gapSize = "xs"
	gapS    gapSize = "s"
	gapM    gapSize = "m"
	gapL    gapSize = "l"
	gapXL   gapSize = "xl"
)

// Valid indicates if g is any of the valid values for gapSize
func (g gapSize) Valid() bool {
	switch g {
	case
		gapNone,
		gapXS,
		gapS,
		gapM,
		gapL,
		gapXL:
		return true
	}
	return false
}

// Validate returns an error if g is none of the valid values for gapSize
func (g gapSize) Validate() error {
	if !g.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.gapSize", g)
	}
	return nil
}

// ValidOr returns g if it is any of the valid values for gapSize, else defaultVal
func (g gapSize) ValidOr(defaultVal gapSize) gapSize {
	if g.Valid() {
		return g
	}
	return defaultVal
}

// Enums returns all valid values for gapSize
func (gapSize) Enums() []gapSize {
	return []gapSize{
		gapNone,
		gapXS,
		gapS,
		gapM,
		gapL,
		gapXL,
	}
}

// EnumStrings returns all valid values for gapSize as strings
func (gapSize) EnumStrings() []string {
	return []string{
		"none",
		"xs",
		"s",
		"m",
		"l",
		"xl",
	}
}

// String implements the fmt.Stringer interface for gapSize
func (g gapSize) String() string {
	return string(g)
}

type alignment string //#enum

const (
	alignStart    alignment = "start"
	alignCenter   alignment = "center"
	alignEnd      alignment = "end"
	alignStretch  alignment = "stretch"
	alignBaseline alignment = "baseline"
)

// Valid indicates if a is any of the valid values for alignment
func (a alignment) Valid() bool {
	switch a {
	case
		alignStart,
		alignCenter,
		alignEnd,
		alignStretch,
		alignBaseline:
		return true
	}
	return false
}

// Validate returns an error if a is none of the valid values for alignment
func (a alignment) Validate() error {
	if !a.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.alignment", a)
	}
	return nil
}

// ValidOr returns a if it is any of the valid values for alignment, else defaultVal
func (a alignment) ValidOr(defaultVal alignment) alignment {
	if a.Valid() {
		return a
	}
	return defaultVal
}

// Enums returns all valid values for alignment
func (alignment) Enums() []alignment {
	return []alignment{
		alignStart,
		alignCenter,
		alignEnd,
		alignStretch,
		alignBaseline,
	}
}

// EnumStrings returns all valid values for alignment as strings
func (alignment) EnumStrings() []string {
	return []string{
		"start",
		"center",
		"end",
		"stretch",
		"baseline",
	}
}

// String implements the fmt.Stringer interface for alignment
func (a alignment) String() string {
	return string(a)
}

type distribution string //#enum

const (
	distributeStart   distribution = "start"
	distributeCenter  distribution = "center"
	distributeEnd     distribution = "end"
	distributeBetween distribution = "between"
)

// Valid indicates if d is any of the valid values for distribution
func (d distribution) Valid() bool {
	switch d {
	case
		distributeStart,
		distributeCenter,
		distributeEnd,
		distributeBetween:
		return true
	}
	return false
}

// Validate returns an error if d is none of the valid values for distribution
func (d distribution) Validate() error {
	if !d.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.distribution", d)
	}
	return nil
}

// ValidOr returns d if it is any of the valid values for distribution, else defaultVal
func (d distribution) ValidOr(defaultVal distribution) distribution {
	if d.Valid() {
		return d
	}
	return defaultVal
}

// Enums returns all valid values for distribution
func (distribution) Enums() []distribution {
	return []distribution{
		distributeStart,
		distributeCenter,
		distributeEnd,
		distributeBetween,
	}
}

// EnumStrings returns all valid values for distribution as strings
func (distribution) EnumStrings() []string {
	return []string{
		"start",
		"center",
		"end",
		"between",
	}
}

// String implements the fmt.Stringer interface for distribution
func (d distribution) String() string {
	return string(d)
}

type stackProps struct {
	Children  mx.Components `openui:"children"`
	Direction direction     `openui:"direction,optional"`
	Gap       gapSize       `openui:"gap,optional"`
	Align     alignment     `openui:"align,optional"`
	Justify   distribution  `openui:"justify,optional"`
	Wrap      bool          `openui:"wrap,optional"`
}

// The class strings are complete literals, so that Tailwind finds them when it
// scans this file.
var (
	gapClasses = map[gapSize]string{
		gapNone: "gap-0",
		gapXS:   "gap-1",
		gapS:    "gap-2",
		gapM:    "gap-4",
		gapL:    "gap-6",
		gapXL:   "gap-8",
	}
	alignClasses = map[alignment]string{
		alignStart:    "items-start",
		alignCenter:   "items-center",
		alignEnd:      "items-end",
		alignStretch:  "items-stretch",
		alignBaseline: "items-baseline",
	}
	justifyClasses = map[distribution]string{
		distributeStart:   "justify-start",
		distributeCenter:  "justify-center",
		distributeEnd:     "justify-end",
		distributeBetween: "justify-between",
	}
)

func renderStack(p stackProps) mx.Component {
	classes := []any{"flex min-w-0", gapClasses[p.Gap.ValidOr(gapM)], alignClasses[p.Align], justifyClasses[p.Justify]}
	if p.Direction == directionRow {
		// Cards, charts, tables and nested stacks share the width of a row. A
		// row wraps on a phone, and where its cards and charts do not fit,
		// even when the model did not ask for it.
		classes = append(classes,
			"flex-row max-sm:flex-wrap has-[>[data-slot=card]]:flex-wrap has-[>[data-slot=chart]]:flex-wrap",
			"*:data-[slot=card]:min-w-56 *:data-[slot=card]:flex-1",
			"*:data-[slot=card]:has-data-[slot=chart]:min-w-72",
			"*:data-[slot=chart]:min-w-56 *:data-[slot=chart]:flex-1",
			"*:data-[slot=stack]:flex-1 *:data-[slot=narrow-table]:flex-1 *:data-[slot=wide-table]:flex-1",
			// What holds a table needs room, more for one of several
			// columns, so the row wraps where the screen does not have it.
			"has-data-[slot=narrow-table]:flex-wrap has-data-[slot=wide-table]:flex-wrap",
			"*:data-[slot=card]:has-data-[slot=wide-table]:min-w-[min(100%,24rem)]",
			"*:data-[slot=stack]:has-data-[slot=wide-table]:min-w-[min(100%,24rem)]",
			"*:data-[slot=wide-table]:min-w-[min(100%,24rem)]",
			"*:data-[slot=stack]:has-data-[slot=narrow-table]:min-w-[min(100%,16rem)]",
			"*:data-[slot=narrow-table]:min-w-[min(100%,16rem)]",
		)
	} else {
		// A table takes the width it is given and has none of its own, so
		// what holds one must not shrink to its content.
		classes = append(classes, "flex-col",
			"*:has-data-[slot=narrow-table]:w-full *:has-data-[slot=wide-table]:w-full",
		)
	}
	if p.Wrap {
		classes = append(classes, "flex-wrap")
	}
	return shadcn.StyleSlot(html.Div(p.Children), "stack", shadcn.Cn(classes...))
}

type cardVariant string //#enum

const (
	cardFramed cardVariant = "card"
	cardSunk   cardVariant = "sunk"
	cardClear  cardVariant = "clear"
)

// Valid indicates if c is any of the valid values for cardVariant
func (c cardVariant) Valid() bool {
	switch c {
	case
		cardFramed,
		cardSunk,
		cardClear:
		return true
	}
	return false
}

// Validate returns an error if c is none of the valid values for cardVariant
func (c cardVariant) Validate() error {
	if !c.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.cardVariant", c)
	}
	return nil
}

// ValidOr returns c if it is any of the valid values for cardVariant, else defaultVal
func (c cardVariant) ValidOr(defaultVal cardVariant) cardVariant {
	if c.Valid() {
		return c
	}
	return defaultVal
}

// Enums returns all valid values for cardVariant
func (cardVariant) Enums() []cardVariant {
	return []cardVariant{
		cardFramed,
		cardSunk,
		cardClear,
	}
}

// EnumStrings returns all valid values for cardVariant as strings
func (cardVariant) EnumStrings() []string {
	return []string{
		"card",
		"sunk",
		"clear",
	}
}

// String implements the fmt.Stringer interface for cardVariant
func (c cardVariant) String() string {
	return string(c)
}

type cardProps struct {
	Children mx.Components `openui:"children"`
	Variant  cardVariant   `openui:"variant,optional"`
}

func renderCard(p cardProps) mx.Component {
	class := ""
	switch p.Variant {
	case cardSunk:
		class = "bg-muted shadow-none ring-0"
	case cardClear:
		class = "rounded-none bg-transparent shadow-none ring-0 [--card-spacing:0px]"
	}
	return shadcn.Card(html.Class(class),
		shadcn.CardContent(html.Class("flex min-w-0 flex-col gap-4"), p.Children),
	)
}

type cardHeaderProps struct {
	Title    string `openui:"title"`
	Subtitle string `openui:"subtitle,optional"`
}

func renderCardHeader(p cardHeaderProps) mx.Component {
	// The content of the card it is in already has the card's padding.
	return shadcn.CardHeader(html.Class("px-0"),
		shadcn.CardTitle(p.Title),
		mx.If(p.Subtitle != "", shadcn.CardDescription(p.Subtitle)),
	)
}

type textSize string //#enum

const (
	textSmall      textSize = "small"
	textDefault    textSize = "default"
	textLarge      textSize = "large"
	textSmallHeavy textSize = "small-heavy"
	textLargeHeavy textSize = "large-heavy"
)

// Valid indicates if t is any of the valid values for textSize
func (t textSize) Valid() bool {
	switch t {
	case
		textSmall,
		textDefault,
		textLarge,
		textSmallHeavy,
		textLargeHeavy:
		return true
	}
	return false
}

// Validate returns an error if t is none of the valid values for textSize
func (t textSize) Validate() error {
	if !t.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.textSize", t)
	}
	return nil
}

// ValidOr returns t if it is any of the valid values for textSize, else defaultVal
func (t textSize) ValidOr(defaultVal textSize) textSize {
	if t.Valid() {
		return t
	}
	return defaultVal
}

// Enums returns all valid values for textSize
func (textSize) Enums() []textSize {
	return []textSize{
		textSmall,
		textDefault,
		textLarge,
		textSmallHeavy,
		textLargeHeavy,
	}
}

// EnumStrings returns all valid values for textSize as strings
func (textSize) EnumStrings() []string {
	return []string{
		"small",
		"default",
		"large",
		"small-heavy",
		"large-heavy",
	}
}

// String implements the fmt.Stringer interface for textSize
func (t textSize) String() string {
	return string(t)
}

var textClasses = map[textSize]string{
	textSmall:      "text-sm text-muted-foreground",
	textDefault:    "text-base",
	textLarge:      "text-2xl",
	textSmallHeavy: "text-sm font-semibold",
	textLargeHeavy: "text-2xl font-semibold tracking-tight",
}

type textProps struct {
	Text string   `openui:"text"`
	Size textSize `openui:"size,optional"`
}

func renderTextContent(p textProps) mx.Component {
	return html.P(html.Class("whitespace-pre-wrap [tab-size:4] break-words "+textClasses[p.Size.ValidOr(textDefault)]), p.Text)
}

type calloutVariant string //#enum

const (
	calloutInfo    calloutVariant = "info"
	calloutSuccess calloutVariant = "success"
	calloutWarning calloutVariant = "warning"
	calloutError   calloutVariant = "error"
	calloutNeutral calloutVariant = "neutral"
)

// Valid indicates if c is any of the valid values for calloutVariant
func (c calloutVariant) Valid() bool {
	switch c {
	case
		calloutInfo,
		calloutSuccess,
		calloutWarning,
		calloutError,
		calloutNeutral:
		return true
	}
	return false
}

// Validate returns an error if c is none of the valid values for calloutVariant
func (c calloutVariant) Validate() error {
	if !c.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.calloutVariant", c)
	}
	return nil
}

// ValidOr returns c if it is any of the valid values for calloutVariant, else defaultVal
func (c calloutVariant) ValidOr(defaultVal calloutVariant) calloutVariant {
	if c.Valid() {
		return c
	}
	return defaultVal
}

// Enums returns all valid values for calloutVariant
func (calloutVariant) Enums() []calloutVariant {
	return []calloutVariant{
		calloutInfo,
		calloutSuccess,
		calloutWarning,
		calloutError,
		calloutNeutral,
	}
}

// EnumStrings returns all valid values for calloutVariant as strings
func (calloutVariant) EnumStrings() []string {
	return []string{
		"info",
		"success",
		"warning",
		"error",
		"neutral",
	}
}

// String implements the fmt.Stringer interface for calloutVariant
func (c calloutVariant) String() string {
	return string(c)
}

var calloutClasses = map[calloutVariant]string{
	calloutInfo:    "border-blue-500/50 text-blue-700 dark:text-blue-400",
	calloutSuccess: "border-green-600/50 text-green-700 dark:text-green-400",
	calloutWarning: "border-amber-500/50 text-amber-700 dark:text-amber-400",
	calloutError:   "border-destructive/50",
}

type calloutProps struct {
	Variant     calloutVariant `openui:"variant"`
	Title       string         `openui:"title"`
	Description string         `openui:"description,optional"`
}

func renderCallout(p calloutProps) mx.Component {
	variant := shadcn.AlertDefault
	if p.Variant == calloutError {
		variant = shadcn.AlertDestructive
	}
	return shadcn.Alert(variant,
		// Not an alert: a screen reader would announce it again with every
		// frame of the stream.
		html.Role("note"),
		html.Class(calloutClasses[p.Variant]),
		shadcn.AlertTitle(p.Title),
		mx.If(p.Description != "", shadcn.AlertDescription(p.Description)),
	)
}

type tagBlockProps struct {
	Tags []string `openui:"tags"`
}

func renderTagBlock(p tagBlockProps) mx.Component {
	tags := make(mx.Components, len(p.Tags))
	for i, tag := range p.Tags {
		tags[i] = shadcn.Badge(shadcn.BadgeSecondary, tag)
	}
	return html.DivClass("flex flex-wrap gap-2", tags)
}

type separatorProps struct{}

func renderSeparator(separatorProps) mx.Component {
	return shadcn.Separator(shadcn.SeparatorHorizontal)
}

type columnType string //#enum

const (
	columnString columnType = "string"
	columnNumber columnType = "number"
)

// Valid indicates if c is any of the valid values for columnType
func (c columnType) Valid() bool {
	switch c {
	case
		columnString,
		columnNumber:
		return true
	}
	return false
}

// Validate returns an error if c is none of the valid values for columnType
func (c columnType) Validate() error {
	if !c.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.columnType", c)
	}
	return nil
}

// ValidOr returns c if it is any of the valid values for columnType, else defaultVal
func (c columnType) ValidOr(defaultVal columnType) columnType {
	if c.Valid() {
		return c
	}
	return defaultVal
}

// Enums returns all valid values for columnType
func (columnType) Enums() []columnType {
	return []columnType{
		columnString,
		columnNumber,
	}
}

// EnumStrings returns all valid values for columnType as strings
func (columnType) EnumStrings() []string {
	return []string{
		"string",
		"number",
	}
}

// String implements the fmt.Stringer interface for columnType
func (c columnType) String() string {
	return string(c)
}

type columnProps struct {
	Label string     `openui:"label"`
	Type  columnType `openui:"type,optional"`
}

type tableProps struct {
	Columns []columnProps `openui:"columns"`
	Rows    [][]any       `openui:"rows"`
}

func renderTable(p tableProps) mx.Component {
	class := func(column int, text string) mx.Attrib {
		var classes []any
		if p.Columns[column].Type == columnNumber {
			classes = append(classes, "text-right tabular-nums")
		}
		// Models write sentences into cells, which shadcn's nowrap would
		// push out of view. It stays for a date or a name, which a long
		// cell next to it would otherwise break in two.
		if utf8.RuneCountInString(text) > maxUnwrappedCell {
			classes = append(classes, "whitespace-normal break-words")
		}
		return html.Class(shadcn.Cn(classes...))
	}
	// The texts of each column, to estimate the width of the table.
	columns := make([][]string, len(p.Columns))
	head := make(mx.Components, len(p.Columns))
	for i, column := range p.Columns {
		columns[i] = append(columns[i], column.Label)
		head[i] = shadcn.TableHead(class(i, column.Label), column.Label)
	}
	rows := make(mx.Components, len(p.Rows))
	records := make(mx.Components, len(p.Rows))
	for i, row := range p.Rows {
		if len(row) > len(p.Columns) {
			return invalid("row %d has %d cells for %d columns", i+1, len(row), len(p.Columns))
		}
		// The language drops a name without a value from a row, so there is
		// no telling which cells of a short row are missing.
		if len(row) < len(p.Columns) {
			return invalid("row %d has %d cells for %d columns, write null for an empty cell", i+1, len(row), len(p.Columns))
		}
		cells := make(mx.Components, len(p.Columns))
		fields := make(mx.Components, len(p.Columns))
		for j, column := range p.Columns {
			text := cellText(row[j])
			columns[j] = append(columns[j], text)
			cells[j] = shadcn.TableCell(class(j, text), text)
			// The value is on the right of its label, or below it when it
			// is too long for that.
			fields[j] = html.DivClass("flex flex-wrap justify-between gap-x-4",
				html.DT(html.Class("text-muted-foreground min-w-0 break-words"), column.Label),
				html.DD(html.Class("min-w-0 break-words tabular-nums"), text),
			)
		}
		rows[i] = shadcn.TableRow(cells)
		records[i] = html.LI(html.Class("py-2"), html.DL(html.Class("flex flex-col gap-1"), fields))
	}
	table := shadcn.Table(
		shadcn.TableHeader(shadcn.TableRow(head)),
		shadcn.TableBody(rows),
	)
	if len(p.Columns) < 2 || len(p.Rows) == 0 {
		return shadcn.StyleSlot(html.Div(table), "narrow-table", "w-full")
	}
	slot := "narrow-table"
	if len(p.Columns) >= minWideTableColumns {
		slot = "wide-table"
	}
	// Both forms are in the markup and CSS shows one of them, because only
	// the browser knows the width. The hidden one is hidden from screen
	// readers too.
	width := tableWidthFor(columns)
	return shadcn.StyleSlot(html.Div(
		html.DivClass(width.table, table),
		html.UL(html.Class("divide-y text-sm "+width.records), records),
	), slot, "@container w-full")
}

const (
	// maxUnwrappedCell is the longest text, in characters, that stays on one
	// line in a cell of a table.
	maxUnwrappedCell = 16
	// minWrappedColumn is the width in pixels below which a column of longer
	// texts is hard to read.
	minWrappedColumn = 112
	// minWideTableColumns is the number of columns from which on a table
	// gets more room in a row, see renderStack.
	minWideTableColumns = 3
)

// tableWidth holds the classes that show a table in a container of at least
// width pixels and its rows as lists of labels and values in a narrower one.
type tableWidth struct {
	pixels         int
	table, records string
}

// tableWidths are Tailwind's container sizes and a smaller one, written out because Tailwind
// finds only whole class names in the source.
var tableWidths = []tableWidth{
	{192, "@max-[12rem]:hidden", "@min-[12rem]:hidden"},
	{256, "@max-3xs:hidden", "@3xs:hidden"},
	{288, "@max-2xs:hidden", "@2xs:hidden"},
	{320, "@max-xs:hidden", "@xs:hidden"},
	{384, "@max-sm:hidden", "@sm:hidden"},
	{448, "@max-md:hidden", "@md:hidden"},
	{512, "@max-lg:hidden", "@lg:hidden"},
	{576, "@max-xl:hidden", "@xl:hidden"},
	{672, "@max-2xl:hidden", "@2xl:hidden"},
	{768, "@max-3xl:hidden", "@3xl:hidden"},
	{896, "@max-4xl:hidden", "@4xl:hidden"},
	{1024, "@max-5xl:hidden", "@5xl:hidden"},
	{1152, "@max-6xl:hidden", "@6xl:hidden"},
	{1280, "@max-7xl:hidden", "@7xl:hidden"},
}

// tableWidthFor returns the smallest of tableWidths that fits a table with
// the given texts per column, or the largest one if none does.
func tableWidthFor(columns [][]string) tableWidth {
	const padding = 16 // of a cell
	pixels := 0
	for _, texts := range columns {
		longest := 0
		for _, text := range texts {
			if utf8.RuneCountInString(text) <= maxUnwrappedCell {
				longest = max(longest, textWidth(text))
				continue
			}
			// A longer text wraps, but not inside of a word. In a column
			// narrower than this it would be hard to read.
			longest = max(longest, minWrappedColumn)
			for word := range strings.FieldsFuncSeq(text, func(r rune) bool { return unicode.IsSpace(r) || isWide(r) }) {
				longest = max(longest, textWidth(word))
			}
		}
		pixels += longest + padding
	}
	for _, width := range tableWidths {
		if pixels <= width.pixels {
			return width
		}
	}
	return tableWidths[len(tableWidths)-1]
}

// textWidth estimates the width of text in the text-sm of a table, in pixels, for
// a usual sans-serif font.
func textWidth(text string) int {
	width := 0
	for _, r := range text {
		switch {
		case isEmoji(r):
			width += 19
		case isWide(r):
			width += 15
		case strings.ContainsRune("mwMW@%—", r):
			width += 12
		case strings.ContainsRune("fijlrtI .,:;!|'()[]/-", r):
			width += 5
		case unicode.IsUpper(r) || unicode.IsDigit(r):
			width += 9
		default:
			width += 8
		}
	}
	return width
}

// isWide reports whether r is as wide as two other characters and a line may
// break next to it: Chinese, Japanese and Korean ones, their punctuation, and
// emoji.
func isWide(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) ||
		r >= 0x3000 && r <= 0x303F || r >= 0xFF01 && r <= 0xFF60 || isEmoji(r)
}

// isEmoji reports whether r is in one of the blocks that hold most emoji.
func isEmoji(r rune) bool {
	return r >= 0x2600 && r <= 0x27BF || r >= 0x2B00 && r <= 0x2BFF || r >= 0x1F000 && r <= 0x1FAFF
}

func cellText(cell any) string {
	switch cell := cell.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(cell, 'f', -1, 64)
	}
	return fmt.Sprint(cell)
}

type seriesProps struct {
	Category string     `openui:"category"`
	Values   []*float64 `openui:"values"`
}

type barVariant string //#enum

const (
	barGrouped barVariant = "grouped"
	barStacked barVariant = "stacked"
)

// Valid indicates if b is any of the valid values for barVariant
func (b barVariant) Valid() bool {
	switch b {
	case
		barGrouped,
		barStacked:
		return true
	}
	return false
}

// Validate returns an error if b is none of the valid values for barVariant
func (b barVariant) Validate() error {
	if !b.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.barVariant", b)
	}
	return nil
}

// ValidOr returns b if it is any of the valid values for barVariant, else defaultVal
func (b barVariant) ValidOr(defaultVal barVariant) barVariant {
	if b.Valid() {
		return b
	}
	return defaultVal
}

// Enums returns all valid values for barVariant
func (barVariant) Enums() []barVariant {
	return []barVariant{
		barGrouped,
		barStacked,
	}
}

// EnumStrings returns all valid values for barVariant as strings
func (barVariant) EnumStrings() []string {
	return []string{
		"grouped",
		"stacked",
	}
}

// String implements the fmt.Stringer interface for barVariant
func (b barVariant) String() string {
	return string(b)
}

type barChartProps struct {
	Labels  []string      `openui:"labels"`
	Series  []seriesProps `openui:"series"`
	Variant barVariant    `openui:"variant,optional"`
}

func renderBarChart(p barChartProps) mx.Component {
	return seriesChart(shadcn.ChartBar, p.Labels, p.Series, shadcn.ChartOptions{Stacked: p.Variant == barStacked, Tooltip: true})
}

type lineVariant string //#enum

const (
	lineLinear  lineVariant = "linear"
	lineNatural lineVariant = "natural"
	lineStep    lineVariant = "step"
)

// Valid indicates if l is any of the valid values for lineVariant
func (l lineVariant) Valid() bool {
	switch l {
	case
		lineLinear,
		lineNatural,
		lineStep:
		return true
	}
	return false
}

// Validate returns an error if l is none of the valid values for lineVariant
func (l lineVariant) Validate() error {
	if !l.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.lineVariant", l)
	}
	return nil
}

// ValidOr returns l if it is any of the valid values for lineVariant, else defaultVal
func (l lineVariant) ValidOr(defaultVal lineVariant) lineVariant {
	if l.Valid() {
		return l
	}
	return defaultVal
}

// Enums returns all valid values for lineVariant
func (lineVariant) Enums() []lineVariant {
	return []lineVariant{
		lineLinear,
		lineNatural,
		lineStep,
	}
}

// EnumStrings returns all valid values for lineVariant as strings
func (lineVariant) EnumStrings() []string {
	return []string{
		"linear",
		"natural",
		"step",
	}
}

// String implements the fmt.Stringer interface for lineVariant
func (l lineVariant) String() string {
	return string(l)
}

var lineCurves = map[lineVariant]shadcn.ChartCurve{
	lineLinear:  shadcn.ChartCurveLinear,
	lineNatural: shadcn.ChartCurveMonotone,
	lineStep:    shadcn.ChartCurveStep,
}

type lineChartProps struct {
	Labels  []string      `openui:"labels"`
	Series  []seriesProps `openui:"series"`
	Variant lineVariant   `openui:"variant,optional"`
}

func renderLineChart(p lineChartProps) mx.Component {
	return seriesChart(shadcn.ChartLine, p.Labels, p.Series, shadcn.ChartOptions{Curve: lineCurves[p.Variant], Dots: true, Tooltip: true})
}

func renderAreaChart(p lineChartProps) mx.Component {
	return seriesChart(shadcn.ChartArea, p.Labels, p.Series, shadcn.ChartOptions{Curve: lineCurves[p.Variant], Tooltip: true})
}

type radarChartProps struct {
	Labels []string      `openui:"labels"`
	Series []seriesProps `openui:"series"`
}

func renderRadarChart(p radarChartProps) mx.Component {
	if len(p.Labels) < 3 {
		return invalid("a RadarChart needs at least 3 labels, not %d", len(p.Labels))
	}
	return seriesChart(shadcn.ChartRadar, p.Labels, p.Series, shadcn.ChartOptions{}, roundChartSize)
}

type sliceProps struct {
	Category string  `openui:"category"`
	Value    float64 `openui:"value"`
}

type pieVariant string //#enum

const (
	pieFull  pieVariant = "pie"
	pieDonut pieVariant = "donut"
)

// Valid indicates if p is any of the valid values for pieVariant
func (p pieVariant) Valid() bool {
	switch p {
	case
		pieFull,
		pieDonut:
		return true
	}
	return false
}

// Validate returns an error if p is none of the valid values for pieVariant
func (p pieVariant) Validate() error {
	if !p.Valid() {
		return fmt.Errorf("invalid value %#v for type openui.pieVariant", p)
	}
	return nil
}

// ValidOr returns p if it is any of the valid values for pieVariant, else defaultVal
func (p pieVariant) ValidOr(defaultVal pieVariant) pieVariant {
	if p.Valid() {
		return p
	}
	return defaultVal
}

// Enums returns all valid values for pieVariant
func (pieVariant) Enums() []pieVariant {
	return []pieVariant{
		pieFull,
		pieDonut,
	}
}

// EnumStrings returns all valid values for pieVariant as strings
func (pieVariant) EnumStrings() []string {
	return []string{
		"pie",
		"donut",
	}
}

// String implements the fmt.Stringer interface for pieVariant
func (p pieVariant) String() string {
	return string(p)
}

type pieChartProps struct {
	Slices  []sliceProps `openui:"slices"`
	Variant pieVariant   `openui:"variant,optional"`
}

func renderPieChart(p pieChartProps) mx.Component {
	var opts shadcn.ChartOptions
	if p.Variant == pieDonut {
		opts.Donut = 0.6
	}
	return slicesChart(shadcn.ChartPie, p.Slices, opts)
}

type radialChartProps struct {
	Slices []sliceProps `openui:"slices"`
	Max    float64      `openui:"max,optional"`
}

func renderRadialChart(p radialChartProps) mx.Component {
	if p.Max < 0 {
		return invalid("max is the negative value %v", p.Max)
	}
	return slicesChart(shadcn.ChartRadial, p.Slices, shadcn.ChartOptions{RadialMax: cmp.Or(p.Max, 100)})
}

// roundChartSize keeps a round chart, which is as high as it is wide, from
// filling the screen in a wide card.
// Its height follows from its drawing and legend: the 16:9 of the other charts
// would squeeze them out of the card.
const roundChartSize = mx.ConstAttrib("class=mx-auto aspect-auto w-full max-w-xs")

// seriesChart renders a chart of series that each have a value per label.
func seriesChart(kind shadcn.ChartKind, labels []string, series []seriesProps, opts shadcn.ChartOptions, attribs ...any) mx.Component {
	if len(labels) == 0 || len(series) == 0 {
		return invalid("a chart needs at least one label and one series")
	}
	data := shadcn.ChartData{Categories: labels}
	for _, s := range series {
		if len(s.Values) != len(labels) {
			return invalid("series %q has %d values for %d labels", s.Category, len(s.Values), len(labels))
		}
		values := make([]float64, len(s.Values))
		for i, value := range s.Values {
			if value == nil {
				values[i] = math.NaN() // a gap
				continue
			}
			values[i] = *value
		}
		data.Series = append(data.Series, shadcn.ChartSeries{Label: s.Category, Values: values})
	}
	// One series needs its name too: the title of a card around the chart
	// often says something else.
	opts.Legend = true
	return shadcn.Chart(kind, data, opts, attribs...)
}

// slicesChart renders a chart of one value per category.
func slicesChart(kind shadcn.ChartKind, slices []sliceProps, opts shadcn.ChartOptions) mx.Component {
	if len(slices) == 0 {
		return invalid("a chart needs at least one slice")
	}
	var data shadcn.ChartData
	values := make([]float64, len(slices))
	for i, s := range slices {
		if s.Value < 0 {
			return invalid("slice %q has the negative value %v", s.Category, s.Value)
		}
		data.Categories = append(data.Categories, s.Category)
		values[i] = s.Value
	}
	data.Series = []shadcn.ChartSeries{{Label: "Value", Values: values}}
	opts.Legend = true
	return shadcn.Chart(kind, data, opts, roundChartSize)
}

// invalid returns the element for props that make no sense together, with a
// message for the model.
func invalid(format string, args ...any) mx.Component {
	return mx.NewErrElement(mx.FormMessage(fmt.Sprintf(format, args...)))
}
