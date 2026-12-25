package domain

import "context"

type ProjectTypeRepository interface {
	GetAll(ctx context.Context, filter ProjectTypeFilter) ([]*ProjectTypeWithCategories, error)
	Count(ctx context.Context, filter ProjectTypeFilter) (int, error)
	GetByID(ctx context.Context, id string) (*ProjectTypeWithCategories, error)
	Create(ctx context.Context, projectType *ProjectType, categoryIDs []string) (*ProjectType, error)
	Update(ctx context.Context, projectType *ProjectType, categoryIDs *[]string) (*ProjectType, error)
	// SoftDelete mirrors the old TS delete() exactly: soft-delete the
	// project_type row, null out project_type_id on referencing projects
	// (the FK's own ON DELETE SET NULL never fires because this is an
	// UPDATE, not a real DELETE), and hard-delete this project type's
	// project_type_category rows — all three in one transaction, fixing the
	// old TS's un-transactioned three-call version. See
	// modules/project-type/infrastructure/projectTypeRepo.ts's delete().
	SoftDelete(ctx context.Context, id string) error
}
