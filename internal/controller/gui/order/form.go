package order

import (
	"context"
	"time"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/controller/gui/ui"
	"shoestore/internal/entity"
)

type Form struct {
	*Pages
	order       *entity.Order // nil when an order is added
	composition *widget.Entry
	ordered     *widget.Entry
	deliver     *widget.Entry
	status      *widget.Select
	pickup      *widget.Select
}

func (pg *Pages) ShowForm(order *entity.Order) *Form {
	f := &Form{Pages: pg, order: order}
	f.composition, f.ordered, f.deliver = newOrderEntries()
	f.status = ui.NewOptionSelect(pg.shell.Lookups.Statuses)
	f.pickup = ui.NewOptionSelect(pg.shell.Lookups.PickupPoints)

	title := "Добавление заказа"
	if order == nil {
		f.ordered.SetText(time.Now().Format(uiDateLayout))
	} else {
		title = "Редактирование заказа"
		f.composition.SetText(composition(order.Lines))
		f.ordered.SetText(order.OrderedOn.Format(uiDateLayout))
		f.deliver.SetText(order.DeliverOn.Format(uiDateLayout))
		f.status.SetSelected(ui.TitleOf(pg.shell.Lookups.Statuses, order.StatusID))
		f.pickup.SetSelected(ui.TitleOf(pg.shell.Lookups.PickupPoints, order.PickupPointID))
	}

	form := widget.NewForm(
		widget.NewFormItem("Артикулы и количество", f.composition),
		widget.NewFormItem("Статус заказа", f.status),
		widget.NewFormItem("Адрес пункта выдачи", f.pickup),
		widget.NewFormItem("Дата заказа", f.ordered),
		widget.NewFormItem("Дата выдачи", f.deliver),
	)
	buttons := container.NewHBox(ui.NewButton("Сохранить", f.save), ui.NewButton("Назад", pg.back))
	pg.shell.SetPage(title, pg.shell.Header(title, pg.back), container.NewPadded(container.NewVBox(form, buttons)))
	return f
}

func (f *Form) save() {
	input := entity.OrderInput{
		Composition:   f.composition.Text,
		StatusID:      ui.OptionID(f.shell.Lookups.Statuses, f.status.Selected),
		PickupPointID: ui.OptionID(f.shell.Lookups.PickupPoints, f.pickup.Selected),
		OrderedOn:     isoDate(f.ordered.Text),
		DeliverOn:     isoDate(f.deliver.Text),
	}
	if f.order != nil {
		input.ID = f.order.ID
	}
	err := f.uc.Save(context.Background(), f.shell.User, input)
	if f.shell.Report("Проверьте данные", err) {
		f.ShowList()
	}
}

func isoDate(text string) string {
	date, err := time.Parse(uiDateLayout, text)
	if err != nil {
		return text
	}
	return date.Format(entity.DateLayout)
}
