package reward

import (
	"day-3/dto/request"
	"day-3/dto/response"
	"day-3/helper"
	rewardModule "day-3/module/reward"
	rewardRepository "day-3/repository/reward"
	"errors"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
)

func (c *controller) ListAvailableBundles(w http.ResponseWriter, r *http.Request) {
	bundles, err := c.module.Reward.ListAvailableBundles(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	responseData := make([]response.Bundle, 0, len(bundles))
	for _, bundle := range bundles {
		responseData = append(responseData, toBundleResponse(bundle))
	}

	helper.WriteJSON(w, http.StatusOK, responseData)
}

func (c *controller) BuyBundle(w http.ResponseWriter, r *http.Request) {
	bundleID, err := parseIDParam(r, "bundleID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req request.BuyBundleRequest
	if err := helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	purchase, err := c.module.Reward.BuyBundle(r.Context(), req.DriverID, bundleID)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, toPurchaseResponse(purchase))
}

func parseIDParam(r *http.Request, key string) (int64, error) {
	rawValue := chi.URLParam(r, key)
	if rawValue == "" {
		return 0, errors.New("missing path parameter: " + key)
	}

	value, err := strconv.ParseInt(rawValue, 10, 64)
	if err != nil {
		return 0, errors.New(key + " must be a valid integer")
	}

	return value, nil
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

func toBundleResponse(bundle rewardRepository.Bundle) response.Bundle {
	items := make([]response.BundleItem, 0, len(bundle.Items))
	for _, item := range bundle.Items {
		items = append(items, response.BundleItem{
			ID:       item.ID,
			Name:     item.Name,
			Category: item.Category,
			Amount:   item.Amount,
			Stock:    item.Stock,
		})
	}

	return response.Bundle{
		ID:          bundle.ID,
		Name:        bundle.Name,
		PricePoints: bundle.PricePoints,
		Stock:       bundle.Stock,
		Items:       items,
	}
}

func toPurchaseResponse(purchase rewardRepository.Purchase) response.PurchaseBundle {
	items := make([]response.InventoryItem, 0, len(purchase.AddedItems))
	for _, item := range purchase.AddedItems {
		items = append(items, response.InventoryItem{
			ID:       item.ID,
			BundleID: item.BundleID,
			Name:     item.Name,
			Category: item.Category,
			Amount:   item.Amount,
			IsUsed:   item.IsUsed,
			UsedAt:   item.UsedAt,
		})
	}

	return response.PurchaseBundle{
		Driver: response.Driver{
			ID:     purchase.Driver.ID,
			Name:   purchase.Driver.Name,
			Points: purchase.Driver.Points,
		},
		Bundle:     toBundleResponse(purchase.Bundle),
		AddedItems: items,
	}
}
