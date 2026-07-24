package controllers

import (
	order "order-service/controllers/http/order"
	"order-service/services"
)

type RegistryController struct {
	service services.IRegistryService
}

type IRegistryController interface {
	GetOrder() order.IOrderController
}

func NewRegistryController(service services.IRegistryService) IRegistryController {
	return &RegistryController{
		service: service,
	}
}

func (r *RegistryController) GetOrder() order.IOrderController {
	return order.NewOrderController(r.service)
}
