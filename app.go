package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"shoestore/internal/photo"
	"shoestore/internal/store"
)

// Reply is the result of an action. A non-empty Problem is a mistake of the
// user that the interface shows as a warning.
type Reply struct {
	Problem string      `json:"problem"`
	User    *store.User `json:"user,omitempty"`
}

// App holds the state of the running application and exposes its methods
// to the interface.
type App struct {
	ctx    context.Context
	store  *store.Store
	photos photo.Folder

	user         *store.User
	products     []store.Product
	pendingPhoto []byte
}

// NewApp creates the application that keeps product photos in photosDir.
func NewApp(photosDir string) *App {
	return &App{photos: photo.Folder{Dir: photosDir}}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	dsn := os.Getenv("SHOESTORE_DSN")
	if dsn == "" {
		dsn = store.DefaultDSN
	}
	// The interface shows the connection problem when the first query fails.
	a.store, _ = store.Open(ctx, dsn)
}

func (a *App) shutdown(context.Context) {
	if a.store != nil {
		a.store.Close()
	}
}

func (a *App) db() (*store.Store, error) {
	if a.store != nil {
		return a.store, nil
	}
	s, err := store.Open(a.ctx, envDSN())
	if err != nil {
		return nil, errors.New("нет связи с базой данных: запустите SQL Server и повторите действие")
	}
	a.store = s
	return s, nil
}

func envDSN() string {
	if dsn := os.Getenv("SHOESTORE_DSN"); dsn != "" {
		return dsn
	}
	return store.DefaultDSN
}

// reply turns a user mistake into a Reply and passes other errors on.
func reply(err error) (Reply, error) {
	if inputErr, ok := store.AsInputError(err); ok {
		return Reply{Problem: inputErr.Msg}, nil
	}
	return Reply{}, err
}

var errForbidden = errors.New("действие доступно только администратору")

func (a *App) requireAdmin() error {
	if !a.user.IsAdmin() {
		return errForbidden
	}
	return nil
}

// Login signs the user in. An empty login and password open the guest view.
func (a *App) Login(login, password string) (Reply, error) {
	s, err := a.db()
	if err != nil {
		return Reply{}, err
	}
	user, err := s.Login(a.ctx, strings.TrimSpace(login), password)
	if err != nil {
		return reply(err)
	}
	a.user = user
	return Reply{User: user}, nil
}

// LoginAsGuest opens the product list without signing in.
func (a *App) LoginAsGuest() { a.user = nil }

// Logout signs the current user out.
func (a *App) Logout() {
	a.user = nil
	a.products = nil
}

// Lookups returns the contents of the drop-down lists.
func (a *App) Lookups() (*store.Lookups, error) {
	s, err := a.db()
	if err != nil {
		return nil, err
	}
	return s.Lookups(a.ctx)
}

// Products returns the products matching q. Only managers and the
// administrator may search, filter and sort.
func (a *App) Products(q store.Query) ([]store.Product, error) {
	if a.products == nil {
		s, err := a.db()
		if err != nil {
			return nil, err
		}
		if a.products, err = s.Products(a.ctx); err != nil {
			return nil, err
		}
	}
	if !a.user.CanSearch() {
		q = store.Query{}
	}
	return store.FilterProducts(a.products, q), nil
}

// ChoosePhoto asks for an image file and returns its prepared preview as a
// data URL. The photo is stored when the product is saved.
func (a *App) ChoosePhoto() (string, error) {
	if err := a.requireAdmin(); err != nil {
		return "", err
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Выбор фото товара",
		Filters: []runtime.FileFilter{{DisplayName: "Изображения", Pattern: "*.jpg;*.jpeg;*.png"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	source, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read photo: %w", err)
	}
	prepared, err := photo.Prepare(source)
	if err != nil {
		return "", errors.New("не удалось открыть файл как изображение: выберите файл JPG или PNG")
	}
	a.pendingPhoto = prepared
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(prepared), nil
}

// ForgetPhoto drops the photo chosen but not yet saved.
func (a *App) ForgetPhoto() { a.pendingPhoto = nil }

// SaveProduct adds a product, or updates it when isNew is false.
func (a *App) SaveProduct(in store.ProductInput, isNew bool) (Reply, error) {
	if err := a.requireAdmin(); err != nil {
		return Reply{}, err
	}
	s, err := a.db()
	if err != nil {
		return Reply{}, err
	}

	oldPhoto := ""
	if !isNew {
		if oldPhoto, err = s.PhotoOf(a.ctx, in.Article); err != nil {
			return Reply{}, err
		}
	}
	newPhoto := ""
	if a.pendingPhoto != nil {
		if newPhoto, err = a.photos.Save(a.pendingPhoto); err != nil {
			return Reply{}, err
		}
	}

	if err := s.SaveProduct(a.ctx, in, isNew, newPhoto); err != nil {
		a.photos.Remove(newPhoto)
		return reply(err)
	}
	if newPhoto != "" {
		a.photos.Remove(oldPhoto)
	}
	a.pendingPhoto = nil
	a.products = nil
	return Reply{}, nil
}

// DeleteProduct removes the product with the given article.
func (a *App) DeleteProduct(article string) (Reply, error) {
	if err := a.requireAdmin(); err != nil {
		return Reply{}, err
	}
	s, err := a.db()
	if err != nil {
		return Reply{}, err
	}
	oldPhoto, err := s.PhotoOf(a.ctx, article)
	if err != nil {
		return Reply{}, err
	}
	if err := s.DeleteProduct(a.ctx, article); err != nil {
		return reply(err)
	}
	a.photos.Remove(oldPhoto)
	a.products = nil
	return Reply{}, nil
}

// Orders returns all orders for the manager and the administrator.
func (a *App) Orders() ([]store.Order, error) {
	if !a.user.CanSearch() {
		return nil, errors.New("заказы доступны менеджеру и администратору")
	}
	s, err := a.db()
	if err != nil {
		return nil, err
	}
	return s.Orders(a.ctx)
}

// SaveOrder adds an order, or updates the one with in.ID.
func (a *App) SaveOrder(in store.OrderInput) (Reply, error) {
	if err := a.requireAdmin(); err != nil {
		return Reply{}, err
	}
	s, err := a.db()
	if err != nil {
		return Reply{}, err
	}
	if err := s.SaveOrder(a.ctx, in, a.user.ID); err != nil {
		return reply(err)
	}
	return Reply{}, nil
}

// DeleteOrder removes the order with the given number.
func (a *App) DeleteOrder(id int) (Reply, error) {
	if err := a.requireAdmin(); err != nil {
		return Reply{}, err
	}
	s, err := a.db()
	if err != nil {
		return Reply{}, err
	}
	if err := s.DeleteOrder(a.ctx, id); err != nil {
		return reply(err)
	}
	return Reply{}, nil
}
