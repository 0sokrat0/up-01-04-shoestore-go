package entity

import "time"

const DateLayout = "2006-01-02"

type Order struct {
	ID            int
	Status        string
	StatusID      int
	PickupPointID int
	Address       string
	OrderedOn     time.Time
	DeliverOn     time.Time
	PickupCode    int
	Lines         []OrderLine
}

type OrderLine struct {
	Article  string
	Quantity int
}

type OrderInput struct {
	ID            int
	Composition   string
	StatusID      int
	PickupPointID int
	OrderedOn     string
	DeliverOn     string
}

type OrderData struct {
	ID            int
	UserID        int
	StatusID      int
	PickupPointID int
	OrderedOn     time.Time
	DeliverOn     time.Time
	Lines         []OrderLine
}
