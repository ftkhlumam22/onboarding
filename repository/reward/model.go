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
	DecreaseBundleStock(ctx context.Context, bundleID int64) (bool, error)
	DecreaseBundleItemStock(ctx context.Context, bundleItemID int64) (bool, error)
	InsertInventoryItem(ctx context.Context, driverID, bundleID int64, item BundleItem) (driverRepository.InventoryItem, error)
}

type BundleItem struct {
	ID       int64  `json:"id"`
	BundleID int64  `json:"-"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Amount   int64  `json:"amount"`
	Stock    int64  `json:"stock"`
}

type Bundle struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	PricePoints int64        `json:"price_points"`
	Stock       int64        `json:"stock"`
	Items       []BundleItem `json:"items"`
}

type Purchase struct {
	Driver     driverRepository.Driver          `json:"driver"`
	Bundle     Bundle                           `json:"bundle"`
	AddedItems []driverRepository.InventoryItem `json:"added_items"`
}
