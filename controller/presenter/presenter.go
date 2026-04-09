package presenter

import (
	"day-3/dto/response"
	driverRepository "day-3/repository/driver"
)

func InventoryByCategory(
	driverID int64,
	category string,
	items []driverRepository.InventoryItem,
) response.InventoryByCategory {
	result := response.InventoryByCategory{
		DriverID:        driverID,
		ItemsByCategory: make(map[string][]driverRepository.InventoryItem),
	}

	if category == "" {
		result.ItemsByCategory[driverRepository.CategoryVoucher] = []driverRepository.InventoryItem{}
		result.ItemsByCategory[driverRepository.CategoryToken] = []driverRepository.InventoryItem{}
	}

	for _, item := range items {
		result.ItemsByCategory[item.Category] = append(result.ItemsByCategory[item.Category], item)
	}

	if category != "" {
		result.Category = category
		if _, ok := result.ItemsByCategory[category]; !ok {
			result.ItemsByCategory[category] = []driverRepository.InventoryItem{}
		}
	}

	return result
}
