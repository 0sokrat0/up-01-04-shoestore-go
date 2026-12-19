// Package app wires the layers of the application together and runs it.
package app

import (
	"context"
	"path/filepath"
	"time"

	fyneapp "fyne.io/fyne/v2/app"

	"shoestore/config"
	"shoestore/internal/controller/gui"
	"shoestore/internal/repo/persistent/lookup"
	"shoestore/internal/repo/persistent/order"
	"shoestore/internal/repo/persistent/product"
	"shoestore/internal/repo/persistent/user"
	"shoestore/internal/repo/photo"
	"shoestore/internal/usecase"
	"shoestore/pkg/postgres"
)

const (
	connectTimeout = 5 * time.Second
	logoName       = "icon.png"
)

// Run creates the application and shows its window until it is closed.
func Run(cfg config.Config) {
	guiApp := fyneapp.New()
	guiApp.Settings().SetTheme(gui.NewTheme())

	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	db, err := postgres.Open(ctx, cfg.DSN)
	if err != nil {
		gui.ShowFailure(guiApp, err)
		guiApp.Run()
		return
	}
	defer db.Close()

	photos := photo.NewFolder(cfg.ImagesDir)
	window := gui.New(guiApp, gui.UseCases{
		Auth:     usecase.NewAuth(user.Users{DB: db}),
		Products: usecase.NewProducts(product.Products{DB: db}, photos),
		Orders:   usecase.NewOrders(order.Orders{DB: db}),
		Lookups:  usecase.NewLookups(lookup.Lookups{DB: db}),
	}, filepath.Join(cfg.ImagesDir, logoName))

	window.Window().Show()
	guiApp.Run()
}
