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
