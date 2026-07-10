package domain

import "time"

type OrderCreatedEvent struct {
	Order     Order
	CreatedAt time.Time
}

type OrderPaidEvent struct {
	Order     Order
	CreatedAt time.Time
}

type OrderCancellEvent struct {
	Order     Order
	CreatedAt time.Time
}
