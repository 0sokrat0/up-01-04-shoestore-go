package gui

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"shoestore/internal/controller/gui/guitest"
	"shoestore/internal/controller/gui/ui"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	pool := guitest.OpenDB(t)
	app := test.NewApp()
	app.Settings().SetTheme(NewTheme())
	return New(app, UseCases{
		Auth:     guitest.Auth(pool),
		Products: guitest.Products(pool),
		Orders:   guitest.Orders(pool),
		Lookups:  guitest.Lookups(pool),
	}, guitest.ImagesDir+"/icon.png")
}

func (a *App) mustLogin(t *testing.T, login, password string) {
	t.Helper()
	a.login.SignIn(login, password)
	if a.shell.User == nil {
		t.Fatalf("login %q failed: %+v", login, a.shell.LastDialog)
	}
}

func TestLoginMessages(t *testing.T) {
	a := newTestApp(t)

	a.login.SignIn("", "")
	if a.shell.LastDialog.Title != "Не все поля заполнены" {
		t.Errorf("empty fields: %+v", a.shell.LastDialog)
	}
	a.login.SignIn(guitest.AdminLogin, "UZWC67")
	if a.shell.LastDialog.Title != "Вход не выполнен" || a.shell.User != nil {
		t.Errorf("wrong password: %+v", a.shell.LastDialog)
	}
	guitest.Screenshot(t, a.shell, "01_login")
}

func TestProductListByRole(t *testing.T) {
	a := newTestApp(t)

	a.mustLogin(t, guitest.AdminLogin, guitest.AdminPassword)
	if got := a.shell.Win.Title(); got != "Список товаров" {
		t.Errorf("title = %q", got)
	}
	if got := len(guitest.Find[*ui.Selectable](t, a.shell)); got != 30 {
		t.Errorf("cards = %d, want 30", got)
	}
	if got := len(guitest.Find[*widget.Select](t, a.shell)); got != 2 {
		t.Errorf("admin tools: %d drop-down lists, want 2", got)
	}
	guitest.Screenshot(t, a.shell, "02_admin_products")

	a.shell.OnLogout()
	a.openProducts(nil)
	if got := len(guitest.Find[*ui.Selectable](t, a.shell)); got != 30 {
		t.Errorf("guest cards = %d, want 30", got)
	}
	if got := len(guitest.Find[*widget.Select](t, a.shell)); got != 0 {
		t.Errorf("guest sees tools: %d lists", got)
	}
	guitest.Screenshot(t, a.shell, "03_guest_products")
}

func TestManagerHasNoAdminTools(t *testing.T) {
	a := newTestApp(t)
	a.mustLogin(t, guitest.ManagerLogin, guitest.ManagerPassword)
	if got := len(guitest.Find[*widget.Button](t, a.shell)); got != 2 {
		t.Errorf("manager buttons = %d, want 2 (Выйти and Заказы)", got)
	}
	if page := a.orders.ShowList(); page == nil {
		t.Error("manager cannot open orders")
	}
}

func TestClientHasNoTools(t *testing.T) {
	a := newTestApp(t)
	a.mustLogin(t, guitest.ClientLogin, guitest.ClientPassword)
	if got := len(guitest.Find[*widget.Select](t, a.shell)); got != 0 {
		t.Errorf("client sees tools: %d lists", got)
	}
}
