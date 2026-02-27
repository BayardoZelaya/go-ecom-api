package orders

type orderItem struct {
	ProductID      int64 `json:"product_id"`
	Quantity       int32 `json:"quantity"`
	PriceInCenters int32 `json:"price_in_centers"`
}

type createOrderParams struct {
	CustomerID int64       `json:"customer_id"`
	Items      []orderItem `json:"items"`
}
