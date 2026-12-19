package gui

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
)

const sizeColumns = 6

// productForm is the window for adding and editing a product.
type productForm struct {
	app     *App
	product *entity.Product // nil when a product is added
	photo   []byte          // chosen but not yet stored

	article      *widget.Entry
	title        *widget.Entry
	description  *widget.Entry
	price        *widget.Entry
	discount     *widget.Entry
	category     *widget.Select
	manufacturer *widget.Select
	supplier     *widget.Select
	unit         *widget.Select
	preview      *canvas.Image
	sizesTitle   *widget.Label
	sizesGrid    *fyne.Container
	sizeEntries  map[int]*widget.Entry
	typed        map[int]string
}

// showProductForm opens the form for a new product, or for product.
func (a *App) showProductForm(product *entity.Product) *productForm {
	f := &productForm{app: a, product: product, typed: make(map[int]string)}
	f.build()

	title := "Добавление товара"
	if product != nil {
		title = "Редактирование товара"
	}
	a.setPage(title, a.header(title, a.backToProducts), container.NewVScroll(f.layout()))
	return f
}

func (f *productForm) build() {
	l, p := f.app.lookups, f.product
	f.article = widget.NewEntry()
	f.title = widget.NewEntry()
	f.description = widget.NewMultiLineEntry()
	f.price = widget.NewEntry()
	f.discount = widget.NewEntry()
	f.discount.SetText("0")
	f.category = newOptionSelect(categoryOptions(l.Categories))
	f.manufacturer = newOptionSelect(l.Manufacturers)
	f.supplier = newOptionSelect(l.Suppliers)
	f.unit = newOptionSelect(l.Units)

	photoName := ""
	if p != nil {
		f.article.SetText(p.Article)
		f.article.Disable()
		f.title.SetText(p.Title)
		f.description.SetText(p.Description)
		f.price.SetText(fmt.Sprintf("%d.%02d", p.PriceKopecks/100, p.PriceKopecks%100))
		f.discount.SetText(strconv.Itoa(p.Discount))
		f.category.SetSelected(titleOf(categoryOptions(l.Categories), p.CategoryID))
		f.manufacturer.SetSelected(titleOf(l.Manufacturers, p.ManufacturerID))
		f.supplier.SetSelected(titleOf(l.Suppliers, p.SupplierID))
		f.unit.SetSelected(titleOf(l.Units, p.UnitID))
		photoName = p.Photo
		for _, size := range p.Sizes {
			f.typed[size.Size] = strconv.Itoa(size.Quantity)
		}
	}

	f.preview = canvas.NewImageFromFile(f.app.uc.Products.PhotoPath(photoName))
	f.preview.FillMode = canvas.ImageFillContain
	f.preview.SetMinSize(fyne.NewSize(photoWidth, photoHeight))
	f.sizesTitle = widget.NewLabel("")
	f.sizesGrid = container.NewGridWithColumns(sizeColumns)
	f.category.OnChanged = func(string) { f.rebuildSizes() }
	f.rebuildSizes()
}

func (f *productForm) layout() fyne.CanvasObject {
	form := widget.NewForm(
		widget.NewFormItem("Фото", container.NewHBox(f.preview, newButton("Выбрать фото", f.choosePhoto))),
		widget.NewFormItem("Артикул", f.article),
		widget.NewFormItem("Наименование", f.title),
		widget.NewFormItem("Категория", f.category),
		widget.NewFormItem("Описание", f.description),
		widget.NewFormItem("Производитель", f.manufacturer),
		widget.NewFormItem("Поставщик", f.supplier),
		widget.NewFormItem("Цена", f.price),
		widget.NewFormItem("Единица измерения", f.unit),
		widget.NewFormItem("Действующая скидка, %", f.discount),
	)
	buttons := container.NewHBox(newButton("Сохранить", f.save), newButton("Назад", f.app.backToProducts))
	return container.NewPadded(container.NewVBox(form, f.sizesTitle, f.sizesGrid, buttons))
}

// rebuildSizes shows one field per size of the chosen category and keeps
// the quantities typed so far.
func (f *productForm) rebuildSizes() {
	for size, entry := range f.sizeEntries {
		f.typed[size] = entry.Text
	}
	f.sizeEntries = make(map[int]*widget.Entry)
	f.sizesGrid.Objects = nil

	if category, ok := f.selectedCategory(); ok {
		for size := category.SizeFrom; size <= category.SizeTo; size++ {
			entry := widget.NewEntry()
			entry.SetText(valueOr(f.typed[size], "0"))
			entry.OnChanged = func(string) { f.showTotal() }
			f.sizeEntries[size] = entry
			f.sizesGrid.Add(container.NewBorder(nil, nil, widget.NewLabel(strconv.Itoa(size)), nil, entry))
		}
	}
	f.sizesGrid.Refresh()
	f.showTotal()
}

func (f *productForm) selectedCategory() (entity.CategoryOption, bool) {
	for _, category := range f.app.lookups.Categories {
		if category.Title == f.category.Selected {
			return category, true
		}
	}
	return entity.CategoryOption{}, false
}

func (f *productForm) showTotal() {
	total := 0
	for _, entry := range f.sizeEntries {
		if quantity, err := strconv.Atoi(entry.Text); err == nil && quantity > 0 {
			total += quantity
		}
	}
	f.sizesTitle.SetText(fmt.Sprintf("Количество на складе по размерам (всего: %d)", total))
}

func (f *productForm) choosePhoto() {
	chooser := dialog.NewFileOpen(func(file fyne.URIReadCloser, err error) {
		if err != nil {
			f.app.fail(err)
			return
		}
		if file == nil {
			return
		}
		defer file.Close()
		source, err := io.ReadAll(file)
		if err != nil {
			f.app.fail(err)
			return
		}
		f.setPhoto(source)
	}, f.app.win)
	chooser.SetFilter(storage.NewExtensionFileFilter([]string{".jpg", ".jpeg", ".png"}))
	chooser.Show()
}

// setPhoto shrinks the chosen picture and shows it. It is stored on save.
func (f *productForm) setPhoto(source []byte) {
	prepared, err := f.app.uc.Products.PreparePhoto(source)
	if !f.app.report("Фото не выбрано", err) {
		return
	}
	f.photo = prepared
	f.preview.File = ""
	f.preview.Resource = fyne.NewStaticResource("photo.jpg", prepared)
	f.preview.Refresh()
}

func (f *productForm) save() {
	input := entity.ProductInput{
		Article:        f.article.Text,
		Title:          f.title.Text,
		Description:    f.description.Text,
		CategoryID:     optionID(categoryOptions(f.app.lookups.Categories), f.category.Selected),
		ManufacturerID: optionID(f.app.lookups.Manufacturers, f.manufacturer.Selected),
		SupplierID:     optionID(f.app.lookups.Suppliers, f.supplier.Selected),
		UnitID:         optionID(f.app.lookups.Units, f.unit.Selected),
		Price:          f.price.Text,
		Discount:       f.discount.Text,
	}
	for size, entry := range f.sizeEntries {
		input.Sizes = append(input.Sizes, entity.SizeInput{Size: size, Quantity: entry.Text})
	}
	sortSizes(input.Sizes)

	err := f.app.uc.Products.Save(context.Background(), f.app.user, input, f.product == nil, f.photo)
	if f.app.report("Проверьте данные", err) {
		f.app.showProducts()
	}
}
