package controllers

import (
	"net/http"
	errValidation "order-service/common/error"
	"order-service/common/response"
	"order-service/domain/dto"
	"order-service/services"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
)

type OrderController struct {
	service services.IRegistryService
}

type IOrderController interface {
	GetAllWithPagination(*gin.Context)
	GetByUUID(*gin.Context)
	GetOrderByUser(*gin.Context)
	Create(*gin.Context)
}

func NewOrderController(service services.IRegistryService) IOrderController {
	return &OrderController{
		service: service,
	}
}

// GetAllWithPagination implements [IPaymentController].
func (p *OrderController) GetAllWithPagination(ctx *gin.Context) {
	var params dto.OrderRequestParam

	err := ctx.ShouldBindQuery(&params)

	if err != nil {
		response.HttpResponse(response.ParamHTTPResponse{
			Gin:  ctx,
			Code: http.StatusBadRequest,
			Err:  err,
		})
		return
	}

	validate := validator.New()

	// Validate the request parameters
	if err = validate.Struct(params); err != nil {
		errMessage := http.StatusText(http.StatusUnprocessableEntity)
		errResponse := errValidation.ErrValidationResponse(err)

		response.HttpResponse(response.ParamHTTPResponse{
			Code:    http.StatusBadRequest,
			Err:     err,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     ctx,
		})
		return
	}

	result, err := p.service.GetOrder().GetAllWithPagination(ctx, &params)

	if err != nil {
		response.HttpResponse(response.ParamHTTPResponse{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})
		return
	}

	response.HttpResponse(response.ParamHTTPResponse{
		Code: http.StatusOK,
		Data: result,
		Gin:  ctx,
	})
}

// GetByUUID implements [IPaymentController].
func (p *OrderController) GetByUUID(ctx *gin.Context) {
	result, err := p.service.GetOrder().GetByUUID(ctx, ctx.Param("uuid"))

	if err != nil {
		response.HttpResponse(response.ParamHTTPResponse{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})
		return
	}

	response.HttpResponse(response.ParamHTTPResponse{
		Code: http.StatusOK,
		Data: result,
		Gin:  ctx,
	})
}

// GetOrderByUser implements [IPaymentController].
func (p *OrderController) GetOrderByUser(ctx *gin.Context) {
	result, err := p.service.GetOrder().GetOrderByUserID(ctx.Request.Context())

	if err != nil {
		response.HttpResponse(response.ParamHTTPResponse{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})
		return
	}

	response.HttpResponse(response.ParamHTTPResponse{
		Code: http.StatusOK,
		Data: result,
		Gin:  ctx,
	})
}

// Create implements [IPaymentController].
func (p *OrderController) Create(ctx *gin.Context) {
	var (
		request    dto.OrderRequest
		ctxRequest = ctx.Request.Context()
	)

	err := ctx.ShouldBindJSON(&request)

	if err != nil {
		response.HttpResponse(response.ParamHTTPResponse{
			Gin:  ctx,
			Code: http.StatusBadRequest,
			Err:  err,
		})
		return
	}

	validate := validator.New()

	// Validate the request parameters
	if err = validate.Struct(request); err != nil {
		errMessage := http.StatusText(http.StatusUnprocessableEntity)
		errResponse := errValidation.ErrValidationResponse(err)

		response.HttpResponse(response.ParamHTTPResponse{
			Code:    http.StatusBadRequest,
			Err:     err,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     ctx,
		})
		return
	}

	result, err := p.service.GetOrder().Create(ctxRequest, &request)

	if err != nil {
		response.HttpResponse(response.ParamHTTPResponse{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})
		return
	}

	response.HttpResponse(response.ParamHTTPResponse{
		Code: http.StatusCreated,
		Data: result,
		Gin:  ctx,
	})
}
