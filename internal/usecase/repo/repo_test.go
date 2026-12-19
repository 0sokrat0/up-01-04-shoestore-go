package repo

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"shoestore/internal/entity"
	"shoestore/pkg/mssql"
)

const testDSN = "sqlserver://sa:UpLab2026%21x@127.0.0.1:1433?database=ShoeStore&TrustServerCertificate=true"

// openTestDB connects to the training database and skips the test if it
// is not running.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db, err := mssql.Open(ctx, testDSN)
	if err != nil {
		t.Skipf("database is not available: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestUserRepo(t *testing.T) {
	users := NewUsers(openTestDB(t))
	ctx := context.Background()

	user, err := users.FindByCredentials(ctx, "94d5ous@gmail.com", "uzWC67")
	if err != nil || !user.IsAdmin() {
		t.Fatalf("administrator = %+v, %v", user, err)
	}
	if _, err := users.FindByCredentials(ctx, "94d5ous@gmail.com", "UZWC67"); err != entity.ErrNotFound {
		t.Errorf("password with another case: err = %v, want ErrNotFound", err)
	}
}

func TestProductRepoLifecycle(t *testing.T) {
	db := openTestDB(t)
	products := NewProducts(db)
	ctx := context.Background()
	lookups, err := NewLookups(db).All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	category := lookups.Categories[0]
	data := entity.ProductData{
		Article: "TEST01", Title: "Тестовый товар", Description: "проверка",
		CategoryID: category.ID, ManufacturerID: lookups.Manufacturers[0].ID,
		SupplierID: lookups.Suppliers[0].ID, UnitID: lookups.Units[0].ID,
		PriceKopecks: 199990, Discount: 20,
		Sizes: []entity.SizeStock{{Size: category.SizeFrom, Quantity: 3}, {Size: category.SizeFrom + 1, Quantity: 4}},
	}
	t.Cleanup(func() { db.Exec(`DELETE FROM product WHERE article = 'TEST01'`) })

	if err := products.Save(ctx, data, true); err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := products.Save(ctx, data, true); err != entity.ErrArticleTaken {
		t.Errorf("duplicate article: err = %v, want ErrArticleTaken", err)
	}

	data.PriceKopecks, data.Discount = 250000, 0
	if err := products.Save(ctx, data, false); err != nil {
		t.Fatalf("edit: %v", err)
	}
	got, err := products.ByArticle(ctx, "TEST01")
	if err != nil {
		t.Fatal(err)
	}
	if got.PriceKopecks != 250000 || got.Discount != 0 || got.Category != category.Title {
		t.Errorf("saved product = %+v", got)
	}

	list, err := products.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range list {
		if p.Article == "TEST01" && p.Stock != 7 {
			t.Errorf("stock = %d, want 7", p.Stock)
		}
	}

	if err := products.Delete(ctx, "TEST01"); err != nil {
		t.Fatal(err)
	}
	if _, err := products.ByArticle(ctx, "TEST01"); err != entity.ErrNotFound {
		t.Errorf("deleted product: err = %v, want ErrNotFound", err)
	}
}

func TestOrderRepoLifecycle(t *testing.T) {
	db := openTestDB(t)
	orders := NewOrders(db)
	ctx := context.Background()
	lookups, err := NewLookups(db).All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var article string
	var userID int
	if err := db.QueryRow(`SELECT TOP 1 article FROM product ORDER BY article`).Scan(&article); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT TOP 1 user_id FROM app_user ORDER BY user_id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}

	before, err := orders.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	data := entity.OrderData{
		UserID: userID, StatusID: lookups.Statuses[0].ID, PickupPointID: lookups.PickupPoints[0].ID,
		OrderedOn: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), DeliverOn: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		Lines: []entity.OrderLine{{Article: article, Quantity: 2}},
	}
	if err := orders.Save(ctx, data); err != nil {
		t.Fatalf("add: %v", err)
	}
	after, _ := orders.List(ctx)
	if len(after) != len(before)+1 {
		t.Fatalf("orders = %d, want %d", len(after), len(before)+1)
	}
	created := after[len(after)-1]
	t.Cleanup(func() { orders.Delete(ctx, created.ID) })
	if len(created.Lines) != 1 || created.Lines[0].Quantity != 2 {
		t.Errorf("lines = %+v", created.Lines)
	}

	data.ID, data.Lines[0].Quantity = created.ID, 5
	if err := orders.Save(ctx, data); err != nil {
		t.Fatalf("edit: %v", err)
	}
	data.ID = 999999
	if err := orders.Save(ctx, data); err != entity.ErrNotFound {
		t.Errorf("missing order: err = %v, want ErrNotFound", err)
	}
	if err := orders.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if final, _ := orders.List(ctx); len(final) != len(before) {
		t.Errorf("orders after delete = %d, want %d", len(final), len(before))
	}
}

func TestProductInOrders(t *testing.T) {
	db := openTestDB(t)
	var article string
	if err := db.QueryRow(`SELECT TOP 1 article FROM order_item`).Scan(&article); err != nil {
		t.Skip("no orders in the database")
	}
	inOrders, err := NewProducts(db).InOrders(context.Background(), article)
	if err != nil || !inOrders {
		t.Errorf("InOrders(%q) = %v, %v", article, inOrders, err)
	}
}
