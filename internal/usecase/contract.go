// Package usecase implements the business logic of the shop.
package usecase

import (
	"context"

	"shoestore/internal/entity"
)

// Repositories used by the use cases. Their implementations live in
// the repo package.
type (
	// UserRepo finds users.
	UserRepo interface {
		// FindByCredentials returns entity.ErrNotFound for a wrong login or password.
		FindByCredentials(ctx context.Context, login, password string) (*entity.User, error)
	}

	// ProductRepo stores products.
	ProductRepo interface {
		List(ctx context.Context) ([]entity.Product, error)
		// ByArticle returns entity.ErrNotFound if there is no such product.
		ByArticle(ctx context.Context, article string) (*entity.Product, error)
		InOrders(ctx context.Context, article string) (bool, error)
		// Save returns entity.ErrArticleTaken when a new product repeats an article.
		Save(ctx context.Context, data entity.ProductData, isNew bool) error
		Delete(ctx context.Context, article string) error
	}

	// OrderRepo stores orders.
	OrderRepo interface {
		List(ctx context.Context) ([]entity.Order, error)
		// Save adds the order, or updates it when data.ID is not zero;
		// it returns entity.ErrNotFound if that order does not exist.
		Save(ctx context.Context, data entity.OrderData) error
		Delete(ctx context.Context, id int) error
		Articles(ctx context.Context) (map[string]bool, error)
	}

	// LookupRepo reads the drop-down lists.
	LookupRepo interface {
		All(ctx context.Context) (*entity.Lookups, error)
	}

	// PhotoStorage keeps product photos.
	PhotoStorage interface {
		Save(data []byte) (string, error)
		Remove(name string) error
		Path(name string) string
	}
)

// Use cases used by the controllers.
type (
	// Auth signs users in.
	Auth interface {
		Login(ctx context.Context, login, password string) (*entity.User, error)
	}

	// Products manages the product list. Methods that change data take the
	// acting user and fail for anyone but the administrator.
	Products interface {
		List(ctx context.Context) ([]entity.Product, error)
		Filter(actor *entity.User, products []entity.Product, query entity.Query) []entity.Product
		Save(ctx context.Context, actor *entity.User, in entity.ProductInput, isNew bool, photo []byte) error
		Delete(ctx context.Context, actor *entity.User, article string) error
		// PreparePhoto shrinks a chosen picture the way it will be stored.
		PreparePhoto(source []byte) ([]byte, error)
		PhotoPath(name string) string
	}

	// Orders manages the orders.
	Orders interface {
		List(ctx context.Context, actor *entity.User) ([]entity.Order, error)
		Save(ctx context.Context, actor *entity.User, in entity.OrderInput) error
		Delete(ctx context.Context, actor *entity.User, id int) error
	}

	// Lookups provides the contents of the drop-down lists.
	Lookups interface {
		All(ctx context.Context) (*entity.Lookups, error)
	}
)
