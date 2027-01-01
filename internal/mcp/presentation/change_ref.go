package presentation

import (
	"context"

	"github.com/google/uuid"
)

const canonicalUUIDLength = 36

type ChangeRef struct {
	EntityType string
	EntityID   string
	ChangeID   string
}

type changeRefKey struct{}

func withChangeRef(ctx context.Context) (context.Context, *ChangeRef) {
	ref := &ChangeRef{}
	return context.WithValue(ctx, changeRefKey{}, ref), ref
}

func reportChange(ctx context.Context, ref ChangeRef) {
	if slot, ok := ctx.Value(changeRefKey{}).(*ChangeRef); ok {
		*slot = ChangeRef{EntityType: ref.EntityType, EntityID: uuidOrEmpty(ref.EntityID), ChangeID: uuidOrEmpty(ref.ChangeID)}
	}
}

func uuidOrEmpty(text string) string {
	if len(text) != canonicalUUIDLength || uuid.Validate(text) != nil {
		return ""
	}
	return text
}
