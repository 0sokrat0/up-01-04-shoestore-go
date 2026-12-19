package product

import (
	"context"
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/controller/gui/ui"
	"shoestore/internal/entity"
)

const (
	listWidth        = 220
	photoWidth       = 150
	photoHeight      = 100
	discountBoxWidth = 130
	searchHint       = "Поиск"
	sortNone         = "Без сортировки"
	sortAscending    = "Остаток: по возрастанию"
	sortDescending   = "Остаток: по убыванию"
)

type List struct {
	*Pages
	all      []entity.Product
	query    entity.Query
	selected string
	rows     map[string]*ui.Selectable
	list     *fyne.Container
}

func (pg *Pages) ShowList() *List {
	p := &List{Pages: pg, query: entity.Query{Supplier: entity.AllSuppliers}}
	p.list = container.NewVBox()
	if !p.reload() {
		return nil
	}

	var top fyne.CanvasObject = pg.shell.Header("Список товаров", nil)
	if pg.shell.User.CanSearch() {
		top = container.NewVBox(top, p.tools())
	}
	pg.shell.SetPage("Список товаров", top, container.NewVScroll(p.list))
	return p
}

func (p *List) reload() bool {
	products, err := p.uc.List(context.Background())
	if err != nil {
		p.shell.Fail(err)
		return false
	}
	p.all = products
	p.render()
	return true
}

func (p *List) tools() fyne.CanvasObject {
	search := widget.NewEntry()
	search.SetPlaceHolder(searchHint)
	search.OnChanged = func(text string) {
		p.query.Search = text
		p.render()
	}

	sorting := widget.NewSelect([]string{sortNone, sortAscending, sortDescending}, func(choice string) {
		p.query.Sort = map[string]string{sortAscending: entity.SortStockAsc, sortDescending: entity.SortStockDesc}[choice]
		p.render()
	})
	sorting.SetSelected(sortNone)

	suppliers := []string{entity.AllSuppliers}
	for _, supplier := range p.shell.Lookups.Suppliers {
		suppliers = append(suppliers, supplier.Title)
	}
	filter := widget.NewSelect(suppliers, func(choice string) {
		p.query.Supplier = choice
		p.render()
	})
	filter.SetSelected(entity.AllSuppliers)

	buttons := []fyne.CanvasObject{
		container.NewGridWrap(fyne.NewSize(listWidth, sorting.MinSize().Height), sorting),
		container.NewGridWrap(fyne.NewSize(listWidth, filter.MinSize().Height), filter),
		ui.NewButton("Заказы", p.showOrders)}
	if p.shell.User.IsAdmin() {
		buttons = append(buttons,
			ui.NewButton("Добавить товар", func() { p.ShowForm(nil) }),
			ui.NewButton("Удалить товар", p.deleteSelected))
	}
	return container.NewBorder(nil, nil, nil, container.NewHBox(buttons...), search)
}

func (p *List) render() {
	products := p.uc.Filter(p.shell.User, p.all, p.query)
	p.rows = make(map[string]*ui.Selectable, len(products))
	cards := make([]fyne.CanvasObject, 0, len(products))
	for _, product := range products {
		card := p.card(product)
		p.rows[product.Article] = card
		cards = append(cards, card)
	}
	p.list.Objects = cards
	p.list.Refresh()
	p.markSelected()
}

func (p *List) markSelected() {
	for article, row := range p.rows {
		row.SetSelected(article == p.selected)
	}
}

func (p *List) card(product entity.Product) *ui.Selectable {
	var fill color.Color = ui.ColorWhite
	if product.IsBigDiscount() {
		fill = ui.ColorBigDiscount
	}
	if product.IsOutOfStock() {
		fill = ui.ColorOutOfStock
	}

	photo := canvas.NewImageFromFile(p.uc.PhotoPath(product.Photo))
	photo.FillMode = canvas.ImageFillContain
	photo.SetMinSize(fyne.NewSize(photoWidth, photoHeight))
	photoBox := ui.Bordered(photo)

	texts := ui.Bordered(container.NewVBox(
		ui.NewBoldLabel(product.Category+" | "+product.Title),
		ui.NewWrappedLabel("Описание товара: "+product.Description),
		ui.NewWrappedLabel("Производитель: "+product.Manufacturer),
		ui.NewWrappedLabel("Поставщик: "+product.Supplier),
		priceRow(&product),
		ui.NewWrappedLabel("Единица измерения: "+product.Unit),
		ui.NewWrappedLabel(fmt.Sprintf("Количество на складе: %d", product.Stock)),
	))

	discount := canvas.NewText(fmt.Sprintf("%d%%", product.Discount), ui.ColorBlack)
	discount.TextSize = 20
	discount.Alignment = fyne.TextAlignCenter
	caption := widget.NewLabelWithStyle("Действующая\nскидка", fyne.TextAlignCenter, fyne.TextStyle{})
	size := canvas.NewRectangle(color.Transparent)
	size.SetMinSize(fyne.NewSize(discountBoxWidth, photoHeight))
	discountBox := ui.Bordered(container.NewStack(size, container.NewCenter(container.NewVBox(caption, discount))))

	content := container.NewBorder(nil, nil, photoBox, discountBox, texts)
	return ui.NewSelectable(fill, content,
		func() {
			p.selected = product.Article
			p.markSelected()
		},
		func() {
			if p.shell.User.IsAdmin() {
				p.ShowForm(&product)
			}
		})
}

func priceRow(product *entity.Product) fyne.CanvasObject {
	if product.Discount == 0 {
		return widget.NewLabel("Цена: " + formatMoney(product.PriceKopecks))
	}
	old := ui.Background(ui.ColorWhite, container.NewPadded(ui.NewStruckText(formatMoney(product.PriceKopecks), ui.ColorRed)))
	return container.NewHBox(widget.NewLabel("Цена:"), old, widget.NewLabel(formatMoney(product.DiscountedKopecks())))
}

func formatMoney(kopecks int64) string {
	rubles := fmt.Sprint(kopecks / 100)
	var grouped []byte
	for i, digit := range []byte(rubles) {
		if i > 0 && (len(rubles)-i)%3 == 0 {
			grouped = append(grouped, ' ')
		}
		grouped = append(grouped, digit)
	}
	return fmt.Sprintf("%s,%02d", grouped, kopecks%100)
}

func (p *List) deleteSelected() {
	var product *entity.Product
	for i := range p.all {
		if p.all[i].Article == p.selected {
			product = &p.all[i]
		}
	}
	if product == nil {
		p.shell.Inform("Товар не выбран", "Выберите в списке товар, который нужно удалить.")
		return
	}
	text := fmt.Sprintf("Удалить товар «%s» (%s)? Это действие нельзя отменить.", product.Title, product.Article)
	p.shell.Confirm("Подтверждение удаления", text, func() {
		err := p.uc.Delete(context.Background(), p.shell.User, product.Article)
		if !p.shell.Report("Удаление запрещено", err) {
			return
		}
		p.selected = ""
		p.reload()
	})
}
