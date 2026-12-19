package order

import (
	"context"
	"fmt"
	"strings"

	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/controller/gui/ui"
	"shoestore/internal/entity"
)

const (
	uiDateLayout     = "02.01.2006"
	deliveryBoxWidth = 130
)

type List struct {
	*Pages
	orders   []entity.Order
	selected int
	rows     map[int]*ui.Selectable
	list     *fyne.Container
}

func (pg *Pages) ShowList() *List {
	p := &List{Pages: pg, list: container.NewVBox()}
	if !p.reload() {
		return nil
	}

	var top fyne.CanvasObject = pg.shell.Header("Заказы", pg.showProducts)
	if pg.shell.User.IsAdmin() {
		buttons := container.NewHBox(
			ui.NewButton("Добавить заказ", func() { pg.ShowForm(nil) }),
			ui.NewButton("Удалить заказ", p.deleteSelected))
		top = container.NewVBox(top, container.NewPadded(buttons))
	}
	pg.shell.SetPage("Заказы", top, container.NewVScroll(p.list))
	return p
}

func (p *List) reload() bool {
	orders, err := p.uc.List(context.Background(), p.shell.User)
	if err != nil {
		p.shell.Fail(err)
		return false
	}
	p.orders = orders
	p.rows = make(map[int]*ui.Selectable, len(orders))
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

func (p *List) row(order entity.Order) *ui.Selectable {
	articles := make([]string, len(order.Lines))
	for i, line := range order.Lines {
		articles[i] = line.Article
	}
	details := ui.Bordered(container.NewVBox(
		ui.NewBoldLabel("Артикул заказа: "+strings.Join(articles, ", ")),
		ui.NewWrappedLabel("Статус заказа: "+order.Status),
		ui.NewWrappedLabel("Адрес пункта выдачи: "+order.Address),
		ui.NewWrappedLabel("Дата заказа: "+order.OrderedOn.Format(uiDateLayout))))
	size := canvas.NewRectangle(color.Transparent)
	size.SetMinSize(fyne.NewSize(deliveryBoxWidth, 0))
	label := widget.NewLabelWithStyle("Дата доставки:\n"+order.DeliverOn.Format(uiDateLayout), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	delivery := ui.Bordered(container.NewStack(size, container.NewCenter(label)))
	return ui.NewSelectable(ui.ColorWhite, container.NewBorder(nil, nil, nil, delivery, details),
		func() {
			p.selected = order.ID
			for id, row := range p.rows {
				row.SetSelected(id == p.selected)
			}
		},
		func() {
			if p.shell.User.IsAdmin() {
				p.ShowForm(&order)
			}
		})
}

func (p *List) deleteSelected() {
	if p.selected == 0 {
		p.shell.Inform("Заказ не выбран", "Выберите в списке заказ, который нужно удалить.")
		return
	}
	id := p.selected
	p.shell.Confirm("Подтверждение удаления", fmt.Sprintf("Удалить заказ № %d? Это действие нельзя отменить.", id), func() {
		err := p.uc.Delete(context.Background(), p.shell.User, id)
		if !p.shell.Report("Ошибка", err) {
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
