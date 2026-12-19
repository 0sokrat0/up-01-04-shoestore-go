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

// shownDialog remembers the last message so that tests can check it.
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

// inform shows an information message.
func (a *App) inform(title, text string) { a.message(theme.InfoIcon(), title, text) }

// warn shows a warning about a mistake of the user.
func (a *App) warn(title, text string) { a.message(theme.WarningIcon(), title, text) }

// fail shows an error that the user cannot fix by changing the input.
func (a *App) fail(err error) { a.message(theme.ErrorIcon(), "Ошибка", err.Error()) }

// confirm asks a yes-or-no question and calls onYes if the answer is yes.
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

// report shows err as a warning if it is a mistake of the user and as an
// error otherwise. It returns false when there was an error.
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
