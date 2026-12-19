package entity

type Option struct {
	ID    int
	Title string
}

type CategoryOption struct {
	Option
	SizeFrom int
	SizeTo   int
}

type Lookups struct {
	Categories    []CategoryOption
	Manufacturers []Option
	Suppliers     []Option
	Units         []Option
	Statuses      []Option
	PickupPoints  []Option
}
