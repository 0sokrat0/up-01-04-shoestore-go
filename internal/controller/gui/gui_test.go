package gui

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/entity"
	lookuprepo "shoestore/internal/repo/persistent/lookup"
	orderrepo "shoestore/internal/repo/persistent/order"
	productrepo "shoestore/internal/repo/persistent/product"
	userrepo "shoestore/internal/repo/persistent/user"
	"shoestore/internal/repo/photo"
	"shoestore/internal/usecase/auth"
	"shoestore/internal/usecase/lookup"
	"shoestore/internal/usecase/order"
	"shoestore/internal/usecase/product"
	"shoestore/pkg/postgres"
)

const (
	testDSN     = "postgres://shoe:shoe_dev@127.0.0.1:5440/shoestore?sslmode=disable"
	imagesDir   = "../../../images"
	adminLogin  = "94d5ous@gmail.com"
	adminSecret = "uzWC67"
)

// newTestApp builds the application on the training database with the test
// driver of Fyne. It skips the test if the database is not running.
func newTestApp(t *testing.T) *App {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db, err := postgres.Open(ctx, testDSN)
	if err != nil {
		t.Skipf("database is not available: %v", err)
	}
	t.Cleanup(db.Close)

	fyneApp := test.NewApp()
	fyneApp.Settings().SetTheme(NewTheme())
	photos := photo.NewFolder(imagesDir)
	uc := UseCases{
		Auth:     auth.New(userrepo.Users{DB: db}),
		Products: product.New(productrepo.Products{DB: db}, photos),
		Orders:   order.New(orderrepo.Orders{DB: db}),
		Lookups:  lookup.New(lookuprepo.Lookups{DB: db}),
	}
	return New(fyneApp, uc, filepath.Join(imagesDir, "icon.png"))
}

// screenshot saves the window to $SHOESTORE_SHOTS/name.png when that
// variable is set.
func screenshot(t *testing.T, a *App, name string) {
	t.Helper()
	dir := os.Getenv("SHOESTORE_SHOTS")
	if dir == "" {
		return
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, a.win.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}

// find returns the objects of type T in the canvas of the window.
func find[T fyne.CanvasObject](t *testing.T, a *App) []T {
	t.Helper()
	var found []T
	var walk func(fyne.CanvasObject)
	walk = func(object fyne.CanvasObject) {
		if match, ok := object.(T); ok {
			found = append(found, match)
		}
		switch o := object.(type) {
		case *fyne.Container:
			for _, child := range o.Objects {
				walk(child)
			}
		case fyne.Widget:
			for _, child := range test.TempWidgetRenderer(t, o).Objects() {
				walk(child)
			}
		}
	}
	walk(a.win.Canvas().Content())
	return found
}

func (a *App) mustLogin(t *testing.T, login, password string) {
	t.Helper()
	a.signIn(login, password)
	if a.user == nil {
		t.Fatalf("login %q failed: %+v", login, a.lastDialog)
	}
}

func TestLoginMessages(t *testing.T) {
	a := newTestApp(t)

	a.signIn("", "")
	if a.lastDialog.Title != "Не все поля заполнены" {
		t.Errorf("empty fields: %+v", a.lastDialog)
	}
	a.signIn(adminLogin, "UZWC67")
	if a.lastDialog.Title != "Вход не выполнен" || a.user != nil {
		t.Errorf("wrong password: %+v", a.lastDialog)
	}
	screenshot(t, a, "01_login")
}

func TestProductListByRole(t *testing.T) {
	a := newTestApp(t)

	a.mustLogin(t, adminLogin, adminSecret)
	if got := a.win.Title(); got != "Список товаров" {
		t.Errorf("title = %q", got)
	}
	if got := len(find[*selectable](t, a)); got != 30 {
		t.Errorf("cards = %d, want 30", got)
	}
	if got := len(find[*widget.Select](t, a)); got != 2 {
		t.Errorf("admin tools: %d drop-down lists, want 2", got)
	}
	screenshot(t, a, "02_admin_products")

	a.logout()
	a.openProducts(nil)
	if got := len(find[*selectable](t, a)); got != 30 {
		t.Errorf("guest cards = %d, want 30", got)
	}
	if got := len(find[*widget.Select](t, a)); got != 0 {
		t.Errorf("guest sees tools: %d lists", got)
	}
	screenshot(t, a, "03_guest_products")
}

func TestSearchFilterSort(t *testing.T) {
	a := newTestApp(t)
	a.mustLogin(t, adminLogin, adminSecret)
	page := a.showProducts()

	page.query.Search = "rieker"
	page.render()
	withSearch := len(find[*selectable](t, a))
	if withSearch == 0 || withSearch >= 30 {
		t.Fatalf("search rieker = %d cards", withSearch)
	}

	page.query.Supplier = "Kari"
	page.render()
	if got := len(find[*selectable](t, a)); got == 0 || got > withSearch {
		t.Errorf("search with filter = %d cards, search alone %d", got, withSearch)
	}

	page.query.Sort = entity.SortStockDesc
	page.render()
	visible := a.uc.Products.Filter(a.user, page.all, page.query)
	for i := 1; i < len(visible); i++ {
		if visible[i-1].Stock < visible[i].Stock {
			t.Errorf("not sorted by stock descending: %d before %d", visible[i-1].Stock, visible[i].Stock)
		}
	}
	screenshot(t, a, "04_search")

	page.query = entity.Query{Supplier: entity.AllSuppliers}
	page.render()
	if got := len(find[*selectable](t, a)); got != 30 {
		t.Errorf("reset = %d cards, want 30", got)
	}
}

func TestProductFormFlow(t *testing.T) {
	a := newTestApp(t)
	a.mustLogin(t, adminLogin, adminSecret)

	form := a.showProductForm(nil)
	if a.win.Title() != "Добавление товара" {
		t.Errorf("title = %q", a.win.Title())
	}
	screenshot(t, a, "05_product_form")

	form.save()
	if a.lastDialog.Title != "Проверьте данные" {
		t.Fatalf("empty form: %+v", a.lastDialog)
	}

	form.article.SetText("TESTGUI1")
	form.title.SetText("Тест")
	form.category.SetSelected(a.lookups.Categories[0].Title)
	form.manufacturer.SetSelected(a.lookups.Manufacturers[0].Title)
	form.supplier.SetSelected(a.lookups.Suppliers[0].Title)
	form.unit.SetSelected(a.lookups.Units[0].Title)
	form.discount.SetText("20")
	if len(form.sizeEntries) == 0 {
		t.Fatal("no size fields for the category")
	}

	for _, price := range []string{"-5", "0", "abc", "10,999"} {
		form.price.SetText(price)
		form.save()
		if a.win.Title() != "Добавление товара" {
			t.Fatalf("price %q saved", price)
		}
	}
	form.price.SetText("1999,90")
	form.discount.SetText("101")
	form.save()
	if a.lastDialog.Text != "Скидка должна быть целым числом от 0 до 100." {
		t.Errorf("discount 101: %+v", a.lastDialog)
	}
	form.discount.SetText("20")

	for _, entry := range form.sizeEntries {
		entry.SetText("-1")
		break
	}
	form.save()
	if a.win.Title() != "Добавление товара" {
		t.Fatal("negative quantity saved")
	}
	for _, entry := range form.sizeEntries {
		entry.SetText("7")
	}

	t.Cleanup(func() { a.uc.Products.Delete(context.Background(), a.user, "TESTGUI1") })
	form.save()
	if a.win.Title() != "Список товаров" {
		t.Fatalf("product not saved: %+v", a.lastDialog)
	}

	edit := a.showProductForm(findProduct(t, a, "TESTGUI1"))
	if edit.article.Text != "TESTGUI1" || !edit.article.Disabled() || edit.price.Text != "1999.90" {
		t.Errorf("edit form: article=%q disabled=%v price=%q", edit.article.Text, edit.article.Disabled(), edit.price.Text)
	}
	edit.price.SetText("2500")
	edit.save()
	if got := findProduct(t, a, "TESTGUI1").PriceKopecks; got != 250000 {
		t.Errorf("price after edit = %d", got)
	}

	page := a.showProducts()
	page.selected = "TESTGUI1"
	page.deleteSelected()
	if a.lastDialog.Title != "Подтверждение удаления" {
		t.Errorf("delete confirmation: %+v", a.lastDialog)
	}
}

func findProduct(t *testing.T, a *App, article string) *entity.Product {
	t.Helper()
	products, err := a.uc.Products.List(context.Background())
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
	a := newTestApp(t)
	a.mustLogin(t, adminLogin, adminSecret)
	a.showProducts().deleteSelected()
	if a.lastDialog.Title != "Товар не выбран" {
		t.Errorf("dialog = %+v", a.lastDialog)
	}
}

func TestOrdersFlow(t *testing.T) {
	a := newTestApp(t)
	a.mustLogin(t, adminLogin, adminSecret)

	page := a.showOrders()
	if a.win.Title() != "Заказы" || len(page.orders) != 10 {
		t.Fatalf("orders page: title %q, %d orders", a.win.Title(), len(page.orders))
	}
	screenshot(t, a, "06_orders")

	page.deleteSelected()
	if a.lastDialog.Title != "Заказ не выбран" {
		t.Errorf("no selection: %+v", a.lastDialog)
	}

	form := a.showOrderForm(nil)
	screenshot(t, a, "07_order_form")
	form.save()
	if a.lastDialog.Title != "Проверьте данные" {
		t.Fatalf("empty order: %+v", a.lastDialog)
	}

	article := page.orders[0].Lines[0].Article
	form.composition.SetText("NOPE1, 1")
	form.save()
	if a.win.Title() != "Добавление заказа" {
		t.Fatal("unknown article saved")
	}
	form.composition.SetText(article + ", 2")
	form.status.SetSelected(a.lookups.Statuses[0].Title)
	form.pickup.SetSelected(a.lookups.PickupPoints[0].Title)
	form.ordered.SetText("10.12.2026")
	form.deliver.SetText("01.12.2026")
	form.save()
	if a.lastDialog.Text != "Дата выдачи не может быть раньше даты заказа." {
		t.Errorf("delivery before order: %+v", a.lastDialog)
	}

	form.deliver.SetText("15.12.2026")
	form.save()
	page = a.showOrders()
	if len(page.orders) != 11 {
		t.Fatalf("orders after add = %d, want 11", len(page.orders))
	}
	created := page.orders[len(page.orders)-1]
	t.Cleanup(func() { a.uc.Orders.Delete(context.Background(), a.user, created.ID) })

	edit := a.showOrderForm(&created)
	if edit.composition.Text != article+", 2" || edit.deliver.Text != "15.12.2026" {
		t.Errorf("edit form: %q, %q", edit.composition.Text, edit.deliver.Text)
	}

	page.selected = created.ID
	page.deleteSelected()
	if a.lastDialog.Title != "Подтверждение удаления" {
		t.Errorf("delete confirmation: %+v", a.lastDialog)
	}
}

func TestManagerHasNoAdminTools(t *testing.T) {
	a := newTestApp(t)
	a.mustLogin(t, "1diph5e@tutanota.com", "8ntwUp")
	a.showProducts()
	if got := len(find[*widget.Button](t, a)); got != 2 {
		t.Errorf("manager buttons = %d, want 2 (Выйти and Заказы, no admin buttons)", got)
	}
	if page := a.showOrders(); page == nil {
		t.Error("manager cannot open orders")
	}
}

func TestClientHasNoOrders(t *testing.T) {
	a := newTestApp(t)
	a.mustLogin(t, "5d4zbu@tutanota.com", "rwVDh9")
	a.showProducts()
	if got := len(find[*widget.Select](t, a)); got != 0 {
		t.Errorf("client sees tools: %d lists", got)
	}
	if page := a.showOrders(); page != nil {
		t.Error("client opened orders")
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
