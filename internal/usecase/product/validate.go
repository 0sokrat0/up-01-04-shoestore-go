package product

import (
	"strconv"
	"strings"

	"shoestore/internal/entity"
)

const (
	maxDiscount     = 100
	kopecksPerRuble = 100
)

func parsePrice(text string) (int64, error) {
	const hint = "Цена должна быть числом больше 0, можно с копейками, например 1999,90. Отрицательная цена недопустима."

	text = strings.ReplaceAll(strings.TrimSpace(text), ",", ".")
	whole, fraction, _ := strings.Cut(text, ".")
	if !isDigits(whole) || (strings.Contains(text, ".") && !isDigits(fraction)) {
		return 0, entity.Inputf(hint)
	}
	if len(fraction) > 2 {
		return 0, entity.Inputf("В цене допускаются только сотые доли: не больше двух знаков после запятой.")
	}
	rubles, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, entity.Inputf(hint)
	}
	kopecks := int64(0)
	if fraction != "" {
		kopecks, _ = strconv.ParseInt((fraction + "0")[:2], 10, 64)
	}
	total := rubles*kopecksPerRuble + kopecks
	if total <= 0 {
		return 0, entity.Inputf(hint)
	}
	return total, nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func parseDiscount(text string) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || value < 0 || value > maxDiscount {
		return 0, entity.Inputf("Скидка должна быть целым числом от 0 до 100.")
	}
	return value, nil
}
