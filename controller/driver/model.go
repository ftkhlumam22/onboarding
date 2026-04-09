package driver

import (
	driverModule "day-3/module/driver"
	"net/http"
)

type Controller interface {
	RegisterDriver(w http.ResponseWriter, r *http.Request)
	GetDriverInventory(w http.ResponseWriter, r *http.Request)
	UseInventoryItem(w http.ResponseWriter, r *http.Request)
	InjectDriverPoints(w http.ResponseWriter, r *http.Request)
}

type controller struct {
	module driverModule.Module
}

func NewController(mod driverModule.Module) Controller {
	return &controller{module: mod}
}
