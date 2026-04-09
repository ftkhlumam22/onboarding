package reward

import (
	"day-3/dto/request"
	"day-3/helper"
	rewardModule "day-3/module/reward"
	"errors"
	"net/http"
)

func (c *controller) ListAvailableBundles(w http.ResponseWriter, r *http.Request) {
	bundles, err := c.module.ListAvailableBundles(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, bundles)
}

func (c *controller) BuyBundle(w http.ResponseWriter, r *http.Request) {
	bundleID, err := helper.ParsePathInt64(r, "bundleID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req request.BuyBundleRequest
	if err := helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	purchase, err := c.module.BuyBundle(r.Context(), req.DriverID, bundleID)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, purchase)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, rewardModule.ErrInvalidDriverID),
		errors.Is(err, rewardModule.ErrInvalidBundleID):
		helper.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, rewardModule.ErrDriverNotFound),
		errors.Is(err, rewardModule.ErrBundleNotFound):
		helper.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, rewardModule.ErrInsufficientPoints),
		errors.Is(err, rewardModule.ErrOutOfStock):
		helper.WriteError(w, http.StatusConflict, err.Error())
	default:
		helper.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
