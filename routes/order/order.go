package order

import (
	"order-service/clients"
	"order-service/constants"
	controllers "order-service/controllers/http"
	"order-service/middlewares"

	"github.com/gin-gonic/gin"
)

type OrderRoute struct {
	controller  controllers.IRegistryController
	client      clients.IClientRegistry
	routerGroup *gin.RouterGroup
}

type IOrderRoute interface {
	Run()
}

func NewOrderRoute(controller controllers.IRegistryController, client clients.IClientRegistry, routerGroup *gin.RouterGroup) IOrderRoute {
	return &OrderRoute{
		controller:  controller,
		client:      client,
		routerGroup: routerGroup,
	}
}

func (r *OrderRoute) Run() {
	group := r.routerGroup.Group("/order")

	group.Use(middlewares.Authenticate())

	group.GET("", middlewares.CheckRole([]string{
		constants.Admin,
		constants.Customer,
	}, r.client), r.controller.GetOrder().GetAllWithPagination)

	group.GET("/:uuid", middlewares.CheckRole([]string{
		constants.Admin,
		constants.Customer,
	}, r.client), r.controller.GetOrder().GetByUUID)

	group.GET("/user", middlewares.CheckRole([]string{
		constants.Customer,
	}, r.client), r.controller.GetOrder().GetOrderByUser)

	group.POST("", middlewares.CheckRole([]string{
		constants.Customer,
	}, r.client), r.controller.GetOrder().Create)
}
