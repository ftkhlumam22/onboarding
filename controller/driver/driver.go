package driver

import (
	"day-3/dto/request"
	"day-3/dto/response"
	"day-3/helper"
	driverModule "day-3/module/driver"
	driverRepository "day-3/repository/driver"
	"errors"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
	"strings"
)

func (c *controller) RegisterDriver(w http.ResponseWriter, r *http.Request) {
	var req request.RegisterDriverRequest
	if err := helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	driver, err := c.module.Driver.RegisterDriver(r.Context(), req.Name)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusCreated, toDriverResponse(driver))
}

func (c *controller) GetDriverInventory(w http.ResponseWriter, r *http.Request) {
	driverID, err := parseIDParam(r, "driverID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	category := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("category")))
	items, err := c.module.Driver.GetInventory(r.Context(), driverID, category)
	if err != nil {
		writeError(w, err)
		return
	}

	result := response.InventoryByCategory{
		DriverID:        driverID,
		ItemsByCategory: map[string][]response.InventoryItem{},
	}

	if category == "" {
		result.ItemsByCategory[driverRepository.CategoryVoucher] = []response.InventoryItem{}
		result.ItemsByCategory[driverRepository.CategoryToken] = []response.InventoryItem{}
	}

	for _, item := range items {
		result.ItemsByCategory[item.Category] = append(
			result.ItemsByCategory[item.Category],
			toInventoryItemResponse(item),
		)
	}

	if category != "" {
		result.Category = category
		if _, ok := result.ItemsByCategory[category]; !ok {
			result.ItemsByCategory[category] = []response.InventoryItem{}
		}
	}

	helper.WriteJSON(w, http.StatusOK, result)
}

func (c *controller) UseInventoryItem(w http.ResponseWriter, r *http.Request) {
	driverID, err := parseIDParam(r, "driverID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	inventoryID, err := parseIDParam(r, "inventoryID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := c.module.Driver.UseInventoryItem(r.Context(), driverID, inventoryID)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, toInventoryItemResponse(item))
}

func (c *controller) InjectDriverPoints(w http.ResponseWriter, r *http.Request) {
	driverID, err := parseIDParam(r, "driverID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req request.InjectPointsRequest
	if err := helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	driver, err := c.module.Driver.InjectDriverPoints(r.Context(), driverID, req.Points)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, toDriverResponse(driver))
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
	case errors.Is(err, driverModule.ErrInvalidName),
		errors.Is(err, driverModule.ErrInvalidDriverID),
		errors.Is(err, driverModule.ErrInvalidItemID),
		errors.Is(err, driverModule.ErrInvalidCategory),
		errors.Is(err, driverModule.ErrInvalidPoints):
		helper.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, driverModule.ErrDriverNotFound),
		errors.Is(err, driverModule.ErrInventoryNotFound):
		helper.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, driverModule.ErrItemAlreadyUsed):
		helper.WriteError(w, http.StatusConflict, err.Error())
	default:
		helper.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}

func toDriverResponse(driver driverRepository.Driver) response.Driver {
	return response.Driver{
		ID:     driver.ID,
		Name:   driver.Name,
		Points: driver.Points,
	}
}

func toInventoryItemResponse(item driverRepository.InventoryItem) response.InventoryItem {
	return response.InventoryItem{
		ID:       item.ID,
		BundleID: item.BundleID,
		Name:     item.Name,
		Category: item.Category,
		Amount:   item.Amount,
		IsUsed:   item.IsUsed,
		UsedAt:   item.UsedAt,
	}
}
