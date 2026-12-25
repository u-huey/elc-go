package domain

import (
	"strings"
	"testing"
	"time"
)

func TestProjectUpdate_KeepsUnchangedOverlongSEO(t *testing.T) {
	title, description := strings.Repeat("a", 70), strings.Repeat("b", 170)
	p := RehydrateProject("id", "Du an", "center", "du-an", nil, nil, false, true, &title, &description, 1, nil, "", "", nil, "", "", ProjectFacts{}, time.Now(), time.Now(), nil)

	if err := p.Update(UpdateProjectInput{MetaTitle: &title, MetaDescription: &description}); err != nil {
		t.Fatalf("unchanged SEO must not block the save: %v", err)
	}
	longer := description + "b"
	if err := p.Update(UpdateProjectInput{MetaDescription: &longer}); err == nil {
		t.Fatal("a changed overlong description must be rejected")
	}
}
