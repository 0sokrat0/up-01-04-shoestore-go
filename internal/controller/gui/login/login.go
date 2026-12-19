// Package login holds the sign-in window.
package login

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/controller/gui/ui"
	"shoestore/internal/entity"
)

// UseCase is what the window needs from the sign-in logic.
type UseCase interface {
	Login(ctx context.Context, login, password string) (*entity.User, error)
}

// Page is the sign-in window; onSignedIn gets the user, or nil for a guest.
type Page struct {
	shell      *ui.Shell
	uc         UseCase
	onSignedIn func(*entity.User)
}

func New(shell *ui.Shell, uc UseCase, onSignedIn func(*entity.User)) *Page {
	return &Page{shell: shell, uc: uc, onSignedIn: onSignedIn}
}

const (
	loginFormWidth  = 360
	loginFormHeight = 420
	loginLogoHeight = 110
)

func (p *Page) Show() {
	p.shell.User = nil

	login := widget.NewEntry()
	login.SetPlaceHolder("Логин")
	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("Пароль")

	signIn := func() { p.SignIn(login.Text, password.Text) }
	login.OnSubmitted = func(string) { signIn() }
	password.OnSubmitted = func(string) { signIn() }

	logo := canvas.NewImageFromFile(p.shell.Logo)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(loginLogoHeight, loginLogoHeight))

	title := widget.NewLabelWithStyle("Обувь", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	form := container.NewVBox(logo, title, login, password,
		ui.NewButton("Войти", signIn),
		ui.NewButton("Войти как гость", func() { p.onSignedIn(nil) }))

	p.shell.Win.SetTitle("Вход")
	p.shell.Win.SetContent(container.NewCenter(container.NewGridWrap(fyne.NewSize(loginFormWidth, loginFormHeight), form)))
}

func (p *Page) SignIn(login, password string) {
	if login == "" || password == "" {
		p.shell.Inform("Не все поля заполнены", "Введите логин и пароль или нажмите «Войти как гость».")
		return
	}
	user, err := p.uc.Login(context.Background(), login, password)
	if !p.shell.Report("Вход не выполнен", err) {
		return
	}
	p.onSignedIn(user)
}
