package driver

import (
	"context"
	"time"
)

const (
	RegisterBonusPoints int64 = 10000
	CategoryVoucher           = "voucher"
	CategoryToken             = "token"
)

type Repository interface {
	RegisterDriver(ctx context.Context, name string, initialPoints int64) (Driver, error)
	GetDriverByID(ctx context.Context, driverID int64) (Driver, error)
	GetInventory(ctx context.Context, driverID int64, category string) ([]InventoryItem, error)
	GetInventoryItem(ctx context.Context, driverID, inventoryID int64) (InventoryItem, error)
	MarkInventoryItemUsed(ctx context.Context, driverID, inventoryID int64) (InventoryItem, error)
	AddDriverPoints(ctx context.Context, driverID, points int64) (Driver, error)
}

type Driver struct {
	ID     int64
	Name   string
	Points int64
}

type InventoryItem struct {
	ID        int64
	DriverID  int64
	BundleID  int64
	Name      string
	Category  string
	Amount    int64
	IsUsed    bool
	UsedAt    *time.Time
	CreatedAt time.Time
}
