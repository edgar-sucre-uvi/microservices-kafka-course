package domain

import (
	"math/big"
)

/* ========================================================================== */
/*                                Value Objects                               */
/* ========================================================================== */

type OrderID struct {
	value string
}

func (id OrderID) String() string {
	return id.value
}

type StreetAddressID struct {
	value string
}

func (id StreetAddressID) String() string {
	return id.value
}

type StreetAddress struct {
	city       string
	id         StreetAddressID
	postalCode string
	street     string
}

type Product struct {
	name  string
	price big.Float
}

type TrackingID struct {
	value string
}

func (id TrackingID) String() string {
	return id.value
}

type OrderStatus struct {
	value string
}

func (status OrderStatus) String() string {
	return status.value
}

func (status OrderStatus) IsZero() bool {
	return len(status.value) == 0
}

var (
	Pending    = OrderStatus{"PENDING"}
	Paid       = OrderStatus{"PAID"}
	Approved   = OrderStatus{"APPROVED"}
	Cancelling = OrderStatus{"CANCELLING"}
	Cancelled  = OrderStatus{"CANCELLED"}
)

/* ========================================================================== */
/*                                 Aggregates                                 */
/* ========================================================================== */

type Order struct {
	customer        CustomerID
	id              OrderID
	items           []OrderItem
	price           big.Float
	restaurant      RestaurantID
	status          OrderStatus
	streetAddress   StreetAddress
	trackingID      TrackingID
	failureMessages []string
}

func (o Order) Validate()   {}
func (o Order) Initialize() {}
func (o Order) Pay()        {}
func (o Order) Approve()    {}
func (o Order) InitCancel() {}
func (o Order) Cancel()     {}

func (o Order) Customer() CustomerID {
	return o.customer
}

func (o Order) ID() OrderID {
	return o.id
}

func (o Order) Items() []OrderItem {
	return o.items
}

func (o Order) Price() big.Float {
	return o.price
}

func (o Order) Restaurant() RestaurantID {
	return o.restaurant
}

func (o Order) Status() OrderStatus {
	return o.status
}

func (o Order) StreetAddress() StreetAddress {
	return o.streetAddress
}

func (o Order) TrackingID() TrackingID {
	return o.trackingID
}

func (o Order) FailureMessages() []string {
	return o.failureMessages
}
