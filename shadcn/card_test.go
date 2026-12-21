package shadcn

import (
	"strings"
	"testing"
)

func TestCard(t *testing.T) {
	out := render(t, Card(
		CardHeader(
			CardTitle("Title"),
			CardDescription("Description"),
			CardAction("Action"),
		),
		CardContent("Body"),
		CardFooter("Footer"),
	))
	for _, want := range []string{
		`data-slot="card"`,
		`data-size="default"`,
		`data-slot="card-header"`,
		`data-slot="card-title"`,
		`data-slot="card-description"`,
		`data-slot="card-action"`,
		`data-slot="card-content"`,
		`data-slot="card-footer"`,
		">Title<",
		">Body<",
		">Footer<",
		"bg-card",
		"rounded-xl",
		"ring-foreground/10",
		"ring-1",
		"has-[>[data-slot=questionnaire-choices]]:flex",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	sm := render(t, Card(CardSizeSM, CardContent("Compact")))
	if !strings.Contains(sm, `data-size="sm"`) {
		t.Errorf("CardSizeSM should emit data-size=sm: %s", sm)
	}
}
