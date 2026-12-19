// Package usecase implements the business logic of the shop.
package usecase

import (
	"context"

	"shoestore/internal/entity"
)

type (
	UserRepo interface {
		FindByCredentials(ctx context.Context, login, password string) (*entity.User, error)
	}

	ProductRepo interface {
		List(ctx context.Context) ([]entity.Product, error)
		ByArticle(ctx context.Context, article string) (*entity.Product, error)
		InOrders(ctx context.Context, article string) (bool, error)
		Save(ctx context.Context, data entity.ProductData, isNew bool) error
		Delete(ctx context.Context, article string) error
	}

	OrderRepo interface {
		List(ctx context.Context) ([]entity.Order, error)
		Save(ctx context.Context, data entity.OrderData) error
		Delete(ctx context.Context, id int) error
		Articles(ctx context.Context) (map[string]bool, error)
	}

	LookupRepo interface {
		All(ctx context.Context) (*entity.Lookups, error)
	}

	PhotoStorage interface {
		Save(data []byte) (string, error)
		Remove(name string) error
		Path(name string) string
	}
)

type (
	Auth interface {
		Login(ctx context.Context, login, password string) (*entity.User, error)
	}

	Products interface {
		List(ctx context.Context) ([]entity.Product, error)
		Filter(actor *entity.User, products []entity.Product, query entity.Query) []entity.Product
		Save(ctx context.Context, actor *entity.User, in entity.ProductInput, isNew bool, photo []byte) error
		Delete(ctx context.Context, actor *entity.User, article string) error
		PreparePhoto(source []byte) ([]byte, error)
		PhotoPath(name string) string
	}

	Orders interface {
		List(ctx context.Context, actor *entity.User) ([]entity.Order, error)
		Save(ctx context.Context, actor *entity.User, in entity.OrderInput) error
		Delete(ctx context.Context, actor *entity.User, id int) error
	}

	Lookups interface {
		All(ctx context.Context) (*entity.Lookups, error)
	}
)
