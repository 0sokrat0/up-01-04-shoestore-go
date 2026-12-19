package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
)

const (
	WindowWidth  = 1120
	WindowHeight = 760
	logoHeight   = 48
	guestName    = "Гость"
)

var dialogSize = fyne.NewSize(480, 170)

// Dialog is the last message shown to the user; tests read it.
type Dialog struct {
	Title string
	Text  string
}

// Shell is the window shared by all pages with the signed-in user.
type Shell struct {
	Win        fyne.Window
	User       *entity.User
	Lookups    *entity.Lookups
	Logo       string
	LastDialog Dialog
	OnLogout   func()
}

func NewShell(win fyne.Window, logo string) *Shell {
	return &Shell{Win: win, Logo: logo}
}

func (s *Shell) UserName() string {
	if s.User == nil {
		return guestName
	}
	return s.User.FullName
}

func (s *Shell) SetPage(title string, header, body fyne.CanvasObject) {
	s.Win.SetTitle(title)
	s.Win.SetContent(container.NewBorder(header, nil, nil, nil, body))
}

// Header builds the bar with the logo, the title and the user name; the
// button on the right goes back, or signs out when back is nil.
func (s *Shell) Header(title string, back func()) fyne.CanvasObject {
	logo := canvas.NewImageFromFile(s.Logo)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(logoHeight, logoHeight))

	heading := canvas.NewText(title, ColorBlack)
	heading.TextSize = 22
	heading.TextStyle = fyne.TextStyle{Bold: true}

	right := []fyne.CanvasObject{widget.NewLabelWithStyle(s.UserName(), fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})}
	if back != nil {
		right = append(right, NewButton("Назад", back))
	} else {
		right = append(right, NewButton("Выйти", s.OnLogout))
	}
	bar := container.NewHBox(logo, heading, layout.NewSpacer(), container.NewHBox(right...))
	return Background(ColorAdditional, container.NewPadded(bar))
}

func (s *Shell) message(icon fyne.Resource, title, text string) {
	s.LastDialog = Dialog{Title: title, Text: text}
	body := container.NewBorder(nil, nil, widget.NewIcon(icon), nil, NewWrappedLabel(text))
	d := dialog.NewCustom(title, "OK", body, s.Win)
	d.Resize(dialogSize)
	d.Show()
}

func (s *Shell) Inform(title, text string) { s.message(theme.InfoIcon(), title, text) }

func (s *Shell) Warn(title, text string) { s.message(theme.WarningIcon(), title, text) }

func (s *Shell) Fail(err error) { s.message(theme.ErrorIcon(), "Ошибка", err.Error()) }

func (s *Shell) Confirm(title, text string, onYes func()) {
	s.LastDialog = Dialog{Title: title, Text: text}
	body := container.NewBorder(nil, nil, widget.NewIcon(theme.QuestionIcon()), nil, NewWrappedLabel(text))
	d := dialog.NewCustomConfirm(title, "Да", "Нет", body, func(yes bool) {
		if yes {
			onYes()
		}
	}, s.Win)
	d.Resize(dialogSize)
	d.Show()
}

// Report shows err as a warning when it is a mistake of the user and as an
// error otherwise. It returns true when err is nil.
func (s *Shell) Report(title string, err error) bool {
	if err == nil {
		return true
	}
	if inputErr, ok := entity.AsInputError(err); ok {
		s.Warn(title, inputErr.Msg)
		return false
	}
	s.Fail(err)
	return false
}
