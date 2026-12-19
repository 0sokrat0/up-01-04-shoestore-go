package entity

// Option is an item of a drop-down list.
type Option struct {
	ID    int
	Title string
}

// CategoryOption is a category together with its range of sizes.
type CategoryOption struct {
	Option
	SizeFrom int
	SizeTo   int
}

// Lookups holds the contents of all drop-down lists.
type Lookups struct {
	Categories    []CategoryOption
	Manufacturers []Option
	Suppliers     []Option
	Units         []Option
	Statuses      []Option
	PickupPoints  []Option
}
