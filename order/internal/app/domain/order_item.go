package domain

import "math/big"

type OrderItemID struct {
}

type OrderItem struct {
	id       OrderItemID
	price    big.Float
	product  Product
	quantity int
	subTotal big.Float
}
