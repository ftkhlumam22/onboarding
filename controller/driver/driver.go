package driver

import (
	"day-3/controller/presenter"
	"day-3/dto/request"
	"day-3/helper"
	driverModule "day-3/module/driver"
	"errors"
	"net/http"
)

func (c *controller) RegisterDriver(w http.ResponseWriter, r *http.Request) {
	var req request.RegisterDriverRequest
	if err := helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	driver, err := c.module.RegisterDriver(r.Context(), req.Name)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusCreated, driver)
}

func (c *controller) GetDriverInventory(w http.ResponseWriter, r *http.Request) {
	driverID, err := helper.ParsePathInt64(r, "driverID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	category := helper.NormalizeLower(r.URL.Query().Get("category"))
	items, err := c.module.GetInventory(r.Context(), driverID, category)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, presenter.InventoryByCategory(driverID, category, items))
}

func (c *controller) UseInventoryItem(w http.ResponseWriter, r *http.Request) {
	driverID, err := helper.ParsePathInt64(r, "driverID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	inventoryID, err := helper.ParsePathInt64(r, "inventoryID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := c.module.UseInventoryItem(r.Context(), driverID, inventoryID)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, item)
}

func (c *controller) InjectDriverPoints(w http.ResponseWriter, r *http.Request) {
	driverID, err := helper.ParsePathInt64(r, "driverID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req request.InjectPointsRequest
	if err := helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	driver, err := c.module.InjectDriverPoints(r.Context(), driverID, req.Points)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, driver)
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
