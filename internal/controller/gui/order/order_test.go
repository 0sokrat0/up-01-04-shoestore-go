package order

import (
	"context"
	"testing"

	"shoestore/internal/controller/gui/guitest"
)

func TestFlow(t *testing.T) {
	pool := guitest.OpenDB(t)
	shell := guitest.NewShell(t, pool, guitest.AdminLogin, guitest.AdminPassword)
	pg := New(shell, guitest.Orders(pool), func() {})

	page := pg.ShowList()
	if shell.Win.Title() != "Заказы" || len(page.orders) != 10 {
		t.Fatalf("orders page: title %q, %d orders", shell.Win.Title(), len(page.orders))
	}
	guitest.Screenshot(t, shell, "06_orders")

	page.deleteSelected()
	if shell.LastDialog.Title != "Заказ не выбран" {
		t.Errorf("no selection: %+v", shell.LastDialog)
	}

	form := pg.ShowForm(nil)
	guitest.Screenshot(t, shell, "07_order_form")
	form.save()
	if shell.LastDialog.Title != "Проверьте данные" {
		t.Fatalf("empty order: %+v", shell.LastDialog)
	}

	article := page.orders[0].Lines[0].Article
	form.composition.SetText("NOPE1, 1")
	form.save()
	if shell.Win.Title() != "Добавление заказа" {
		t.Fatal("unknown article saved")
	}
	form.composition.SetText(article + ", 2")
	form.status.SetSelected(shell.Lookups.Statuses[0].Title)
	form.pickup.SetSelected(shell.Lookups.PickupPoints[0].Title)
	form.ordered.SetText("10.12.2026")
	form.deliver.SetText("01.12.2026")
	form.save()
	if shell.LastDialog.Text != "Дата выдачи не может быть раньше даты заказа." {
		t.Errorf("delivery before order: %+v", shell.LastDialog)
	}

	form.deliver.SetText("15.12.2026")
	form.save()
	page = pg.ShowList()
	if len(page.orders) != 11 {
		t.Fatalf("orders after add = %d, want 11", len(page.orders))
	}
	created := page.orders[len(page.orders)-1]
	t.Cleanup(func() { pg.uc.Delete(context.Background(), shell.User, created.ID) })

	edit := pg.ShowForm(&created)
	if edit.composition.Text != article+", 2" || edit.deliver.Text != "15.12.2026" {
		t.Errorf("edit form: %q, %q", edit.composition.Text, edit.deliver.Text)
	}

	page.selected = created.ID
	page.deleteSelected()
	if shell.LastDialog.Title != "Подтверждение удаления" {
		t.Errorf("delete confirmation: %+v", shell.LastDialog)
	}
}

func TestClientHasNoOrders(t *testing.T) {
	pool := guitest.OpenDB(t)
	shell := guitest.NewShell(t, pool, guitest.ClientLogin, guitest.ClientPassword)
	if page := New(shell, guitest.Orders(pool), func() {}).ShowList(); page != nil {
		t.Error("client opened orders")
	}
}
