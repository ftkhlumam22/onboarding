package driver

import (
	"context"
	"time"
)

const (
	CategoryVoucher = "voucher"
	CategoryToken   = "token"
)

type Repository interface {
	RegisterDriver(ctx context.Context, name string, initialPoints int64) (Driver, error)
	GetDriverByID(ctx context.Context, driverID int64) (Driver, error)
	ExistsDriver(ctx context.Context, driverID int64) (bool, error)
	GetInventory(ctx context.Context, driverID int64, category string) ([]InventoryItem, error)
	GetInventoryItem(ctx context.Context, driverID, inventoryID int64) (InventoryItem, error)
	MarkInventoryItemUsed(ctx context.Context, driverID, inventoryID int64) (InventoryItem, error)
	AddDriverPoints(ctx context.Context, driverID, points int64) (Driver, error)
}

type Driver struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Points int64  `json:"points"`
}

type InventoryItem struct {
	ID        int64      `json:"id"`
	DriverID  int64      `json:"-"`
	BundleID  int64      `json:"bundle_id"`
	Name      string     `json:"name"`
	Category  string     `json:"category"`
	Amount    int64      `json:"amount"`
	IsUsed    bool       `json:"is_used"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	CreatedAt time.Time  `json:"-"`
}
