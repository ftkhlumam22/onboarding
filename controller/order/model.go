package order

import (
	orderModule "day-3/module/order"
	"net/http"
)

type Controller interface {
	CreateTemporaryOrder(w http.ResponseWriter, r *http.Request)
	EditTemporaryOrder(w http.ResponseWriter, r *http.Request)
	DeleteTemporaryOrder(w http.ResponseWriter, r *http.Request)
	SubmitTemporaryOrders(w http.ResponseWriter, r *http.Request)
}

type controller struct {
	module orderModule.Module
}

func NewController(mod orderModule.Module) Controller {
	return &controller{module: mod}
}
