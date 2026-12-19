package persistent_test

import (
	"context"
	"testing"
	"time"

	"shoestore/internal/entity"
	"shoestore/internal/repo/persistent/lookup"
	"shoestore/internal/repo/persistent/order"
	"shoestore/internal/repo/persistent/product"
	"shoestore/internal/repo/persistent/user"
	"shoestore/pkg/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

const testDSN = "postgres://shoe:shoe_dev@127.0.0.1:5440/shoestore?sslmode=disable"

// openTestDB connects to the migrated database from docker-compose.yml and
// skips the test if it is not running.
func openTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := postgres.Open(ctx, testDSN)
	if err != nil {
		t.Skipf("database is not available: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestUsers(t *testing.T) {
	users := user.Users{DB: openTestDB(t)}
	ctx := context.Background()

	got, err := users.FindByCredentials(ctx, "94d5ous@gmail.com", "uzWC67")
	if err != nil || !got.IsAdmin() || got.FullName != "Никифорова Весения Николаевна" {
		t.Fatalf("administrator = %+v, %v", got, err)
	}
	if _, err := users.FindByCredentials(ctx, "94d5ous@gmail.com", "UZWC67"); err != entity.ErrNotFound {
		t.Errorf("password in another case: err = %v, want ErrNotFound", err)
	}
}

func TestProductsLifecycle(t *testing.T) {
	db := openTestDB(t)
	products := product.Products{DB: db}
	ctx := context.Background()
	lookups, err := lookup.Lookups{DB: db}.All(ctx)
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
	t.Cleanup(func() { products.Delete(ctx, "TEST01") })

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
	if got.PriceKopecks != 250000 || got.Discount != 0 || got.Category != category.Title || got.Stock != 7 {
		t.Errorf("saved product = %+v", got)
	}

	if err := products.Delete(ctx, "TEST01"); err != nil {
		t.Fatal(err)
	}
	if _, err := products.ByArticle(ctx, "TEST01"); err != entity.ErrNotFound {
		t.Errorf("deleted product: err = %v, want ErrNotFound", err)
	}
}

func TestOrdersLifecycle(t *testing.T) {
	db := openTestDB(t)
	orders := order.Orders{DB: db}
	ctx := context.Background()
	lookups, err := lookup.Lookups{DB: db}.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var article string
	if err := db.QueryRow(ctx, `SELECT article FROM product ORDER BY article LIMIT 1`).Scan(&article); err != nil {
		t.Fatal(err)
	}

	before, err := orders.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	data := entity.OrderData{
		UserID: 1, StatusID: lookups.Statuses[0].ID, PickupPointID: lookups.PickupPoints[0].ID,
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
	if want := before[len(before)-1].PickupCode + 1; created.PickupCode != want {
		t.Errorf("pickup code = %d, want %d", created.PickupCode, want)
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
	if err := db.QueryRow(context.Background(), `SELECT article FROM order_item LIMIT 1`).Scan(&article); err != nil {
		t.Skip("no orders in the database")
	}
	inOrders, err := product.Products{DB: db}.InOrders(context.Background(), article)
	if err != nil || !inOrders {
		t.Errorf("InOrders(%q) = %v, %v", article, inOrders, err)
	}
}
