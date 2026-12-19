package store

import (
	"context"
	"testing"
	"time"
)

// openTestStore connects to the training database and skips the test if it
// is not running.
func openTestStore(t *testing.T) *Store {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s, err := Open(ctx, DefaultDSN)
	if err != nil {
		t.Skipf("database is not available: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestLogin(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()

	user, err := s.Login(ctx, "94d5ous@gmail.com", "uzWC67")
	if err != nil || !user.IsAdmin() {
		t.Fatalf("administrator login = %v, %v", user, err)
	}
	if _, err := s.Login(ctx, "94d5ous@gmail.com", "UZWC67"); err == nil {
		t.Error("password with another case accepted")
	}
	if _, err := s.Login(ctx, "", ""); err == nil {
		t.Error("empty login accepted")
	}
}

func TestProductLifecycle(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	lookups, err := s.Lookups(ctx)
	if err != nil {
		t.Fatal(err)
	}
	category := lookups.Categories[0]
	in := ProductInput{
		Article: "TEST01", Title: "Тестовый товар", Description: "проверка",
		CategoryID: category.ID, ManufacturerID: lookups.Manufacturers[0].ID,
		SupplierID: lookups.Suppliers[0].ID, UnitID: lookups.Units[0].ID,
		Price: "1999,90", Discount: "20",
		Sizes: []SizeTextInput{{Size: category.SizeFrom, Quantity: "3"}, {Size: category.SizeFrom + 1, Quantity: "4"}},
	}
	t.Cleanup(func() { s.db.Exec(`DELETE FROM product WHERE article = 'TEST01'`) })

	if err := s.SaveProduct(ctx, in, true, ""); err != nil {
		t.Fatalf("add product: %v", err)
	}
	if err := s.SaveProduct(ctx, in, true, ""); err == nil {
		t.Error("duplicate article accepted")
	}

	in.Price, in.Discount = "2500", "0"
	if err := s.SaveProduct(ctx, in, false, ""); err != nil {
		t.Fatalf("edit product: %v", err)
	}
	products, err := s.Products(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var found *Product
	for i := range products {
		if products[i].Article == "TEST01" {
			found = &products[i]
		}
	}
	if found == nil || found.PriceKopecks != 250000 || found.Stock != 7 || found.Discount != 0 {
		t.Fatalf("saved product = %+v", found)
	}

	for _, bad := range []struct{ price, discount, quantity string }{
		{"-1", "0", "1"}, {"0", "0", "1"}, {"10", "101", "1"}, {"10", "0", "-1"},
	} {
		in.Price, in.Discount, in.Sizes[0].Quantity = bad.price, bad.discount, bad.quantity
		if err := s.SaveProduct(ctx, in, false, ""); err == nil {
			t.Errorf("invalid input accepted: %+v", bad)
		}
	}

	if err := s.DeleteProduct(ctx, "TEST01"); err != nil {
		t.Fatalf("delete product: %v", err)
	}
}

func TestDeleteProductInOrder(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	var article string
	if err := s.db.QueryRow(`SELECT TOP 1 article FROM order_item`).Scan(&article); err != nil {
		t.Skip("no orders in the database")
	}
	if err := s.DeleteProduct(ctx, article); err == nil {
		t.Error("product from an order was deleted")
	}
}

func TestOrderLifecycle(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	lookups, err := s.Lookups(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var article string
	if err := s.db.QueryRow(`SELECT TOP 1 article FROM product ORDER BY article`).Scan(&article); err != nil {
		t.Fatal(err)
	}
	var adminID int
	if err := s.db.QueryRow(`SELECT TOP 1 user_id FROM app_user ORDER BY user_id`).Scan(&adminID); err != nil {
		t.Fatal(err)
	}

	before, err := s.Orders(ctx)
	if err != nil {
		t.Fatal(err)
	}
	in := OrderInput{
		Composition: article + ", 2", StatusID: lookups.Statuses[0].ID, PickupPointID: lookups.PickupPoints[0].ID,
		OrderedOn: "2026-12-01", DeliverOn: "2026-12-05",
	}
	if err := s.SaveOrder(ctx, in, adminID); err != nil {
		t.Fatalf("add order: %v", err)
	}
	after, _ := s.Orders(ctx)
	if len(after) != len(before)+1 {
		t.Fatalf("orders = %d, want %d", len(after), len(before)+1)
	}
	created := after[len(after)-1]
	t.Cleanup(func() { s.DeleteOrder(ctx, created.ID) })

	in.ID, in.DeliverOn = created.ID, "2026-11-01"
	if err := s.SaveOrder(ctx, in, adminID); err == nil {
		t.Error("delivery before order accepted")
	}
	in.DeliverOn, in.Composition = "2026-12-07", article+", 5"
	if err := s.SaveOrder(ctx, in, adminID); err != nil {
		t.Fatalf("edit order: %v", err)
	}
	if err := s.DeleteOrder(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if final, _ := s.Orders(ctx); len(final) != len(before) {
		t.Errorf("orders after delete = %d, want %d", len(final), len(before))
	}
}
