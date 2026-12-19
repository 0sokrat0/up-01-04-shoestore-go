package product

import (
	"testing"

	"shoestore/internal/entity"
)

func TestFilterProducts(t *testing.T) {
	products := []entity.Product{
		{Article: "A1", Title: "Ботинки", Supplier: "Kari", Stock: 5},
		{Article: "A2", Title: "Туфли", Supplier: "Обувь для вас", Stock: 1},
		{Article: "A3", Title: "Сапоги", Supplier: "Kari", Stock: 9},
	}
	got := filterProducts(products, entity.Query{Supplier: "Kari", Sort: entity.SortStockDesc})
	if len(got) != 2 || got[0].Article != "A3" {
		t.Errorf("filter by supplier with sorting = %v", got)
	}
	got = filterProducts(products, entity.Query{Search: "тУфЛи"})
	if len(got) != 1 || got[0].Article != "A2" {
		t.Errorf("case-insensitive search = %v", got)
	}
	got = filterProducts(products, entity.Query{Supplier: entity.AllSuppliers})
	if len(got) != 3 {
		t.Errorf("all suppliers = %v", got)
	}
}

func TestCheckProduct(t *testing.T) {
	valid := entity.ProductInput{
		Article: "A1", Title: "Туфли", CategoryID: 1, ManufacturerID: 1, SupplierID: 1, UnitID: 1,
		Price: "1999,90", Discount: "10", Sizes: []entity.SizeInput{{Size: 36, Quantity: "2"}},
	}
	data, err := checkProduct(valid)
	if err != nil || data.PriceKopecks != 199990 || data.Sizes[0].Quantity != 2 {
		t.Fatalf("checkProduct(valid) = %+v, %v", data, err)
	}

	tests := map[string]func(*entity.ProductInput){
		"empty title":       func(in *entity.ProductInput) { in.Title = " " },
		"no category":       func(in *entity.ProductInput) { in.CategoryID = 0 },
		"negative price":    func(in *entity.ProductInput) { in.Price = "-1" },
		"big discount":      func(in *entity.ProductInput) { in.Discount = "101" },
		"negative quantity": func(in *entity.ProductInput) { in.Sizes[0].Quantity = "-3" },
	}
	for name, mutate := range tests {
		in := valid
		in.Sizes = append([]entity.SizeInput(nil), valid.Sizes...)
		mutate(&in)
		if _, err := checkProduct(in); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
