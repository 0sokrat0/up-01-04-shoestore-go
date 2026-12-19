package product

import (
	"slices"

	"shoestore/internal/entity"
)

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
