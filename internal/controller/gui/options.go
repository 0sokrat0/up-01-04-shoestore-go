package gui

import (
	"slices"

	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
)

// selectPlaceholder is shown in a drop-down list with nothing chosen.
const selectPlaceholder = "— выберите —"

// newOptionSelect creates a drop-down list showing the titles of options.
func newOptionSelect(options []entity.Option) *widget.Select {
	titles := make([]string, len(options))
	for i, option := range options {
		titles[i] = option.Title
	}
	list := widget.NewSelect(titles, nil)
	list.PlaceHolder = selectPlaceholder
	return list
}

// titleOf returns the title of the option with the id.
func titleOf(options []entity.Option, id int) string {
	for _, option := range options {
		if option.ID == id {
			return option.Title
		}
	}
	return ""
}

// optionID returns the id of the option with the title, or 0.
func optionID(options []entity.Option, title string) int {
	for _, option := range options {
		if option.Title == title {
			return option.ID
		}
	}
	return 0
}

func categoryOptions(categories []entity.CategoryOption) []entity.Option {
	options := make([]entity.Option, len(categories))
	for i, category := range categories {
		options[i] = category.Option
	}
	return options
}

func sortSizes(sizes []entity.SizeInput) {
	slices.SortFunc(sizes, func(a, b entity.SizeInput) int { return a.Size - b.Size })
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
