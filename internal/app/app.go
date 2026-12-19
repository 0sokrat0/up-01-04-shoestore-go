// Package app wires the layers of the application together and runs it.
package app

import (
	"context"
	"path/filepath"
	"time"

	fyneapp "fyne.io/fyne/v2/app"

	"shoestore/config"
	"shoestore/internal/controller/gui"
	"shoestore/internal/repo/photo"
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
	pool, err := postgres.Open(ctx, cfg.DSN)
	if err != nil {
		gui.ShowFailure(guiApp, err)
		guiApp.Run()
		return
	}
	defer pool.Close()

	useCases := newUseCases(pool, photo.NewFolder(cfg.ImagesDir))
	window := gui.New(guiApp, useCases, filepath.Join(cfg.ImagesDir, logoName))

	window.Window().Show()
	guiApp.Run()
}
