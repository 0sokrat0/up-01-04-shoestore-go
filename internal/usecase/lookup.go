package usecase

import (
	"context"
	"fmt"

	"shoestore/internal/entity"
)

// LookupUseCase provides the contents of the drop-down lists.
type LookupUseCase struct {
	repo LookupRepo
}

// NewLookups creates the use case of the drop-down lists.
func NewLookups(repo LookupRepo) *LookupUseCase { return &LookupUseCase{repo: repo} }

// All returns the contents of all drop-down lists.
func (uc *LookupUseCase) All(ctx context.Context) (*entity.Lookups, error) {
	lookups, err := uc.repo.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("lookups: %w", err)
	}
	return lookups, nil
}
