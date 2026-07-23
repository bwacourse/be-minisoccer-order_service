package repositories

import (
	"context"
	"errors"
	"fmt"
	"order-service/domain/dto"
	"order-service/domain/models"
	"strconv"
	"time"

	errWrap "order-service/common/error"
	errConstant "order-service/constants/error"
	errOrder "order-service/constants/error/order"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

type IOrderRepository interface {
	FindAllWithPagination(context.Context, *dto.OrderRequestParam) ([]models.Order, int64, error)
	FindByUserID(context.Context, string) ([]models.Order, error)
	FindByUUID(context.Context, string) (*models.Order, error)
	Create(context.Context, *gorm.DB, *models.Order) (*models.Order, error)
	Update(context.Context, *gorm.DB, *models.Order, uuid.UUID) error
}

func NewOrderRepository(db *gorm.DB) IOrderRepository {
	return &OrderRepository{db: db}
}

// FindAllWithPagination implements [IOrderRepository].
func (o *OrderRepository) FindAllWithPagination(ctx context.Context, params *dto.OrderRequestParam) ([]models.Order, int64, error) {
	var (
		orders []models.Order
		sort   string
		total  int64
	)

	if params.SortColumn != nil {
		sort = fmt.Sprintf("%s %s", *params.SortColumn, *params.SortOrder)
	} else {
		sort = "created_at desc"
	}

	limit := params.Limit
	offset := (params.Page - 1) * params.Limit // Calculate offset

	// Get all payment with pagination
	err := o.db.WithContext(ctx).Limit(limit).Offset(offset).Order(sort).Find(&orders).Error

	if err != nil {
		return nil, 0, errWrap.WrapError(errConstant.ErrSQLError)
	}

	// Get total payment
	err = o.db.WithContext(ctx).Model(&orders).Count(&total).Error

	if err != nil {
		return nil, 0, errWrap.WrapError(errConstant.ErrSQLError)
	}

	return orders, total, nil
}

// FindByUserID implements [IOrderRepository].
func (o *OrderRepository) FindByUserID(ctx context.Context, userID string) ([]models.Order, error) {
	var orders []models.Order

	err := o.db.WithContext(ctx).Where("user_id = ?", userID).Find(&orders).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errWrap.WrapError(errOrder.ErrOrderNotFound)
		}

		return nil, errWrap.WrapError(errConstant.ErrSQLError)
	}

	return orders, nil
}

// FindByUUID implements [IOrderRepository].
func (p *OrderRepository) FindByUUID(ctx context.Context, uuid string) (*models.Order, error) {
	var order models.Order

	err := p.db.WithContext(ctx).Where("uuid = ?", uuid).First(&order).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errWrap.WrapError(errOrder.ErrOrderNotFound)
		}

		return nil, errWrap.WrapError(errConstant.ErrSQLError)
	}

	return &order, nil
}

/*
***
** Private Method **
***
 */

func (p *OrderRepository) incrementCode(ctx context.Context) (*string, error) {
	var (
		order  *models.Order
		result string
		today  = time.Now().Format("20060102")
	)

	err := p.db.WithContext(ctx).Order("id desc").First(&order).Error

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errWrap.WrapError(errConstant.ErrSQLError)
		}
	}

	if order.ID != 0 {
		orderCode := order.Code
		splitOrderName, _ := strconv.Atoi(orderCode[4:9])
		code := splitOrderName + 1

		result = fmt.Sprintf("ORD-%5d-%s", code, today)
	} else {
		result = fmt.Sprintf("ORD-%5d-%s", 1, today)
	}

	return &result, nil
}

// Create implements [IOrderRepository].
func (o *OrderRepository) Create(ctx context.Context, tx *gorm.DB, request *models.Order) (*models.Order, error) {
	code, err := o.incrementCode(ctx)

	if err != nil {
		return nil, err
	}

	order := &models.Order{
		UUID:   uuid.New(),
		Code:   *code,
		UserID: request.UserID,
		Amount: request.Amount,
		Date:   request.Date,
		Status: request.Status,
		IsPaid: request.IsPaid,
	}

	err = tx.WithContext(ctx).Create(order).Error

	if err != nil {
		return nil, errWrap.WrapError(errConstant.ErrSQLError)
	}

	return order, nil
}

// Update implements [IOrderRepository].
func (o *OrderRepository) Update(ctx context.Context, tx *gorm.DB, request *models.Order, uuid uuid.UUID) error {

	err := tx.WithContext(ctx).Model(&models.Order{}).Where("uuid = ?", uuid).Updates(request).Error

	if err != nil {
		return errWrap.WrapError(errConstant.ErrSQLError)
	}

	return nil
}
