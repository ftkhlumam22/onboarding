package reward

import (
	"day-3/module"
	"net/http"
)

type Controller interface {
	ListAvailableBundles(w http.ResponseWriter, r *http.Request)
	BuyBundle(w http.ResponseWriter, r *http.Request)
}

type controller struct {
	module module.Module
}

func NewController(mod module.Module) Controller {
	return &controller{module: mod}
}
