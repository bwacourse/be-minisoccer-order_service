package clients

import (
	"order-service/constants"

	"github.com/google/uuid"
)

type PaymentResponse struct {
	Code    string      `json:"code"`
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    PaymentData `json:"data"`
}

type PaymentData struct {
	UUID          uuid.UUID                     `json:"uuid"`
	OrderID       uuid.UUID                     `json:"orderId"`
	Amount        float64                       `json:"amount"`
	Status        constants.PaymentStatusString `json:"status"`
	PaymentLink   string                        `json:"paymentLink"`
	InvoiceLink   *string                       `json:"invoiceLink,omitempty"`
	TransactionID *string                       `json:"transactionId,omitempty"`
	VANumber      *string                       `json:"vaNumber,omitempty"`
	Bank          *string                       `json:"bank,omitempty"`
	Acquirer      *string                       `json:"acquirer,omitempty"`
	PaidAt        *string                       `json:"paidAt,omitempty"`
	Description   *string                       `json:"description"`
	ExpiredAt     string                        `json:"expiredAt"`
	CreatedAt     string                        `json:"createdAt"`
	UpdatedAt     string                        `json:"updatedAt"`
}
