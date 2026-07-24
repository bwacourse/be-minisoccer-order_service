package routes

import (
	"order-service/clients"
	controllers "order-service/controllers/http"
	orderRoute "order-service/routes/order"

	"github.com/gin-gonic/gin"
)

type RegistryRoute struct {
	controller  controllers.IRegistryController
	client      clients.IClientRegistry
	routerGroup *gin.RouterGroup
}

type IRegistryRoute interface {
	Serve()
}

func NewRegistryRoute(controller controllers.IRegistryController, client clients.IClientRegistry, routerGroup *gin.RouterGroup) IRegistryRoute {
	return &RegistryRoute{
		controller:  controller,
		client:      client,
		routerGroup: routerGroup,
	}
}

// Serve implements [IRegistryRoute].
func (r *RegistryRoute) Serve() {
	r.orderRoute().Run()
}

func (r *RegistryRoute) orderRoute() orderRoute.IOrderRoute {
	return orderRoute.NewOrderRoute(r.controller, r.client, r.routerGroup)
}
