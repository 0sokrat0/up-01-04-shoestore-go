// Package gui implements the windows of the application with Fyne.
package gui

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
)

const (
	windowWidth  = 1120
	windowHeight = 760
	logoHeight   = 48
	guestName    = "Гость"
)

type UseCases struct {
	Auth     Auth
	Products Products
	Orders   Orders
	Lookups  Lookups
}

type (
	Auth interface {
		Login(ctx context.Context, login, password string) (*entity.User, error)
	}

	Products interface {
		List(ctx context.Context) ([]entity.Product, error)
		Filter(actor *entity.User, products []entity.Product, query entity.Query) []entity.Product
		Save(ctx context.Context, actor *entity.User, in entity.ProductInput, isNew bool, photo []byte) error
		Delete(ctx context.Context, actor *entity.User, article string) error
		PreparePhoto(source []byte) ([]byte, error)
		PhotoPath(name string) string
	}

	Orders interface {
		List(ctx context.Context, actor *entity.User) ([]entity.Order, error)
		Save(ctx context.Context, actor *entity.User, in entity.OrderInput) error
		Delete(ctx context.Context, actor *entity.User, id int) error
	}

	Lookups interface {
		All(ctx context.Context) (*entity.Lookups, error)
	}
)

type App struct {
	win        fyne.Window
	uc         UseCases
	logo       string
	user       *entity.User
	lookups    *entity.Lookups
	lastDialog shownDialog
}

func New(fyneApp fyne.App, uc UseCases, logoPath string) *App {
	a := &App{win: fyneApp.NewWindow("Вход"), uc: uc, logo: logoPath}
	if icon, err := fyne.LoadResourceFromPath(logoPath); err == nil {
		a.win.SetIcon(icon)
	}
	a.win.Resize(fyne.NewSize(windowWidth, windowHeight))
	a.win.CenterOnScreen()
	a.showLogin()
	return a
}

func (a *App) Window() fyne.Window { return a.win }

func ShowFailure(fyneApp fyne.App, err error) {
	win := fyneApp.NewWindow("Ошибка")
	win.Resize(fyne.NewSize(windowWidth/2, windowHeight/4))
	win.SetContent(container.NewCenter(container.NewVBox(
		newBoldLabel("Приложение не удалось запустить"),
		newWrappedLabel(err.Error()),
		newButton("Закрыть", fyneApp.Quit),
	)))
	win.SetCloseIntercept(fyneApp.Quit)
	win.Show()
}

func (a *App) userName() string {
	if a.user == nil {
		return guestName
	}
	return a.user.FullName
}

func (a *App) setPage(title string, header, body fyne.CanvasObject) {
	a.win.SetTitle(title)
	a.win.SetContent(container.NewBorder(header, nil, nil, nil, body))
}

func (a *App) header(title string, back func()) fyne.CanvasObject {
	logo := canvas.NewImageFromFile(a.logo)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(logoHeight, logoHeight))

	heading := canvas.NewText(title, colorBlack)
	heading.TextSize = 22
	heading.TextStyle = fyne.TextStyle{Bold: true}

	right := []fyne.CanvasObject{widget.NewLabelWithStyle(a.userName(), fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})}
	if back != nil {
		right = append(right, newButton("Назад", back))
	} else {
		right = append(right, newButton("Выйти", a.logout))
	}
	bar := container.NewHBox(logo, heading, layout.NewSpacer(), container.NewHBox(right...))
	return background(colorAdditional, container.NewPadded(bar))
}

func (a *App) logout() {
	a.user = nil
	a.showLogin()
}

func labeled(caption string, field fyne.CanvasObject) fyne.CanvasObject {
	return container.NewBorder(nil, nil, widget.NewLabel(caption), nil, field)
}

func (a *App) backToProducts() { a.showProducts() }

func (a *App) backToOrders() { a.showOrders() }
