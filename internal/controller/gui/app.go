// Package gui implements the windows of the application with Fyne.
package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
	"shoestore/internal/usecase"
)

const (
	windowWidth  = 1120
	windowHeight = 760
	logoHeight   = 48
	guestName    = "Гость"
)

// UseCases are the use cases the windows work with.
type UseCases struct {
	Auth     usecase.Auth
	Products usecase.Products
	Orders   usecase.Orders
	Lookups  usecase.Lookups
}

// App is the application window together with the signed-in user.
type App struct {
	win        fyne.Window
	uc         UseCases
	logo       string
	user       *entity.User
	lookups    *entity.Lookups
	lastDialog shownDialog
}

// New creates the main window of the application. The logo and the window
// icon are read from the file logoPath.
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

// Window returns the main window.
func (a *App) Window() fyne.Window { return a.win }

// ShowFailure opens a window that reports err and closes the application.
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

// header builds the green bar with the logo, the title and the user.
// The back button is shown when back is not nil.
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

// labeled puts a caption in front of a field.
func labeled(caption string, field fyne.CanvasObject) fyne.CanvasObject {
	return container.NewBorder(nil, nil, widget.NewLabel(caption), nil, field)
}

// backToProducts and backToOrders open a list from a button.
func (a *App) backToProducts() { a.showProducts() }

func (a *App) backToOrders() { a.showOrders() }
