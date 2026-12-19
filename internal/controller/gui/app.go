// Package gui implements the windows of the application with Fyne.
package gui

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"shoestore/internal/controller/gui/login"
	"shoestore/internal/controller/gui/order"
	"shoestore/internal/controller/gui/product"
	"shoestore/internal/controller/gui/ui"
	"shoestore/internal/entity"
)

// UseCases are the use cases the windows work with.
type UseCases struct {
	Auth     login.UseCase
	Products product.UseCase
	Orders   order.UseCase
	Lookups  Lookups
}

// Lookups provides the contents of the drop-down lists.
type Lookups interface {
	All(ctx context.Context) (*entity.Lookups, error)
}

// App is the main window; it connects the pages of the entities.
type App struct {
	shell    *ui.Shell
	lookups  Lookups
	login    *login.Page
	products *product.Pages
	orders   *order.Pages
}

// New creates the main window. The logo and the window icon are read from
// the file logoPath.
func New(fyneApp fyne.App, uc UseCases, logoPath string) *App {
	shell := ui.NewShell(fyneApp.NewWindow("Вход"), logoPath)
	a := &App{shell: shell, lookups: uc.Lookups}
	a.products = product.New(shell, uc.Products, func() { a.orders.ShowList() })
	a.orders = order.New(shell, uc.Orders, func() { a.products.ShowList() })
	a.login = login.New(shell, uc.Auth, a.openProducts)
	shell.OnLogout = a.login.Show

	if icon, err := fyne.LoadResourceFromPath(logoPath); err == nil {
		shell.Win.SetIcon(icon)
	}
	shell.Win.Resize(fyne.NewSize(ui.WindowWidth, ui.WindowHeight))
	shell.Win.CenterOnScreen()
	a.login.Show()
	return a
}

func (a *App) Window() fyne.Window { return a.shell.Win }

// openProducts signs the user in (nil is a guest) and shows the products.
func (a *App) openProducts(user *entity.User) {
	a.shell.User = user
	if a.shell.Lookups == nil {
		lookups, err := a.lookups.All(context.Background())
		if err != nil {
			a.shell.Fail(err)
			return
		}
		a.shell.Lookups = lookups
	}
	a.products.ShowList()
}

func ShowFailure(fyneApp fyne.App, err error) {
	win := fyneApp.NewWindow("Ошибка")
	win.Resize(fyne.NewSize(ui.WindowWidth/2, ui.WindowHeight/4))
	win.SetContent(container.NewCenter(container.NewVBox(
		ui.NewBoldLabel("Приложение не удалось запустить"),
		ui.NewWrappedLabel(err.Error()),
		ui.NewButton("Закрыть", fyneApp.Quit),
	)))
	win.SetCloseIntercept(fyneApp.Quit)
	win.Show()
}

func NewTheme() fyne.Theme { return ui.NewTheme() }
