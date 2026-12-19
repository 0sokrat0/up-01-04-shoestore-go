// Package guitest builds windows on the training database for the tests of
// the gui packages. Tests are skipped when the database is not running.
package guitest

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"shoestore/internal/controller/gui/ui"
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

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	dsn = "postgres://shoe:shoe_dev@127.0.0.1:5440/shoestore?sslmode=disable"

	AdminLogin      = "94d5ous@gmail.com"
	AdminPassword   = "uzWC67"
	ManagerLogin    = "1diph5e@tutanota.com"
	ManagerPassword = "8ntwUp"
	ClientLogin     = "5d4zbu@tutanota.com"
	ClientPassword  = "rwVDh9"
)

// ImagesDir is the images folder of the repository, found from this file so
// that tests work from any package.
var ImagesDir = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "../../../../images")
}()

func OpenDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := postgres.Open(ctx, dsn)
	if err != nil {
		t.Skipf("database is not available: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func Products(pool *pgxpool.Pool) *product.UseCase {
	return product.New(productrepo.New(pool), photo.NewFolder(ImagesDir))
}

func Orders(pool *pgxpool.Pool) *order.UseCase { return order.New(orderrepo.New(pool)) }

func Auth(pool *pgxpool.Pool) *auth.UseCase { return auth.New(userrepo.New(pool)) }

func Lookups(pool *pgxpool.Pool) *lookup.UseCase { return lookup.New(lookuprepo.New(pool)) }

// NewShell creates a window with the user signed in; an empty login is a guest.
func NewShell(t *testing.T, pool *pgxpool.Pool, login, password string) *ui.Shell {
	t.Helper()
	app := test.NewApp()
	app.Settings().SetTheme(ui.NewTheme())
	shell := ui.NewShell(app.NewWindow("test"), filepath.Join(ImagesDir, "icon.png"))
	shell.Win.Resize(fyne.NewSize(ui.WindowWidth, ui.WindowHeight))
	if login != "" {
		user, err := Auth(pool).Login(context.Background(), login, password)
		if err != nil {
			t.Fatalf("login %q: %v", login, err)
		}
		shell.User = user
	}
	lookups, err := Lookups(pool).All(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	shell.Lookups = lookups
	return shell
}

// Screenshot saves the window to $SHOESTORE_SHOTS/name.png when that
// variable is set.
func Screenshot(t *testing.T, shell *ui.Shell, name string) {
	t.Helper()
	dir := os.Getenv("SHOESTORE_SHOTS")
	if dir == "" {
		return
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, shell.Win.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}

// Find returns the objects of type T in the window.
func Find[T fyne.CanvasObject](t *testing.T, shell *ui.Shell) []T {
	t.Helper()
	var found []T
	var walk func(fyne.CanvasObject)
	walk = func(object fyne.CanvasObject) {
		if match, ok := object.(T); ok {
			found = append(found, match)
		}
		switch o := object.(type) {
		case *fyne.Container:
			for _, child := range o.Objects {
				walk(child)
			}
		case fyne.Widget:
			for _, child := range test.TempWidgetRenderer(t, o).Objects() {
				walk(child)
			}
		}
	}
	walk(shell.Win.Canvas().Content())
	return found
}
