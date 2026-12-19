package gui

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
)

const (
	loginFormWidth  = 360
	loginFormHeight = 420
	loginLogoHeight = 110
)

// showLogin opens the sign-in window, the first one the user sees.
func (a *App) showLogin() {
	a.user = nil

	login := widget.NewEntry()
	login.SetPlaceHolder("Логин")
	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("Пароль")

	signIn := func() { a.signIn(login.Text, password.Text) }
	login.OnSubmitted = func(string) { signIn() }
	password.OnSubmitted = func(string) { signIn() }

	logo := canvas.NewImageFromFile(a.logo)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(loginLogoHeight, loginLogoHeight))

	title := widget.NewLabelWithStyle("Обувь", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	form := container.NewVBox(logo, title, login, password,
		newButton("Войти", signIn),
		newButton("Войти как гость", func() { a.openProducts(nil) }))

	a.win.SetTitle("Вход")
	a.win.SetContent(container.NewCenter(container.NewGridWrap(fyne.NewSize(loginFormWidth, loginFormHeight), form)))
}

func (a *App) signIn(login, password string) {
	if login == "" || password == "" {
		a.inform("Не все поля заполнены", "Введите логин и пароль или нажмите «Войти как гость».")
		return
	}
	user, err := a.uc.Auth.Login(context.Background(), login, password)
	if !a.report("Вход не выполнен", err) {
		return
	}
	a.openProducts(user)
}

// openProducts remembers the user and opens the product list.
func (a *App) openProducts(user *entity.User) {
	a.user = user
	if a.lookups == nil {
		lookups, err := a.uc.Lookups.All(context.Background())
		if err != nil {
			a.fail(err)
			return
		}
		a.lookups = lookups
	}
	a.showProducts()
}
