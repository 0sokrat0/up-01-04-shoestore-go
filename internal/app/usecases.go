package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"shoestore/internal/controller/gui"
	lookuprepo "shoestore/internal/repo/persistent/lookup"
	orderrepo "shoestore/internal/repo/persistent/order"
	productrepo "shoestore/internal/repo/persistent/product"
	userrepo "shoestore/internal/repo/persistent/user"
	"shoestore/internal/repo/photo"
	"shoestore/internal/usecase/auth"
	"shoestore/internal/usecase/lookup"
	"shoestore/internal/usecase/order"
	"shoestore/internal/usecase/product"
)

// newUseCases is the only place that knows every implementation: it builds
// the repositories and passes them to the use cases through their interfaces.
func newUseCases(pool *pgxpool.Pool, photos *photo.Folder) gui.UseCases {
	return gui.UseCases{
		Auth:     auth.New(userrepo.New(pool)),
		Products: product.New(productrepo.New(pool), photos),
		Orders:   order.New(orderrepo.New(pool)),
		Lookups:  lookup.New(lookuprepo.New(pool)),
	}
}
