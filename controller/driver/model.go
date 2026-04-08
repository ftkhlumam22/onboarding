package driver

import (
	"day-3/module"
	"net/http"
)

type Controller interface {
	RegisterDriver(w http.ResponseWriter, r *http.Request)
	GetDriverInventory(w http.ResponseWriter, r *http.Request)
	UseInventoryItem(w http.ResponseWriter, r *http.Request)
	InjectDriverPoints(w http.ResponseWriter, r *http.Request)
}

type controller struct {
	module module.Module
}

func NewController(mod module.Module) Controller {
	return &controller{module: mod}
}
