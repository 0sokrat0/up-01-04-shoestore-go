package gui

import (
	"context"
	"fmt"
	"strings"

	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
)

const (
	uiDateLayout = "02.01.2006"
)

type ordersPage struct {
	app      *App
	orders   []entity.Order
	selected int
	rows     map[int]*selectable
	list     *fyne.Container
}

func (a *App) showOrders() *ordersPage {
	p := &ordersPage{app: a, list: container.NewVBox()}
	if !p.reload() {
		return nil
	}

	var top fyne.CanvasObject = a.header("Заказы", a.backToProducts)
	if a.user.IsAdmin() {
		buttons := container.NewHBox(
			newButton("Добавить заказ", func() { a.showOrderForm(nil) }),
			newButton("Удалить заказ", p.deleteSelected))
		top = container.NewVBox(top, container.NewPadded(buttons))
	}
	a.setPage("Заказы", top, container.NewVScroll(p.list))
	return p
}

func (p *ordersPage) reload() bool {
	orders, err := p.app.uc.Orders.List(context.Background(), p.app.user)
	if err != nil {
		p.app.fail(err)
		return false
	}
	p.orders = orders
	p.rows = make(map[int]*selectable, len(orders))
	cards := make([]fyne.CanvasObject, 0, len(orders))
	for _, order := range orders {
		row := p.row(order)
		p.rows[order.ID] = row
		cards = append(cards, row)
	}
	p.list.Objects = cards
	p.list.Refresh()
	return true
}

func (p *ordersPage) row(order entity.Order) *selectable {
	articles := make([]string, len(order.Lines))
	for i, line := range order.Lines {
		articles[i] = line.Article
	}
	details := bordered(container.NewVBox(
		newBoldLabel("Артикул заказа: "+strings.Join(articles, ", ")),
		newWrappedLabel("Статус заказа: "+order.Status),
		newWrappedLabel("Адрес пункта выдачи: "+order.Address),
		newWrappedLabel("Дата заказа: "+order.OrderedOn.Format(uiDateLayout))))
	size := canvas.NewRectangle(color.Transparent)
	size.SetMinSize(fyne.NewSize(discountBoxWidth, 0))
	label := widget.NewLabelWithStyle("Дата доставки:\n"+order.DeliverOn.Format(uiDateLayout), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	delivery := bordered(container.NewStack(size, container.NewCenter(label)))
	return newSelectable(colorWhite, container.NewBorder(nil, nil, nil, delivery, details),
		func() {
			p.selected = order.ID
			for id, row := range p.rows {
				row.setSelected(id == p.selected)
			}
		},
		func() {
			if p.app.user.IsAdmin() {
				p.app.showOrderForm(&order)
			}
		})
}

func (p *ordersPage) deleteSelected() {
	if p.selected == 0 {
		p.app.inform("Заказ не выбран", "Выберите в списке заказ, который нужно удалить.")
		return
	}
	id := p.selected
	p.app.confirm("Подтверждение удаления", fmt.Sprintf("Удалить заказ № %d? Это действие нельзя отменить.", id), func() {
		err := p.app.uc.Orders.Delete(context.Background(), p.app.user, id)
		if !p.app.report("Ошибка", err) {
			return
		}
		p.selected = 0
		p.reload()
	})
}

func composition(lines []entity.OrderLine) string {
	parts := make([]string, len(lines))
	for i, line := range lines {
		parts[i] = fmt.Sprintf("%s, %d", line.Article, line.Quantity)
	}
	return strings.Join(parts, ", ")
}

func newOrderEntries() (*widget.Entry, *widget.Entry, *widget.Entry) {
	composition := widget.NewEntry()
	composition.SetPlaceHolder("А112Т4, 2, G843H5, 1")
	ordered := widget.NewEntry()
	ordered.SetPlaceHolder("ДД.ММ.ГГГГ")
	deliver := widget.NewEntry()
	deliver.SetPlaceHolder("ДД.ММ.ГГГГ")
	return composition, ordered, deliver
}
