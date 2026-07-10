package domain

type RestaurantID string

type Restaurant struct {
	id       RestaurantID
	products []Product
	active   bool
}
