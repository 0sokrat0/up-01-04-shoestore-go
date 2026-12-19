package product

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

	"shoestore/internal/controller/gui/ui"
	"shoestore/internal/entity"
)

const sizeColumns = 6

type Form struct {
	*Pages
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

func (pg *Pages) ShowForm(product *entity.Product) *Form {
	f := &Form{Pages: pg, product: product, typed: make(map[int]string)}
	f.build()

	title := "Добавление товара"
	if product != nil {
		title = "Редактирование товара"
	}
	pg.shell.SetPage(title, pg.shell.Header(title, pg.back), container.NewVScroll(f.layout()))
	return f
}

func (f *Form) build() {
	l, p := f.shell.Lookups, f.product
	f.article = widget.NewEntry()
	f.title = widget.NewEntry()
	f.description = widget.NewMultiLineEntry()
	f.price = widget.NewEntry()
	f.discount = widget.NewEntry()
	f.discount.SetText("0")
	f.category = ui.NewOptionSelect(categoryOptions(l.Categories))
	f.manufacturer = ui.NewOptionSelect(l.Manufacturers)
	f.supplier = ui.NewOptionSelect(l.Suppliers)
	f.unit = ui.NewOptionSelect(l.Units)

	photoName := ""
	if p != nil {
		f.article.SetText(p.Article)
		f.article.Disable()
		f.title.SetText(p.Title)
		f.description.SetText(p.Description)
		f.price.SetText(fmt.Sprintf("%d.%02d", p.PriceKopecks/100, p.PriceKopecks%100))
		f.discount.SetText(strconv.Itoa(p.Discount))
		f.category.SetSelected(ui.TitleOf(categoryOptions(l.Categories), p.CategoryID))
		f.manufacturer.SetSelected(ui.TitleOf(l.Manufacturers, p.ManufacturerID))
		f.supplier.SetSelected(ui.TitleOf(l.Suppliers, p.SupplierID))
		f.unit.SetSelected(ui.TitleOf(l.Units, p.UnitID))
		photoName = p.Photo
		for _, size := range p.Sizes {
			f.typed[size.Size] = strconv.Itoa(size.Quantity)
		}
	}

	f.preview = canvas.NewImageFromFile(f.uc.PhotoPath(photoName))
	f.preview.FillMode = canvas.ImageFillContain
	f.preview.SetMinSize(fyne.NewSize(photoWidth, photoHeight))
	f.sizesTitle = widget.NewLabel("")
	f.sizesGrid = container.NewGridWithColumns(sizeColumns)
	f.category.OnChanged = func(string) { f.rebuildSizes() }
	f.rebuildSizes()
}

func (f *Form) layout() fyne.CanvasObject {
	form := widget.NewForm(
		widget.NewFormItem("Фото", container.NewHBox(f.preview, ui.NewButton("Выбрать фото", f.choosePhoto))),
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
	buttons := container.NewHBox(ui.NewButton("Сохранить", f.save), ui.NewButton("Назад", f.back))
	return container.NewPadded(container.NewVBox(form, f.sizesTitle, f.sizesGrid, buttons))
}

func (f *Form) rebuildSizes() {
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

func (f *Form) selectedCategory() (entity.CategoryOption, bool) {
	for _, category := range f.shell.Lookups.Categories {
		if category.Title == f.category.Selected {
			return category, true
		}
	}
	return entity.CategoryOption{}, false
}

func (f *Form) showTotal() {
	total := 0
	for _, entry := range f.sizeEntries {
		if quantity, err := strconv.Atoi(entry.Text); err == nil && quantity > 0 {
			total += quantity
		}
	}
	f.sizesTitle.SetText(fmt.Sprintf("Количество на складе по размерам (всего: %d)", total))
}

func (f *Form) choosePhoto() {
	chooser := dialog.NewFileOpen(func(file fyne.URIReadCloser, err error) {
		if err != nil {
			f.shell.Fail(err)
			return
		}
		if file == nil {
			return
		}
		defer file.Close()
		source, err := io.ReadAll(file)
		if err != nil {
			f.shell.Fail(err)
			return
		}
		f.setPhoto(source)
	}, f.shell.Win)
	chooser.SetFilter(storage.NewExtensionFileFilter([]string{".jpg", ".jpeg", ".png"}))
	chooser.Show()
}

func (f *Form) setPhoto(source []byte) {
	prepared, err := f.uc.PreparePhoto(source)
	if !f.shell.Report("Фото не выбрано", err) {
		return
	}
	f.photo = prepared
	f.preview.File = ""
	f.preview.Resource = fyne.NewStaticResource("photo.jpg", prepared)
	f.preview.Refresh()
}

func (f *Form) save() {
	input := entity.ProductInput{
		Article:        f.article.Text,
		Title:          f.title.Text,
		Description:    f.description.Text,
		CategoryID:     ui.OptionID(categoryOptions(f.shell.Lookups.Categories), f.category.Selected),
		ManufacturerID: ui.OptionID(f.shell.Lookups.Manufacturers, f.manufacturer.Selected),
		SupplierID:     ui.OptionID(f.shell.Lookups.Suppliers, f.supplier.Selected),
		UnitID:         ui.OptionID(f.shell.Lookups.Units, f.unit.Selected),
		Price:          f.price.Text,
		Discount:       f.discount.Text,
	}
	for size, entry := range f.sizeEntries {
		input.Sizes = append(input.Sizes, entity.SizeInput{Size: size, Quantity: entry.Text})
	}
	sortSizes(input.Sizes)

	err := f.uc.Save(context.Background(), f.shell.User, input, f.product == nil, f.photo)
	if f.shell.Report("Проверьте данные", err) {
		f.ShowList()
	}
}
