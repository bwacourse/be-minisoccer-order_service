package repositories

import (
	"context"
	"order-service/domain/dto"
	"order-service/domain/models"

	"gorm.io/gorm"

	errWrap "order-service/common/error"
	errConstant "order-service/constants/error"
)

type OrderHistoryRepository struct {
	db *gorm.DB
}

type IOrderHistoryRepository interface {
	Create(context.Context, *gorm.DB, *dto.OrderHistoryRequest) error
}

func NewOrderHistoryRepository(db *gorm.DB) IOrderHistoryRepository {
	return &OrderHistoryRepository{db: db}
}

// Create implements [IOrderHistoryRepository].
func (o *OrderHistoryRepository) Create(ctx context.Context, tx *gorm.DB, request *dto.OrderHistoryRequest) error {
	orderHistory := &models.OrderHistory{
		OrderID: request.OrderID,
		Status:  request.Status,
	}

	err := tx.WithContext(ctx).Create(&orderHistory).Error

	if err != nil {
		return errWrap.WrapError(errConstant.ErrSQLError)
	}

	return nil
}
