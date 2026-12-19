// Package app wires the layers of the application together and runs it.
package app

import (
	"context"
	"path/filepath"
	"time"

	fyneapp "fyne.io/fyne/v2/app"

	"shoestore/config"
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
	"shoestore/pkg/postgres"
)

const (
	connectTimeout = 5 * time.Second
	logoName       = "icon.png"
)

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
		Auth:     auth.New(userrepo.Users{DB: db}),
		Products: product.New(productrepo.Products{DB: db}, photos),
		Orders:   order.New(orderrepo.Orders{DB: db}),
		Lookups:  lookup.New(lookuprepo.Lookups{DB: db}),
	}, filepath.Join(cfg.ImagesDir, logoName))

	window.Window().Show()
	guiApp.Run()
}
