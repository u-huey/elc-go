package presentation

import (
	"strings"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
)

func TestCanonicalPayloadKeepsExplicitNullCostPrice(t *testing.T) {
	got, err := ProductChanges{}.Normalize(changes.ActionUpdate, []byte(`{"variants":[{"mpn":"A","cost_price":null},{"mpn":"B"},{"mpn":"C","cost_price":5}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"mpn":"A","is_default":false,"is_component_only":false,"stock_status":"","cost_price":null`, `"cost_price":5`} {
		if !strings.Contains(string(got), want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if strings.Count(string(got), "cost_price") != 2 {
		t.Errorf("a variant without cost_price must stay without it: %s", got)
	}
}
