package gui

import (
	"context"
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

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

// productsPage is the product list with its search, filter and sort.
type productsPage struct {
	app      *App
	all      []entity.Product
	query    entity.Query
	selected string
	rows     map[string]*selectable
	list     *fyne.Container
}

// showProducts opens the product list for the current user. It returns
// nil if the products cannot be read.
func (a *App) showProducts() *productsPage {
	p := &productsPage{app: a, query: entity.Query{Supplier: entity.AllSuppliers}}
	p.list = container.NewVBox()
	if !p.reload() {
		return nil
	}

	var top fyne.CanvasObject = a.header("Список товаров", nil)
	if a.user.CanSearch() {
		top = container.NewVBox(top, p.tools())
	}
	a.setPage("Список товаров", top, container.NewVScroll(p.list))
	return p
}

// reload reads the products again and redraws the list.
func (p *productsPage) reload() bool {
	products, err := p.app.uc.Products.List(context.Background())
	if err != nil {
		p.app.fail(err)
		return false
	}
	p.all = products
	p.render()
	return true
}

// tools builds the bar with the search, sorting, filter and buttons.
func (p *productsPage) tools() fyne.CanvasObject {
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
	for _, supplier := range p.app.lookups.Suppliers {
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
		newButton("Заказы", p.app.backToOrders)}
	if p.app.user.IsAdmin() {
		buttons = append(buttons,
			newButton("Добавить товар", func() { p.app.showProductForm(nil) }),
			newButton("Удалить товар", p.deleteSelected))
	}
	return container.NewBorder(nil, nil, nil, container.NewHBox(buttons...), search)
}

// render shows the products that match the current query.
func (p *productsPage) render() {
	products := p.app.uc.Products.Filter(p.app.user, p.all, p.query)
	p.rows = make(map[string]*selectable, len(products))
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

func (p *productsPage) markSelected() {
	for article, row := range p.rows {
		row.setSelected(article == p.selected)
	}
}

// card builds the row of one product, highlighted by its discount and stock.
func (p *productsPage) card(product entity.Product) *selectable {
	var fill color.Color = colorWhite
	if product.IsBigDiscount() {
		fill = colorBigDiscount
	}
	if product.IsOutOfStock() {
		fill = colorOutOfStock
	}

	photo := canvas.NewImageFromFile(p.app.uc.Products.PhotoPath(product.Photo))
	photo.FillMode = canvas.ImageFillContain
	photo.SetMinSize(fyne.NewSize(photoWidth, photoHeight))

	texts := container.NewVBox(
		newBoldLabel(product.Category+" | "+product.Title),
		newWrappedLabel("Описание товара: "+product.Description),
		newWrappedLabel("Производитель: "+product.Manufacturer),
		newWrappedLabel("Поставщик: "+product.Supplier),
		priceRow(&product),
		newWrappedLabel("Единица измерения: "+product.Unit),
		newWrappedLabel(fmt.Sprintf("Количество на складе: %d", product.Stock)),
	)

	discount := canvas.NewText(fmt.Sprintf("%d%%", product.Discount), colorBlack)
	discount.TextSize = 20
	discount.Alignment = fyne.TextAlignCenter
	caption := widget.NewLabelWithStyle("Действующая\nскидка", fyne.TextAlignCenter, fyne.TextStyle{})
	size := canvas.NewRectangle(color.Transparent)
	size.SetMinSize(fyne.NewSize(discountBoxWidth, photoHeight))
	discountBox := background(colorWhite, container.NewStack(size, container.NewCenter(container.NewVBox(caption, discount))))

	content := container.NewBorder(nil, nil, photo, discountBox, texts)
	return newSelectable(fill, content,
		func() {
			p.selected = product.Article
			p.markSelected()
		},
		func() {
			if p.app.user.IsAdmin() {
				p.app.showProductForm(&product)
			}
		})
}

// priceRow shows the price; with a discount the old price is red and
// crossed out, and the final price follows it.
func priceRow(product *entity.Product) fyne.CanvasObject {
	if product.Discount == 0 {
		return widget.NewLabel("Цена: " + formatMoney(product.PriceKopecks))
	}
	old := background(colorWhite, container.NewPadded(newStruckText(formatMoney(product.PriceKopecks), colorRed)))
	return container.NewHBox(widget.NewLabel("Цена:"), old, widget.NewLabel(formatMoney(product.DiscountedKopecks())))
}

// formatMoney writes kopecks as rubles with two decimals and spaces
// between the thousands, for example 4 214,00.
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

func (p *productsPage) deleteSelected() {
	var product *entity.Product
	for i := range p.all {
		if p.all[i].Article == p.selected {
			product = &p.all[i]
		}
	}
	if product == nil {
		p.app.inform("Товар не выбран", "Выберите в списке товар, который нужно удалить.")
		return
	}
	text := fmt.Sprintf("Удалить товар «%s» (%s)? Это действие нельзя отменить.", product.Title, product.Article)
	p.app.confirm("Подтверждение удаления", text, func() {
		err := p.app.uc.Products.Delete(context.Background(), p.app.user, product.Article)
		if !p.app.report("Удаление запрещено", err) {
			return
		}
		p.selected = ""
		p.reload()
	})
}
