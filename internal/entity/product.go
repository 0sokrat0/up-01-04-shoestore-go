package entity

// discountThreshold is the discount in percent above which a product is
// highlighted, as the style guide requires.
const discountThreshold = 15

// AllSuppliers is the filter value that disables the supplier filter.
const AllSuppliers = "Все поставщики"

// Sort orders of the product list.
const (
	SortNone      = ""
	SortStockAsc  = "asc"
	SortStockDesc = "desc"
)

// SizeStock is the stock of one size of a product.
type SizeStock struct {
	Size     int
	Quantity int
}

// Product is a product with the titles of its reference data.
type Product struct {
	Article        string
	Title          string
	Description    string
	Photo          string
	PriceKopecks   int64
	Discount       int
	CategoryID     int
	Category       string
	ManufacturerID int
	Manufacturer   string
	SupplierID     int
	Supplier       string
	UnitID         int
	Unit           string
	Stock          int
	Sizes          []SizeStock
}

// DiscountedKopecks returns the price with the discount applied.
func (p *Product) DiscountedKopecks() int64 {
	return (p.PriceKopecks*int64(100-p.Discount) + 50) / 100
}

// IsBigDiscount reports whether the product is highlighted by its discount.
func (p *Product) IsBigDiscount() bool { return p.Discount > discountThreshold }

// IsOutOfStock reports whether no size of the product is left.
func (p *Product) IsOutOfStock() bool { return p.Stock == 0 }

// Query describes how the product list is searched, filtered and sorted.
type Query struct {
	Search   string
	Supplier string
	Sort     string
}

// ProductInput is the data of the product form exactly as the user typed it.
type ProductInput struct {
	Article        string
	Title          string
	Description    string
	CategoryID     int
	ManufacturerID int
	SupplierID     int
	UnitID         int
	Price          string
	Discount       string
	Sizes          []SizeInput
}

// SizeInput is the quantity of one size as the user typed it.
type SizeInput struct {
	Size     int
	Quantity string
}

// ProductData is a checked product ready to be stored.
type ProductData struct {
	Article        string
	Title          string
	Description    string
	CategoryID     int
	ManufacturerID int
	SupplierID     int
	UnitID         int
	PriceKopecks   int64
	Discount       int
	Sizes          []SizeStock
	// Photo is the new photo file name; empty keeps the stored photo.
	Photo string
}
