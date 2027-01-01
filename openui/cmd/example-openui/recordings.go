package main

// recording is a question and a sample OpenUI Lang answer written by hand.
type recording struct {
	name, question, answer string
}

var recordings = []recording{
	{
		name:     "revenue",
		question: "How was our revenue?",
		answer: `root = Stack([header, note, figures, charts])
header = CardHeader("Revenue, October to March", "All amounts in euro")
note = Callout("success", "Revenue grew by 18%", "March was the strongest month so far, mostly from new subscriptions.")
figures = Stack([total, average, best], "row", "m", "stretch", "start", true)
total = Card([CardHeader("Total"), TextContent("€1,284,000", "large-heavy")])
average = Card([CardHeader("Monthly average"), TextContent("€214,000", "large-heavy")])
best = Card([CardHeader("Best month"), TextContent("March", "large-heavy")])
charts = Stack([monthly, split], "row", "m", "stretch", "start", true)
monthly = Card([CardHeader("By month", "Subscriptions and services"), bars])
bars = BarChart(months, [subscriptions, services], "stacked")
months = ["Oct", "Nov", "Dec", "Jan", "Feb", "Mar"]
subscriptions = Series("Subscriptions", [128000, 134000, 141000, 140000, 152000, 163000])
services = Series("Services", [70000, 71000, 73000, 70000, 71000, 71000])
split = Card([CardHeader("By region"), regions])
regions = PieChart([Slice("Europe", 720000), Slice("North America", 410000), Slice("Asia", 154000)], "donut")
`,
	},
	{
		name:     "customers",
		question: "Who are our largest customers?",
		answer: `root = Stack([title, tags, customers, trend])
title = CardHeader("Largest customers", "By revenue in the last quarter")
tags = TagBlock(["last quarter", "active contracts", "top 5"])
customers = Card([list])
list = Table([Col("Customer"), Col("Country"), Col("Revenue (€)", "number"), Col("Change (%)", "number")], rows)
rows = [["Acme GmbH", "Austria", 131200, 6.5], ["Globex", "Germany", 98000, 4.2], ["Initech", "USA", 85400, -3.1], ["Umbrella", "UK", 71900, 12], ["Hooli", "USA", 60300, 0.4]]
trend = Card([CardHeader("The top three over the year"), lines])
lines = LineChart(["Q1", "Q2", "Q3", "Q4"], [Series("Acme GmbH", [98000, 112000, 123200, 131200]), Series("Globex", [90100, 91500, 94000, 98000]), Series("Initech", [92000, 90300, 88100, 85400])], "natural")
`,
	},
	{
		name:     "lunch",
		question: "Help me plan a team lunch",
		answer: `$guests = 8
$budget = 25
$place = "terrace"
root = Stack([title, parts])
title = CardHeader("Team lunch", "Change the numbers, then send the request")
parts = Stack([plan, request], "row", "m", "stretch", "start", true)
plan = Card([CardHeader("Plan"), guests, budget, place, total, hint, more])
guests = FormControl("Guests", Slider("guests", 2, 30, 1, null, $guests))
budget = FormControl("Budget per person (€)", Slider("budget", 10, 60, 5, null, $budget))
place = FormControl("Place", RadioGroup("place", [RadioItem("Terrace", "Outside, up to 12 guests", "terrace"), RadioItem("Garden room", "Inside, up to 30 guests", "garden")], null, $place))
total = TextContent("About €" + $guests * $budget + " in total", "large-heavy")
hint = $place == "terrace" && $guests > 12 ? Callout("warning", "Too many guests for the terrace", "The garden room has space for everybody.") : null
more = Buttons([Button("Start over", @Reset($guests, $budget, $place), "secondary"), Button("Other places", @ToAssistant("Show me other places for " + $guests + " guests"), "tertiary")])
request = Card([CardHeader("Request"), form])
form = Form("request", Buttons([send]), [name, mail, day, diets, note])
name = FormControl("Your name", Input("name", "Ann Example", "text", {required: true}))
mail = FormControl("Email", Input("email", "ann@example.com", "email", {required: true, email: true}), "For the confirmation")
day = FormControl("Day", DatePicker("day", {required: true}))
diets = FormControl("Diets", CheckBoxGroup("diets", [CheckBoxItem("Vegetarian", "", "vegetarian"), CheckBoxItem("Vegan", "", "vegan"), CheckBoxItem("Gluten-free", "", "gluten_free")]))
note = FormControl("Note", TextArea("note", "Anything we should know", 3, {maxLength: 300}))
send = Button("Send request", Action([@ToAssistant("Please book the " + $place + " for " + $guests + " guests at €" + $budget + " each")]))
`,
	},
	{
		name:     "mistakes",
		question: "An answer with mistakes",
		answer: `root = Stack([title, map, visits, facts])
title = CardHeader("Visits per weekday", "This answer has mistakes. The rest of it renders anyway")
map = WorldMap("visits")
visits = Card([CardHeader("Visits"), BarChart(["Mon", "Tue", "Wed", "Thu", "Fri"], [Series("Visits", [120, 180, 150])])])
facts = Table([Col("Day"), Col("Visits", "number")], [["Monday", 120], ["Tuesday", 180], ["Wednesday", 150]])
`,
	},
}
