package order

import (
	"context"
	"crypto/rand"
	"database/sql"
	"strings"

	"day-3/helper"
	orderRepository "day-3/repository/order"

	"github.com/lib/pq"
)

const waybillCharset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func (m *module) CreateTemporaryOrder(ctx context.Context, driverID int64, orderNumber string) (helper.TempOrder, error) {
	normalizedOrderNumber, err := validateOrderNumber(orderNumber)
	if err != nil {
		return helper.TempOrder{}, err
	}
	if driverID <= 0 {
		return helper.TempOrder{}, ErrInvalidDriverID
	}

	driver, err := m.driverRepo.GetDriverByID(ctx, driverID)
	if err != nil {
		if err == sql.ErrNoRows {
			return helper.TempOrder{}, ErrDriverNotFound
		}
		return helper.TempOrder{}, err
	}

	if _, exists, err := m.tempStore.Get(ctx, driverID, normalizedOrderNumber); err != nil {
		if err == helper.ErrTempStoreUnavailable {
			return helper.TempOrder{}, ErrTemporaryStoreUnavailable
		}
		return helper.TempOrder{}, err
	} else if exists {
		return helper.TempOrder{}, ErrTemporaryOrderExists
	}

	tempOrder := helper.TempOrder{
		OrderNumber: normalizedOrderNumber,
		DriverName:  driver.Name,
		Status:      temporaryOrderStatus,
	}
	if err := m.tempStore.Save(ctx, driverID, tempOrder); err != nil {
		if err == helper.ErrTempStoreUnavailable {
			return helper.TempOrder{}, ErrTemporaryStoreUnavailable
		}
		return helper.TempOrder{}, err
	}

	return tempOrder, nil
}

func (m *module) EditTemporaryOrder(
	ctx context.Context,
	driverID int64,
	currentOrderNumber, newOrderNumber string,
) (helper.TempOrder, error) {
	current, err := validateOrderNumber(currentOrderNumber)
	if err != nil {
		return helper.TempOrder{}, err
	}
	updated, err := validateOrderNumber(newOrderNumber)
	if err != nil {
		return helper.TempOrder{}, err
	}
	if driverID <= 0 {
		return helper.TempOrder{}, ErrInvalidDriverID
	}

	driver, err := m.driverRepo.GetDriverByID(ctx, driverID)
	if err != nil {
		if err == sql.ErrNoRows {
			return helper.TempOrder{}, ErrDriverNotFound
		}
		return helper.TempOrder{}, err
	}

	existingOrder, exists, err := m.tempStore.Get(ctx, driverID, current)
	if err != nil {
		if err == helper.ErrTempStoreUnavailable {
			return helper.TempOrder{}, ErrTemporaryStoreUnavailable
		}
		return helper.TempOrder{}, err
	}
	if !exists {
		return helper.TempOrder{}, ErrTemporaryOrderNotFound
	}

	if updated != current {
		if _, exists, err := m.tempStore.Get(ctx, driverID, updated); err != nil {
			if err == helper.ErrTempStoreUnavailable {
				return helper.TempOrder{}, ErrTemporaryStoreUnavailable
			}
			return helper.TempOrder{}, err
		} else if exists {
			return helper.TempOrder{}, ErrTemporaryOrderExists
		}
	}

	existingOrder.OrderNumber = updated
	existingOrder.DriverName = driver.Name
	existingOrder.Status = temporaryOrderStatus

	if err := m.tempStore.Save(ctx, driverID, existingOrder); err != nil {
		if err == helper.ErrTempStoreUnavailable {
			return helper.TempOrder{}, ErrTemporaryStoreUnavailable
		}
		return helper.TempOrder{}, err
	}

	if updated != current {
		if _, err := m.tempStore.Delete(ctx, driverID, current); err != nil {
			if err == helper.ErrTempStoreUnavailable {
				return helper.TempOrder{}, ErrTemporaryStoreUnavailable
			}
			return helper.TempOrder{}, err
		}
	}

	return existingOrder, nil
}

func (m *module) DeleteTemporaryOrder(ctx context.Context, driverID int64, orderNumber string) error {
	normalizedOrderNumber, err := validateOrderNumber(orderNumber)
	if err != nil {
		return err
	}
	if driverID <= 0 {
		return ErrInvalidDriverID
	}

	deleted, err := m.tempStore.Delete(ctx, driverID, normalizedOrderNumber)
	if err != nil {
		if err == helper.ErrTempStoreUnavailable {
			return ErrTemporaryStoreUnavailable
		}
		return err
	}
	if !deleted {
		return ErrTemporaryOrderNotFound
	}

	return nil
}

func (m *module) SubmitTemporaryOrders(ctx context.Context, driverID int64) ([]orderRepository.Order, error) {
	if driverID <= 0 {
		return nil, ErrInvalidDriverID
	}

	driver, err := m.driverRepo.GetDriverByID(ctx, driverID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrDriverNotFound
		}
		return nil, err
	}

	temporaryOrders, err := m.tempStore.GetAll(ctx, driverID)
	if err != nil {
		if err == helper.ErrTempStoreUnavailable {
			return nil, ErrTemporaryStoreUnavailable
		}
		return nil, err
	}
	if len(temporaryOrders) == 0 {
		return nil, ErrNoTemporaryOrders
	}

	orders := make([]orderRepository.Order, 0, len(temporaryOrders))
	for _, temporaryOrder := range temporaryOrders {
		waybill, err := generateWaybill()
		if err != nil {
			return nil, err
		}

		orders = append(orders, orderRepository.Order{
			OrderNumber: temporaryOrder.OrderNumber,
			DriverID:    driver.ID,
			DriverName:  driver.Name,
			Status:      orderRepository.StatusSubmitted,
			Waybill:     waybill,
		})
	}

	createdOrders, err := m.orderRepo.CreateOrders(ctx, orders)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrOrderAlreadyExists
		}
		return nil, err
	}

	if err := m.tempStore.Clear(ctx, driverID); err != nil {
		if err == helper.ErrTempStoreUnavailable {
			return createdOrders, nil
		}
		return nil, err
	}

	return createdOrders, nil
}

func validateOrderNumber(orderNumber string) (string, error) {
	normalized := strings.TrimSpace(orderNumber)
	if normalized == "" || !orderNumberPattern.MatchString(normalized) {
		return "", ErrInvalidOrderNumber
	}

	return normalized, nil
}

func generateWaybill() (string, error) {
	buffer := make([]byte, waybillLength)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}

	for index := range buffer {
		buffer[index] = waybillCharset[int(buffer[index])%len(waybillCharset)]
	}

	return "WB" + string(buffer), nil
}

func isUniqueViolation(err error) bool {
	pqError, ok := err.(*pq.Error)
	if !ok {
		return false
	}

	return pqError.Code == "23505"
}
