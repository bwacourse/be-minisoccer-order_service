package repositories

import (
	orderRepository "order-service/repositories/order"
	orderFieldRepository "order-service/repositories/orderfield"
	orderHistoryRepository "order-service/repositories/orderhistory"

	"gorm.io/gorm"
)

type RegistryRepository struct {
	db *gorm.DB
}

type IRegistryRepository interface {
	GetOrder() orderRepository.IOrderRepository
	GetOrderField() orderFieldRepository.IOrderFieldRepository
	GetOrderHistory() orderHistoryRepository.IOrderHistoryRepository
}

func NewRegistryRepository(db *gorm.DB) IRegistryRepository {
	return &RegistryRepository{
		db: db,
	}
}

// GetOrder implements [IRegistryRepository].
func (r *RegistryRepository) GetOrder() orderRepository.IOrderRepository {
	return orderRepository.NewOrderRepository(r.db)
}

// GetOrderField implements [IRegistryRepository].
func (r *RegistryRepository) GetOrderField() orderFieldRepository.IOrderFieldRepository {
	return orderFieldRepository.NewOrderFieldRepository(r.db)
}

// GetOrderHistory implements [IRegistryRepository].
func (r *RegistryRepository) GetOrderHistory() orderHistoryRepository.IOrderHistoryRepository {
	return orderHistoryRepository.NewOrderHistoryRepository(r.db)
}
