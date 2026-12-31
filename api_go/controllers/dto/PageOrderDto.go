package dto

// PageOrderDto names the pages to keep, counted from 1, in their new order.
type PageOrderDto struct {
	Order []int `json:"order" validate:"required"`
}
