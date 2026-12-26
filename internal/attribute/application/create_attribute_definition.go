package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/attribute/domain"
)

func CreateAttributeDefinition(ctx context.Context, repo domain.AttributeDefinitionRepository, input domain.CreateAttributeDefinitionInput) (*domain.AttributeDefinition, error) {
	def, err := domain.NewAttributeDefinition(
		input.Code, input.Name, input.GroupLabel,
		input.DataType, input.Unit, input.Options, input.OrderIndex, input.IsRequired,
	)
	if err != nil {
		return nil, err
	}
	def.AssignID(input.ID)
	return repo.Create(ctx, def)
}
