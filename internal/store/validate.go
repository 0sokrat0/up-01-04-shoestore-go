package store

import (
	"strconv"
	"strings"
	"time"
)

// DateLayout is the format of dates exchanged with the interface.
const DateLayout = "2006-01-02"

const (
	maxDiscount     = 100
	kopecksPerRuble = 100
)

// ParsePrice converts text such as "1999,90" or "1999.9" to kopecks. The
// comma and the point are both accepted as the decimal separator.
func ParsePrice(text string) (int64, error) {
	const hint = "Цена должна быть числом больше 0, можно с копейками, например 1999,90. Отрицательная цена недопустима."

	text = strings.ReplaceAll(strings.TrimSpace(text), ",", ".")
	whole, fraction, _ := strings.Cut(text, ".")
	if !isDigits(whole) || (strings.Contains(text, ".") && !isDigits(fraction)) {
		return 0, inputErrorf(hint)
	}
	if len(fraction) > 2 {
		return 0, inputErrorf("В цене допускаются только сотые доли: не больше двух знаков после запятой.")
	}
	rubles, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, inputErrorf(hint)
	}
	kopecks := int64(0)
	if fraction != "" {
		kopecks, _ = strconv.ParseInt((fraction + "0")[:2], 10, 64)
	}
	total := rubles*kopecksPerRuble + kopecks
	if total <= 0 {
		return 0, inputErrorf(hint)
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

// ParseDiscount converts text to a discount in percent from 0 to 100.
func ParseDiscount(text string) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || value < 0 || value > maxDiscount {
		return 0, inputErrorf("Скидка должна быть целым числом от 0 до 100.")
	}
	return value, nil
}

// OrderLine is one position of an order.
type OrderLine struct {
	Article  string
	Quantity int
}

// ParseComposition converts the text "article, quantity, ..." to order
// lines. Every article must be present in known.
func ParseComposition(text string, known map[string]bool) ([]OrderLine, error) {
	var parts []string
	for _, part := range strings.Split(text, ",") {
		if part = strings.TrimSpace(part); part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 || len(parts)%2 != 0 {
		return nil, inputErrorf("Укажите артикулы и количество парами через запятую, например: А112Т4, 2, G843H5, 1.")
	}

	seen := make(map[string]bool)
	lines := make([]OrderLine, 0, len(parts)/2)
	for i := 0; i < len(parts); i += 2 {
		article := parts[i]
		if !known[article] {
			return nil, inputErrorf("Товара с артикулом «%s» нет в базе. Проверьте артикул.", article)
		}
		quantity, err := strconv.Atoi(parts[i+1])
		if err != nil || quantity <= 0 {
			return nil, inputErrorf("Количество для артикула «%s» должно быть целым числом больше 0.", article)
		}
		if seen[article] {
			return nil, inputErrorf("Артикул «%s» указан дважды. Объедините количество в одну пару.", article)
		}
		seen[article] = true
		lines = append(lines, OrderLine{Article: article, Quantity: quantity})
	}
	return lines, nil
}

// ParseDates converts the order and delivery dates and checks their order.
func ParseDates(ordered, delivery string) (time.Time, time.Time, error) {
	orderedOn, err1 := time.Parse(DateLayout, ordered)
	deliverOn, err2 := time.Parse(DateLayout, delivery)
	if err1 != nil || err2 != nil {
		return time.Time{}, time.Time{}, inputErrorf("Укажите дату заказа и дату выдачи.")
	}
	if deliverOn.Before(orderedOn) {
		return time.Time{}, time.Time{}, inputErrorf("Дата выдачи не может быть раньше даты заказа.")
	}
	return orderedOn, deliverOn, nil
}
