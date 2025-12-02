package delivery

type assignRequest struct {
	OrderID string `json:"order_id"`
}

type unassignRequest struct {
	OrderID string `json:"order_id"`
}
