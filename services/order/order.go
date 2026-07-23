package order

import (
	"context"
	"fmt"
	"order-service/clients"
	clientField "order-service/clients/field"
	clientPayment "order-service/clients/payment"
	clientUser "order-service/clients/user"
	"order-service/common/util"
	"order-service/constants"
	errOrder "order-service/constants/error/order"
	"order-service/domain/dto"
	"order-service/domain/models"
	"order-service/repositories"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderService struct {
	repository repositories.IRegistryRepository
	client     clients.IClientRegistry
}

type IOrderService interface {
	GetAllWithPagination(context.Context, *dto.OrderRequestParam) (*util.PaginationResult, error)
	GetByUUID(context.Context, string) (*dto.OrderResponse, error)
	GetOrderByUserID(context.Context) ([]dto.OrderByUserIDResponse, error)
	Create(context.Context, *dto.OrderRequest) (*dto.OrderResponse, error)
	HandlePayment(context.Context, *dto.PaymentData) error
}

func NewOrderService(repository repositories.IRegistryRepository, client clients.IClientRegistry) IOrderService {
	return &OrderService{
		repository: repository,
		client:     client,
	}
}

// GetAllWithPagination implements [IPaymentService].
func (o *OrderService) GetAllWithPagination(ctx context.Context, params *dto.OrderRequestParam) (*util.PaginationResult, error) {
	orders, total, err := o.repository.GetOrder().FindAllWithPagination(ctx, params)

	if err != nil {
		return nil, err
	}

	var orderResults = make([]dto.OrderResponse, 0, len(orders))

	for _, order := range orders {
		user, err := o.client.GetUser().GetUserByUUID(ctx, order.UserID)

		if err != nil {
			return nil, err
		}

		orderResults = append(orderResults, dto.OrderResponse{
			UUID:      order.UUID,
			Code:      order.Code,
			UserName:  user.Name,
			Amount:    order.Amount,
			Status:    order.Status.GetStatusString(),
			OrderDate: order.Date,
			CreatedAt: *order.CreatedAt,
			UpdatedAt: *order.UpdatedAt,
		})
	}

	paginationParam := util.PaginationParam{
		Page:  params.Page,
		Limit: params.Limit,
		Count: total,
		Data:  orderResults,
	}

	response := util.GeneratePagination(paginationParam)

	return &response, nil
}

// GetByUUID implements [IOrderService].
func (o *OrderService) GetByUUID(ctx context.Context, uuid string) (*dto.OrderResponse, error) {
	order, err := o.repository.GetOrder().FindByUUID(ctx, uuid)

	if err != nil {
		return nil, err
	}

	user, err := o.client.GetUser().GetUserByUUID(ctx, order.UserID)

	if err != nil {
		return nil, err
	}

	response := dto.OrderResponse{
		UUID:      order.UUID,
		Code:      order.Code,
		UserName:  user.Name,
		Amount:    order.Amount,
		Status:    order.Status.GetStatusString(),
		OrderDate: order.Date,
		CreatedAt: *order.CreatedAt,
		UpdatedAt: *order.UpdatedAt,
	}

	return &response, nil
}

// GetOrderByUserID implements [IOrderService].
func (o *OrderService) GetOrderByUserID(ctx context.Context) ([]dto.OrderByUserIDResponse, error) {
	var (
		orders []models.Order
		user   = ctx.Value(constants.User).(*clientUser.UserData)
		err    error
	)

	orders, err = o.repository.GetOrder().FindByUserID(ctx, user.UUID.String())

	if err != nil {
		return nil, err
	}

	ordersList := make([]dto.OrderByUserIDResponse, 0, len(orders))

	for _, order := range orders {
		payment, err := o.client.GetPayment().GetPaymentByUUID(ctx, order.PaymentID)

		if err != nil {
			return nil, err
		}

		ordersList = append(ordersList, dto.OrderByUserIDResponse{
			Code:        order.Code,
			Amount:      util.RupiahFormat(&order.Amount),
			Status:      order.Status.GetStatusString(),
			OrderDate:   order.Date.String(),
			PaymentLink: payment.PaymentLink,
			InvoiceLink: payment.InvoiceLink,
		})
	}

	return ordersList, nil
}

// Create implements [IOrderService].
func (o *OrderService) Create(ctx context.Context, request *dto.OrderRequest) (*dto.OrderResponse, error) {
	var (
		order               *models.Order
		txErr, err          error
		user                = ctx.Value(constants.User).(*clientUser.UserData)
		field               *clientField.FieldData
		paymentResponse     *clientPayment.PaymentData
		orderFieldSchedules = make([]models.OrderField, 0, len(request.FieldScheduleIDs))
		totalAmount         float64
	)

	// check if Field Schedule exists and check payment status
	for _, fieldScheduleID := range request.FieldScheduleIDs {
		uuidParsed := uuid.MustParse(fieldScheduleID)

		field, err = o.client.GetField().GetFieldByUUID(ctx, uuidParsed)

		if err != nil {
			return nil, err
		}

		totalAmount += field.PricePerHour

		if field.Status == constants.BookedStatus.String() {
			return nil, errOrder.ErrFieldAlreadyBooked
		}
	}

	// transaction create order and call payment
	err = o.repository.GetTx().Transaction(func(tx *gorm.DB) error {
		order, txErr = o.repository.GetOrder().Create(ctx, tx, &models.Order{
			UserID: user.UUID,
			Amount: totalAmount,
			Date:   time.Now(),
			Status: constants.Pending,
			IsPaid: false,
		})

		if txErr != nil {
			return txErr
		}

		// mapping order_field_schedule_ID
		for _, fieldScheduleID := range request.FieldScheduleIDs {
			uuidParsed := uuid.MustParse(fieldScheduleID)

			orderFieldSchedules = append(orderFieldSchedules, models.OrderField{
				OrderID:         order.ID,
				FieldScheduleID: uuidParsed,
			})
		}

		// create order_field_schedule
		txErr = o.repository.GetOrderField().Create(ctx, tx, orderFieldSchedules)

		if txErr != nil {
			return txErr
		}

		// create orderHistory
		txErr = o.repository.GetOrderHistory().Create(ctx, tx, &dto.OrderHistoryRequest{
			Status:  constants.Pending.GetStatusString(),
			OrderID: order.ID,
		})

		if txErr != nil {
			return txErr
		}

		expiredAt := time.Now().Add(1 * time.Hour) // Expired 1 hour for payment

		description := fmt.Sprintf("Pembayaran Sewa %s", field.FieldName)

		// create payment_link
		paymentResponse, txErr = o.client.GetPayment().CreatePaymentLink(ctx, &dto.PaymentRequest{
			OrderID:     order.UUID,
			ExpiredAt:   expiredAt,
			Amount:      totalAmount,
			Description: description,
			CustomerDetail: dto.CustomerDetail{
				Name:  user.Name,
				Email: user.Email,
				Phone: user.PhoneNumber,
			},
			ItemDetails: []dto.ItemDetail{
				{
					ID:       uuid.New(),
					Name:     description,
					Amount:   totalAmount,
					Quantity: 1,
				},
			},
		})

		if txErr != nil {
			return txErr
		}

		// update order_with_paymentId
		txErr = o.repository.GetOrder().Update(ctx, tx, &models.Order{
			PaymentID: paymentResponse.UUID,
		}, order.UUID)

		return nil
	})

	if err != nil {
		return nil, err
	}

	response := dto.OrderResponse{
		UUID:      order.UUID,
		Code:      order.Code,
		UserName:  user.Name,
		Amount:    order.Amount,
		Status:    order.Status.GetStatusString(),
		OrderDate: order.Date,
		CreatedAt: *order.CreatedAt,
		UpdatedAt: *order.UpdatedAt,
	}

	return &response, nil

}

// HandlePayment implements [IOrderService].
func (o *OrderService) HandlePayment(ctx context.Context, request *dto.PaymentData) error {
	var (
		err, txErr          error
		order               *models.Order
		orderFieldSchedules []models.OrderField
	)

	// map payment_status to order
	status, body := o.mapPaymentStatusToOrder(request)

	err = o.repository.GetTx().Transaction(func(tx *gorm.DB) error {
		txErr = o.repository.GetOrder().Update(ctx, tx, body, request.OrderID)

		if txErr != nil {
			return txErr
		}

		order, txErr = o.repository.GetOrder().FindByUUID(ctx, request.OrderID.String())

		if txErr != nil {
			return txErr
		}

		// update order field schedule status
		txErr = o.repository.GetOrderHistory().Create(ctx, tx, &dto.OrderHistoryRequest{
			Status:  status.GetStatusString(),
			OrderID: order.ID,
		})

		if txErr != nil {
			return txErr
		}

		if request.Status == constants.SettlementPaymentStatus {
			// get all order_field_schedule
			orderFieldSchedules, txErr = o.repository.GetOrderField().FindByOrderID(ctx, order.ID)

			if txErr != nil {
				return txErr
			}

			fieldScheduleIDs := make([]string, 0, len(orderFieldSchedules))

			// mapping field_schedule_id to update
			for _, itemFieldSchedule := range orderFieldSchedules {
				fieldScheduleIDs = append(fieldScheduleIDs, itemFieldSchedule.FieldScheduleID.String())
			}

			// update field_schedule status
			txErr = o.client.GetField().UpdateStatus(&dto.UpdateFieldScheduleStatusRequest{
				FieldScheduleIDs: fieldScheduleIDs,
			})

			if txErr != nil {
				return txErr
			}
		}

		return nil
	})

	if err != nil {
		return err
	}

	return nil
}

/*
**
** Private Method
**/

func (o *OrderService) mapPaymentStatusToOrder(request *dto.PaymentData) (constants.OrderStatus, *models.Order) {
	var (
		status constants.OrderStatus
		order  *models.Order
	)

	// check payment status from midtrans
	switch request.Status {
	case constants.SettlementPaymentStatus:
		status = constants.PaymentSuccess

		order = &models.Order{
			IsPaid:    true,
			PaymentID: request.PaymentID,
			PaidAt:    request.PaidAt,
			Status:    status,
		}
	case constants.ExpirePaymentStatus:
		status = constants.Expired

		order = &models.Order{
			IsPaid:    false,
			PaymentID: request.PaymentID,
			Status:    status,
		}
	case constants.PendingPaymentStatus:
		status = constants.PendingPayment
		order = &models.Order{
			IsPaid:    false,
			PaymentID: request.PaymentID,
			Status:    status,
		}

	}

	return status, order
}
