package response

import driverRepository "day-3/repository/driver"

type Driver = driverRepository.Driver
type InventoryItem = driverRepository.InventoryItem

type InventoryByCategory struct {
	DriverID        int64                                       `json:"driver_id"`
	Category        string                                      `json:"category,omitempty"`
	ItemsByCategory map[string][]driverRepository.InventoryItem `json:"items_by_category"`
}
