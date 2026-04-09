package reward

import (
	rewardModule "day-3/module/reward"
	"net/http"
)

type Controller interface {
	ListAvailableBundles(w http.ResponseWriter, r *http.Request)
	BuyBundle(w http.ResponseWriter, r *http.Request)
}

type controller struct {
	module rewardModule.Module
}

func NewController(mod rewardModule.Module) Controller {
	return &controller{module: mod}
}
