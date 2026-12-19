package gui

import (
	"context"
	"time"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
)

// orderForm is the window for adding and editing an order.
type orderForm struct {
	app         *App
	order       *entity.Order // nil when an order is added
	composition *widget.Entry
	ordered     *widget.Entry
	deliver     *widget.Entry
	status      *widget.Select
	pickup      *widget.Select
}

// showOrderForm opens the form for a new order, or for order.
func (a *App) showOrderForm(order *entity.Order) *orderForm {
	f := &orderForm{app: a, order: order}
	f.composition, f.ordered, f.deliver = newOrderEntries()
	f.status = newOptionSelect(a.lookups.Statuses)
	f.pickup = newOptionSelect(a.lookups.PickupPoints)

	title := "Добавление заказа"
	if order == nil {
		f.ordered.SetText(time.Now().Format(uiDateLayout))
	} else {
		title = "Редактирование заказа"
		f.composition.SetText(composition(order.Lines))
		f.ordered.SetText(order.OrderedOn.Format(uiDateLayout))
		f.deliver.SetText(order.DeliverOn.Format(uiDateLayout))
		f.status.SetSelected(titleOf(a.lookups.Statuses, order.StatusID))
		f.pickup.SetSelected(titleOf(a.lookups.PickupPoints, order.PickupPointID))
	}

	form := widget.NewForm(
		widget.NewFormItem("Артикулы и количество", f.composition),
		widget.NewFormItem("Статус заказа", f.status),
		widget.NewFormItem("Адрес пункта выдачи", f.pickup),
		widget.NewFormItem("Дата заказа", f.ordered),
		widget.NewFormItem("Дата выдачи", f.deliver),
	)
	buttons := container.NewHBox(newButton("Сохранить", f.save), newButton("Назад", a.backToOrders))
	a.setPage(title, a.header(title, a.backToOrders), container.NewPadded(container.NewVBox(form, buttons)))
	return f
}

func (f *orderForm) save() {
	input := entity.OrderInput{
		Composition:   f.composition.Text,
		StatusID:      optionID(f.app.lookups.Statuses, f.status.Selected),
		PickupPointID: optionID(f.app.lookups.PickupPoints, f.pickup.Selected),
		OrderedOn:     isoDate(f.ordered.Text),
		DeliverOn:     isoDate(f.deliver.Text),
	}
	if f.order != nil {
		input.ID = f.order.ID
	}
	err := f.app.uc.Orders.Save(context.Background(), f.app.user, input)
	if f.app.report("Проверьте данные", err) {
		f.app.showOrders()
	}
}

// isoDate converts a date typed as ДД.ММ.ГГГГ to the format of the use
// cases. Text that is not a date is returned unchanged and rejected there.
func isoDate(text string) string {
	date, err := time.Parse(uiDateLayout, text)
	if err != nil {
		return text
	}
	return date.Format(entity.DateLayout)
}
