// Command shoestore is the desktop application of the "Обувь" shop.
package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"shoestore/internal/photo"
)

//go:embed all:frontend
var assets embed.FS

const (
	windowTitle  = "Вход"
	windowWidth  = 1120
	windowHeight = 760
	photoPrefix  = "/photos/"
)

func main() {
	app := NewApp(imagesDir())

	err := wails.Run(&options.App{
		Title:  windowTitle,
		Width:  windowWidth,
		Height: windowHeight,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: photoHandler(app.photos),
		},
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		Bind:       []any{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}

// photoHandler serves product photos under /photos/ and falls back to the
// placeholder when a photo is missing.
func photoHandler(folder photo.Folder) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, photoPrefix) {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, folder.Path(strings.TrimPrefix(r.URL.Path, photoPrefix)))
	})
}

// imagesDir returns the images folder next to the program, or the one in
// the working directory when the program runs from the project folder.
func imagesDir() string {
	if exe, err := os.Executable(); err == nil {
		if dir := filepath.Join(filepath.Dir(exe), "images"); isDir(dir) {
			return dir
		}
	}
	return "images"
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
