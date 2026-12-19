// Package lookup provides the contents of the drop-down lists.
package lookup

import (
	"context"
	"fmt"

	"shoestore/internal/entity"
)

type Repo interface {
	All(ctx context.Context) (*entity.Lookups, error)
}

type UseCase struct {
	repo Repo
}

func New(repo Repo) *UseCase { return &UseCase{repo: repo} }

func (uc *UseCase) All(ctx context.Context) (*entity.Lookups, error) {
	lookups, err := uc.repo.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("lookups: %w", err)
	}
	return lookups, nil
}
