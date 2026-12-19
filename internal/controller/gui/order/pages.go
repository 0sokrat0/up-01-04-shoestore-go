// Package order holds the windows of the order list and the order form.
package order

import (
	"context"

	"shoestore/internal/controller/gui/ui"
	"shoestore/internal/entity"
)

// UseCase is what the windows need from the order logic.
type UseCase interface {
	List(ctx context.Context, actor *entity.User) ([]entity.Order, error)
	Save(ctx context.Context, actor *entity.User, in entity.OrderInput) error
	Delete(ctx context.Context, actor *entity.User, id int) error
}

// Pages opens the order windows in the shared shell.
type Pages struct {
	shell        *ui.Shell
	uc           UseCase
	showProducts func()
}

// New creates the pages; showProducts opens the list of products.
func New(shell *ui.Shell, uc UseCase, showProducts func()) *Pages {
	return &Pages{shell: shell, uc: uc, showProducts: showProducts}
}

func (pg *Pages) back() { pg.ShowList() }
