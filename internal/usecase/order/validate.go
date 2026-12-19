package order

import (
	"strconv"
	"strings"
	"time"

	"shoestore/internal/entity"
)

func parseComposition(text string, known map[string]bool) ([]entity.OrderLine, error) {
	var parts []string
	for _, part := range strings.Split(text, ",") {
		if part = strings.TrimSpace(part); part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 || len(parts)%2 != 0 {
		return nil, entity.Inputf("Укажите артикулы и количество парами через запятую, например: А112Т4, 2, G843H5, 1.")
	}

	seen := make(map[string]bool)
	lines := make([]entity.OrderLine, 0, len(parts)/2)
	for i := 0; i < len(parts); i += 2 {
		article := parts[i]
		if !known[article] {
			return nil, entity.Inputf("Товара с артикулом «%s» нет в базе. Проверьте артикул.", article)
		}
		quantity, err := strconv.Atoi(parts[i+1])
		if err != nil || quantity <= 0 {
			return nil, entity.Inputf("Количество для артикула «%s» должно быть целым числом больше 0.", article)
		}
		if seen[article] {
			return nil, entity.Inputf("Артикул «%s» указан дважды. Объедините количество в одну пару.", article)
		}
		seen[article] = true
		lines = append(lines, entity.OrderLine{Article: article, Quantity: quantity})
	}
	return lines, nil
}

func parseDates(ordered, delivery string) (time.Time, time.Time, error) {
	orderedOn, err1 := time.Parse(entity.DateLayout, ordered)
	deliverOn, err2 := time.Parse(entity.DateLayout, delivery)
	if err1 != nil || err2 != nil {
		return time.Time{}, time.Time{}, entity.Inputf("Укажите дату заказа и дату выдачи.")
	}
	if deliverOn.Before(orderedOn) {
		return time.Time{}, time.Time{}, entity.Inputf("Дата выдачи не может быть раньше даты заказа.")
	}
	return orderedOn, deliverOn, nil
}
