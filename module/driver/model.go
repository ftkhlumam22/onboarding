package driver

import (
	"context"
	"day-3/helper"
	driverRepository "day-3/repository/driver"
	"errors"
)

var (
	ErrInvalidName       = errors.New("name is required")
	ErrInvalidDriverID   = errors.New("driver_id must be greater than 0")
	ErrInvalidItemID     = errors.New("inventory_id must be greater than 0")
	ErrInvalidCategory   = errors.New("category must be voucher or token")
	ErrInvalidPoints     = errors.New("points must be greater than 0")
	ErrDriverNotFound    = errors.New("driver not found")
	ErrInventoryNotFound = errors.New("inventory item not found")
	ErrItemAlreadyUsed   = errors.New("inventory item already used")
)

const RegisterBonusPoints int64 = 10000

type Module interface {
	RegisterDriver(ctx context.Context, name string) (driverRepository.Driver, error)
	GetInventory(ctx context.Context, driverID int64, category string) ([]driverRepository.InventoryItem, error)
	UseInventoryItem(ctx context.Context, driverID, inventoryID int64) (driverRepository.InventoryItem, error)
	InjectDriverPoints(ctx context.Context, driverID, points int64) (driverRepository.Driver, error)
}

type module struct {
	repository driverRepository.Repository
	cache      helper.InventoryCache
}

func NewModule(repo driverRepository.Repository, cache helper.InventoryCache) Module {
	if cache == nil {
		cache = helper.NewNoopInventoryCache()
	}

	return &module{
		repository: repo,
		cache:      cache,
	}
}
