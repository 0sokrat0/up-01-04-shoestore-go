package entity

import "time"

// DateLayout is the format of dates exchanged with the user.
const DateLayout = "2006-01-02"

// Order is a customer order with the data shown in the order list.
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

// OrderLine is one position of an order.
type OrderLine struct {
	Article  string
	Quantity int
}

// OrderInput is the data of the order form exactly as the user typed it.
type OrderInput struct {
	ID            int
	Composition   string
	StatusID      int
	PickupPointID int
	OrderedOn     string
	DeliverOn     string
}

// OrderData is a checked order ready to be stored. ID is zero for a new order.
type OrderData struct {
	ID            int
	UserID        int
	StatusID      int
	PickupPointID int
	OrderedOn     time.Time
	DeliverOn     time.Time
	Lines         []OrderLine
}
