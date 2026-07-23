package services

import (
	"order-service/clients"
	"order-service/repositories"
	services "order-service/services/order"
)

type RegistryService struct {
	repository repositories.IRegistryRepository
	client     clients.IClientRegistry
}

type IRegistryService interface {
	GetOrder() services.IOrderService
}

func NewRegistryService(repository repositories.IRegistryRepository, client clients.IClientRegistry) IRegistryService {
	return &RegistryService{
		repository: repository,
		client:     client,
	}
}

// GetOrder implements [IRegistryService].
func (r *RegistryService) GetOrder() services.IOrderService {
	return services.NewOrderService(r.repository, r.client)
}
