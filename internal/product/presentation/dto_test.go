package presentation

import (
	"encoding/json"
	"testing"

	"github.com/u-huey/elc-go/internal/product/domain"
)

func TestProductResponseOmitsRejectionReason(t *testing.T) {
	body, err := json.Marshal(toPlainProductResponse(&domain.Product{}))
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields["rejection_reason"]; ok {
		t.Errorf("response still has rejection_reason: %s", body)
	}
}
