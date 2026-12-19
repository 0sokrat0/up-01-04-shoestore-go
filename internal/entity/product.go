package entity

const discountThreshold = 15

const AllSuppliers = "Все поставщики"

const (
	SortNone      = ""
	SortStockAsc  = "asc"
	SortStockDesc = "desc"
)

type SizeStock struct {
	Size     int
	Quantity int
}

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

func (p *Product) DiscountedKopecks() int64 {
	return (p.PriceKopecks*int64(100-p.Discount) + 50) / 100
}

func (p *Product) IsBigDiscount() bool { return p.Discount > discountThreshold }

func (p *Product) IsOutOfStock() bool { return p.Stock == 0 }

type Query struct {
	Search   string
	Supplier string
	Sort     string
}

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

type SizeInput struct {
	Size     int
	Quantity string
}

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
	Photo          string
}
