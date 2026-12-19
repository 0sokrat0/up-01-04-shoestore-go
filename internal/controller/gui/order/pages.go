package order

import (
	"context"

	"shoestore/internal/controller/gui/ui"
	"shoestore/internal/entity"
)

type UseCase interface {
	List(ctx context.Context, actor *entity.User) ([]entity.Order, error)
	Save(ctx context.Context, actor *entity.User, in entity.OrderInput) error
	Delete(ctx context.Context, actor *entity.User, id int) error
}

type Pages struct {
	shell        *ui.Shell
	uc           UseCase
	showProducts func()
}

func New(shell *ui.Shell, uc UseCase, showProducts func()) *Pages {
	return &Pages{shell: shell, uc: uc, showProducts: showProducts}
}

func (pg *Pages) back() { pg.ShowList() }
