// Package app wires the layers of the application together and runs it.
package app

import (
	"context"
	"path/filepath"
	"time"

	fyneapp "fyne.io/fyne/v2/app"

	"shoestore/config"
	"shoestore/internal/controller/gui"
	"shoestore/internal/usecase"
	"shoestore/internal/usecase/repo"
	"shoestore/pkg/mssql"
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
	db, err := mssql.Open(ctx, cfg.DSN)
	if err != nil {
		gui.ShowFailure(guiApp, err)
		guiApp.Run()
		return
	}
	defer db.Close()

	photos := repo.NewPhotoFolder(cfg.ImagesDir)
	window := gui.New(guiApp, gui.UseCases{
		Auth:     usecase.NewAuth(repo.NewUsers(db)),
		Products: usecase.NewProducts(repo.NewProducts(db), photos),
		Orders:   usecase.NewOrders(repo.NewOrders(db)),
		Lookups:  usecase.NewLookups(repo.NewLookups(db)),
	}, filepath.Join(cfg.ImagesDir, logoName))

	window.Window().Show()
	guiApp.Run()
}
