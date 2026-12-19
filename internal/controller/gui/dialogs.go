package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
)

var dialogSize = fyne.NewSize(480, 170)

type shownDialog struct {
	Title string
	Text  string
}

func (a *App) message(icon fyne.Resource, title, text string) {
	a.lastDialog = shownDialog{Title: title, Text: text}
	body := container.NewBorder(nil, nil, widget.NewIcon(icon), nil, newWrappedLabel(text))
	d := dialog.NewCustom(title, "OK", body, a.win)
	d.Resize(dialogSize)
	d.Show()
}

func (a *App) inform(title, text string) { a.message(theme.InfoIcon(), title, text) }

func (a *App) warn(title, text string) { a.message(theme.WarningIcon(), title, text) }

func (a *App) fail(err error) { a.message(theme.ErrorIcon(), "Ошибка", err.Error()) }

func (a *App) confirm(title, text string, onYes func()) {
	a.lastDialog = shownDialog{Title: title, Text: text}
	body := container.NewBorder(nil, nil, widget.NewIcon(theme.QuestionIcon()), nil, newWrappedLabel(text))
	d := dialog.NewCustomConfirm(title, "Да", "Нет", body, func(yes bool) {
		if yes {
			onYes()
		}
	}, a.win)
	d.Resize(dialogSize)
	d.Show()
}

func (a *App) report(title string, err error) bool {
	if err == nil {
		return true
	}
	if inputErr, ok := entity.AsInputError(err); ok {
		a.warn(title, inputErr.Msg)
		return false
	}
	a.fail(err)
	return false
}
