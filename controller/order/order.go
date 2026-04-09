package order

import (
	"day-3/dto/request"
	"day-3/helper"
	orderModule "day-3/module/order"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (c *controller) CreateTemporaryOrder(w http.ResponseWriter, r *http.Request) {
	driverID, err := helper.ParsePathInt64(r, "driverID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req request.UpsertTemporaryOrderRequest
	if err := helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	tempOrder, err := c.module.CreateTemporaryOrder(r.Context(), driverID, req.OrderNumber)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusCreated, tempOrder)
}

func (c *controller) EditTemporaryOrder(w http.ResponseWriter, r *http.Request) {
	driverID, err := helper.ParsePathInt64(r, "driverID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	currentOrderNumber := chi.URLParam(r, "orderNumber")
	if currentOrderNumber == "" {
		helper.WriteError(w, http.StatusBadRequest, "missing path parameter: orderNumber")
		return
	}

	var req request.UpsertTemporaryOrderRequest
	if err := helper.DecodeJSON(r, &req); err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	tempOrder, err := c.module.EditTemporaryOrder(
		r.Context(),
		driverID,
		currentOrderNumber,
		req.OrderNumber,
	)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, tempOrder)
}

func (c *controller) DeleteTemporaryOrder(w http.ResponseWriter, r *http.Request) {
	driverID, err := helper.ParsePathInt64(r, "driverID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	orderNumber := chi.URLParam(r, "orderNumber")
	if orderNumber == "" {
		helper.WriteError(w, http.StatusBadRequest, "missing path parameter: orderNumber")
		return
	}

	if err := c.module.DeleteTemporaryOrder(r.Context(), driverID, orderNumber); err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "temporary order deleted",
	})
}

func (c *controller) SubmitTemporaryOrders(w http.ResponseWriter, r *http.Request) {
	driverID, err := helper.ParsePathInt64(r, "driverID")
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	orders, err := c.module.SubmitTemporaryOrders(r.Context(), driverID)
	if err != nil {
		writeError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, orders)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, orderModule.ErrInvalidDriverID),
		errors.Is(err, orderModule.ErrInvalidOrderNumber):
		helper.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, orderModule.ErrDriverNotFound),
		errors.Is(err, orderModule.ErrTemporaryOrderNotFound):
		helper.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, orderModule.ErrTemporaryOrderExists),
		errors.Is(err, orderModule.ErrNoTemporaryOrders),
		errors.Is(err, orderModule.ErrOrderAlreadyExists):
		helper.WriteError(w, http.StatusConflict, err.Error())
	case errors.Is(err, orderModule.ErrTemporaryStoreUnavailable):
		helper.WriteError(w, http.StatusServiceUnavailable, err.Error())
	default:
		helper.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
