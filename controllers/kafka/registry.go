package kafka

import (
	paymentKafka "order-service/controllers/kafka/payment"
	"order-service/services"
)

type RegistryKafka struct {
	service services.IRegistryService
}

type IRegistryKafka interface {
	GetPayment() paymentKafka.IPaymentKafka
}

func NewRegistryKafka(service services.IRegistryService) IRegistryKafka {
	return &RegistryKafka{service: service}
}

func (r *RegistryKafka) GetPayment() paymentKafka.IPaymentKafka {
	return paymentKafka.NewPaymentKafka(r.service)
}
