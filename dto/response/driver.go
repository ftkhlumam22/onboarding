package response

import "time"

type Driver struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Points int64  `json:"points"`
}

type InventoryItem struct {
	ID       int64      `json:"id"`
	BundleID int64      `json:"bundle_id"`
	Name     string     `json:"name"`
	Category string     `json:"category"`
	Amount   int64      `json:"amount"`
	IsUsed   bool       `json:"is_used"`
	UsedAt   *time.Time `json:"used_at,omitempty"`
}

type InventoryByCategory struct {
	DriverID        int64                      `json:"driver_id"`
	Category        string                     `json:"category,omitempty"`
	ItemsByCategory map[string][]InventoryItem `json:"items_by_category"`
}
