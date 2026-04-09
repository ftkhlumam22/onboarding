package order

import (
	"context"
	"errors"
	"regexp"

	"day-3/helper"
	driverRepository "day-3/repository/driver"
	orderRepository "day-3/repository/order"
)

var (
	ErrInvalidDriverID           = errors.New("driver_id must be greater than 0")
	ErrInvalidOrderNumber        = errors.New("order_number must be alphanumeric and not empty")
	ErrDriverNotFound            = errors.New("driver not found")
	ErrTemporaryOrderNotFound    = errors.New("temporary order not found")
	ErrTemporaryOrderExists      = errors.New("temporary order already exists")
	ErrNoTemporaryOrders         = errors.New("no temporary orders to submit")
	ErrOrderAlreadyExists        = errors.New("order number already exists")
	ErrTemporaryStoreUnavailable = errors.New("temporary order store unavailable")
)

const (
	temporaryOrderStatus = "temporary"
	waybillLength        = 12
)

var orderNumberPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type Module interface {
	CreateTemporaryOrder(ctx context.Context, driverID int64, orderNumber string) (helper.TempOrder, error)
	EditTemporaryOrder(ctx context.Context, driverID int64, currentOrderNumber, newOrderNumber string) (helper.TempOrder, error)
	DeleteTemporaryOrder(ctx context.Context, driverID int64, orderNumber string) error
	SubmitTemporaryOrders(ctx context.Context, driverID int64) ([]orderRepository.Order, error)
}

type module struct {
	driverRepo driverRepository.Repository
	orderRepo  orderRepository.Repository
	tempStore  helper.OrderTempStore
}

func NewModule(
	driverRepo driverRepository.Repository,
	orderRepo orderRepository.Repository,
	tempStore helper.OrderTempStore,
) Module {
	return &module{
		driverRepo: driverRepo,
		orderRepo:  orderRepo,
		tempStore:  tempStore,
	}
}
