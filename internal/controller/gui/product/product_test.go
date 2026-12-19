package product

import (
	"context"
	"testing"

	"fyne.io/fyne/v2/widget"

	"shoestore/internal/controller/gui/guitest"
	"shoestore/internal/controller/gui/ui"
	"shoestore/internal/entity"
)

func newAdminPages(t *testing.T) *Pages {
	t.Helper()
	pool := guitest.OpenDB(t)
	shell := guitest.NewShell(t, pool, guitest.AdminLogin, guitest.AdminPassword)
	return New(shell, guitest.Products(pool), func() {})
}

func TestSearchFilterSort(t *testing.T) {
	pg := newAdminPages(t)
	page := pg.ShowList()

	page.query.Search = "rieker"
	page.render()
	withSearch := len(guitest.Find[*ui.Selectable](t, pg.shell))
	if withSearch == 0 || withSearch >= 30 {
		t.Fatalf("search rieker = %d cards", withSearch)
	}

	page.query.Supplier = "Kari"
	page.render()
	if got := len(guitest.Find[*ui.Selectable](t, pg.shell)); got == 0 || got > withSearch {
		t.Errorf("search with filter = %d cards, search alone %d", got, withSearch)
	}

	page.query.Sort = entity.SortStockDesc
	page.render()
	visible := pg.uc.Filter(pg.shell.User, page.all, page.query)
	for i := 1; i < len(visible); i++ {
		if visible[i-1].Stock < visible[i].Stock {
			t.Errorf("not sorted by stock descending: %d before %d", visible[i-1].Stock, visible[i].Stock)
		}
	}
	guitest.Screenshot(t, pg.shell, "04_search")

	page.query = entity.Query{Supplier: entity.AllSuppliers}
	page.render()
	if got := len(guitest.Find[*ui.Selectable](t, pg.shell)); got != 30 {
		t.Errorf("reset = %d cards, want 30", got)
	}
}

func TestToolsOnlyForStaff(t *testing.T) {
	pool := guitest.OpenDB(t)
	shell := guitest.NewShell(t, pool, guitest.ClientLogin, guitest.ClientPassword)
	New(shell, guitest.Products(pool), func() {}).ShowList()
	if got := len(guitest.Find[*widget.Select](t, shell)); got != 0 {
		t.Errorf("client sees tools: %d lists", got)
	}
}

func TestFormFlow(t *testing.T) {
	pg := newAdminPages(t)
	shell := pg.shell

	form := pg.ShowForm(nil)
	if shell.Win.Title() != "Добавление товара" {
		t.Errorf("title = %q", shell.Win.Title())
	}
	guitest.Screenshot(t, shell, "05_product_form")

	form.save()
	if shell.LastDialog.Title != "Проверьте данные" {
		t.Fatalf("empty form: %+v", shell.LastDialog)
	}

	form.article.SetText("TESTGUI1")
	form.title.SetText("Тест")
	form.category.SetSelected(shell.Lookups.Categories[0].Title)
	form.manufacturer.SetSelected(shell.Lookups.Manufacturers[0].Title)
	form.supplier.SetSelected(shell.Lookups.Suppliers[0].Title)
	form.unit.SetSelected(shell.Lookups.Units[0].Title)
	form.discount.SetText("20")
	if len(form.sizeEntries) == 0 {
		t.Fatal("no size fields for the category")
	}

	for _, price := range []string{"-5", "0", "abc", "10,999"} {
		form.price.SetText(price)
		form.save()
		if shell.Win.Title() != "Добавление товара" {
			t.Fatalf("price %q saved", price)
		}
	}
	form.price.SetText("1999,90")
	form.discount.SetText("101")
	form.save()
	if shell.LastDialog.Text != "Скидка должна быть целым числом от 0 до 100." {
		t.Errorf("discount 101: %+v", shell.LastDialog)
	}
	form.discount.SetText("20")

	for _, entry := range form.sizeEntries {
		entry.SetText("-1")
		break
	}
	form.save()
	if shell.Win.Title() != "Добавление товара" {
		t.Fatal("negative quantity saved")
	}
	for _, entry := range form.sizeEntries {
		entry.SetText("7")
	}

	t.Cleanup(func() { pg.uc.Delete(context.Background(), shell.User, "TESTGUI1") })
	form.save()
	if shell.Win.Title() != "Список товаров" {
		t.Fatalf("product not saved: %+v", shell.LastDialog)
	}

	edit := pg.ShowForm(findProduct(t, pg, "TESTGUI1"))
	if edit.article.Text != "TESTGUI1" || !edit.article.Disabled() || edit.price.Text != "1999.90" {
		t.Errorf("edit form: article=%q disabled=%v price=%q", edit.article.Text, edit.article.Disabled(), edit.price.Text)
	}
	edit.price.SetText("2500")
	edit.save()
	if got := findProduct(t, pg, "TESTGUI1").PriceKopecks; got != 250000 {
		t.Errorf("price after edit = %d", got)
	}

	page := pg.ShowList()
	page.selected = "TESTGUI1"
	page.deleteSelected()
	if shell.LastDialog.Title != "Подтверждение удаления" {
		t.Errorf("delete confirmation: %+v", shell.LastDialog)
	}
}

func findProduct(t *testing.T, pg *Pages, article string) *entity.Product {
	t.Helper()
	products, err := pg.uc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for i := range products {
		if products[i].Article == article {
			return &products[i]
		}
	}
	t.Fatalf("product %q not found", article)
	return nil
}

func TestDeleteWithoutSelection(t *testing.T) {
	pg := newAdminPages(t)
	pg.ShowList().deleteSelected()
	if pg.shell.LastDialog.Title != "Товар не выбран" {
		t.Errorf("dialog = %+v", pg.shell.LastDialog)
	}
}

func TestFormatMoney(t *testing.T) {
	tests := map[int64]string{0: "0,00", 5: "0,05", 421400: "4 214,00", 1999990: "19 999,90", 100000000: "1 000 000,00"}
	for kopecks, want := range tests {
		if got := formatMoney(kopecks); got != want {
			t.Errorf("formatMoney(%d) = %q, want %q", kopecks, got, want)
		}
	}
}
