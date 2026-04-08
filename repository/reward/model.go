package reward

import (
	"context"
	driverRepository "day-3/repository/driver"
)

const (
	CategoryVoucher = "voucher"
	CategoryToken   = "token"
)

type Repository interface {
	ListAvailableBundles(ctx context.Context) ([]Bundle, error)
	RunInTx(ctx context.Context, handler func(txRepository TxRepository) error) error
}

type TxRepository interface {
	GetDriverForUpdate(ctx context.Context, driverID int64) (driverRepository.Driver, error)
	GetBundleForUpdate(ctx context.Context, bundleID int64) (Bundle, error)
	GetBundleItemsForUpdate(ctx context.Context, bundleID int64) ([]BundleItem, error)
	UpdateDriverPoints(ctx context.Context, driverID, points int64) error
	DecreaseBundleStock(ctx context.Context, bundleID int64) error
	DecreaseBundleItemStock(ctx context.Context, bundleItemID int64) error
	InsertInventoryItem(ctx context.Context, driverID, bundleID int64, item BundleItem) (driverRepository.InventoryItem, error)
}

type BundleItem struct {
	ID       int64
	BundleID int64
	Name     string
	Category string
	Amount   int64
	Stock    int64
}

type Bundle struct {
	ID          int64
	Name        string
	PricePoints int64
	Stock       int64
	Items       []BundleItem
}

type Purchase struct {
	Driver     driverRepository.Driver
	Bundle     Bundle
	AddedItems []driverRepository.InventoryItem
}
