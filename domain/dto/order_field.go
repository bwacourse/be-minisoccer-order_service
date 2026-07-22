package dto

type OrderFieldRequest struct {
	OrderID         uint   `json:"orderID"`
	FieldScheduleID string `json:"fieldScheduleID"`
}
