package app

import (
	"context"
	"path/filepath"
	"time"

	fyneapp "fyne.io/fyne/v2/app"
	"github.com/jackc/pgx/v5/pgxpool"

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
	err := Migrate(cfg.DSN, cfg.MigrationsDir)
	var pool *pgxpool.Pool
	if err == nil {
		pool, err = postgres.Open(ctx, cfg.DSN)
	}
	if err != nil {
		gui.ShowFailure(guiApp, err)
		guiApp.Run()
		return
	}
	defer pool.Close()

	photos := photo.NewFolder(cfg.ImagesDir)
	window := gui.New(guiApp, gui.UseCases{
		Auth:     auth.New(userrepo.New(pool)),
		Products: product.New(productrepo.New(pool), photos),
		Orders:   order.New(orderrepo.New(pool)),
		Lookups:  lookup.New(lookuprepo.New(pool)),
	}, filepath.Join(cfg.ImagesDir, logoName))

	window.Window().Show()
	guiApp.Run()
}
