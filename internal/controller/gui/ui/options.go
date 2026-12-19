package ui

import (
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
)

const selectPlaceholder = "— выберите —"

func NewOptionSelect(options []entity.Option) *widget.Select {
	titles := make([]string, len(options))
	for i, option := range options {
		titles[i] = option.Title
	}
	list := widget.NewSelect(titles, nil)
	list.PlaceHolder = selectPlaceholder
	return list
}

func TitleOf(options []entity.Option, id int) string {
	for _, option := range options {
		if option.ID == id {
			return option.Title
		}
	}
	return ""
}

func OptionID(options []entity.Option, title string) int {
	for _, option := range options {
		if option.Title == title {
			return option.ID
		}
	}
	return 0
}
