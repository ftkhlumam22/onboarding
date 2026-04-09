package router

import (
	"day-3/controller"
	"github.com/go-chi/chi/v5"
	"net/http"
)

type Router interface {
	CollectRouter() http.Handler
}

type router struct {
	controller controller.Controller
	route      *chi.Mux
}

func NewRouter(appController controller.Controller, route *chi.Mux) Router {
	return &router{
		controller: appController,
		route:      route,
	}
}

func (r *router) CollectRouter() http.Handler {
	r.route.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.route.Route("/drivers", func(route chi.Router) {
		route.Post("/register", r.controller.Driver.RegisterDriver)
		route.Get("/{driverID}/inventory", r.controller.Driver.GetDriverInventory)
		route.Post("/{driverID}/inventory/{inventoryID}/use", r.controller.Driver.UseInventoryItem)
		route.Post("/{driverID}/points", r.controller.Driver.InjectDriverPoints)
		route.Post("/{driverID}/orders/temporary", r.controller.Order.CreateTemporaryOrder)
		route.Put("/{driverID}/orders/temporary/{orderNumber}", r.controller.Order.EditTemporaryOrder)
		route.Delete("/{driverID}/orders/temporary/{orderNumber}", r.controller.Order.DeleteTemporaryOrder)
		route.Post("/{driverID}/orders/submit", r.controller.Order.SubmitTemporaryOrders)
	})

	r.route.Get("/bundles", r.controller.Reward.ListAvailableBundles)
	r.route.Post("/bundles/{bundleID}/purchase", r.controller.Reward.BuyBundle)

	return r.route
}
