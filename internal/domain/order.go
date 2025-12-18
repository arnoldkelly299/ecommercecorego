package domain

import "time"

type OrderItem struct {
	ProductID string
	Quantity  int
}

type Order struct {
	ID        string
	Items     []OrderItem
	CreatedAt time.Time
}
