package dto

import "order-service/constants"

type OrderHistoryRequest struct {
	OrderID uint                        `json:"orderID"`
	Status  constants.OrderStatusString `json:"status"`
}
