package product

import (
	"context"

	"shoestore/internal/controller/gui/ui"
	"shoestore/internal/entity"
)

type UseCase interface {
	List(ctx context.Context) ([]entity.Product, error)
	Filter(actor *entity.User, products []entity.Product, query entity.Query) []entity.Product
	Save(ctx context.Context, actor *entity.User, in entity.ProductInput, isNew bool, photo []byte) error
	Delete(ctx context.Context, actor *entity.User, article string) error
	PreparePhoto(source []byte) ([]byte, error)
	PhotoPath(name string) string
}

type Pages struct {
	shell      *ui.Shell
	uc         UseCase
	showOrders func()
}

func New(shell *ui.Shell, uc UseCase, showOrders func()) *Pages {
	return &Pages{shell: shell, uc: uc, showOrders: showOrders}
}

func (pg *Pages) back() { pg.ShowList() }
