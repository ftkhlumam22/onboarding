package driver

import (
	"context"
	"database/sql"
	driverRepository "day-3/repository/driver"
	"errors"
	"strings"
)

func (m *module) RegisterDriver(ctx context.Context, name string) (driverRepository.Driver, error) {
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return driverRepository.Driver{}, ErrInvalidName
	}

	driver, err := m.repository.RegisterDriver(ctx, trimmedName, RegisterBonusPoints)
	if err != nil {
		return driverRepository.Driver{}, err
	}

	return driver, nil
}

func (m *module) GetInventory(ctx context.Context, driverID int64, category string) ([]driverRepository.InventoryItem, error) {
	if driverID <= 0 {
		return nil, ErrInvalidDriverID
	}

	normalizedCategory := strings.ToLower(strings.TrimSpace(category))
	if normalizedCategory != "" &&
		normalizedCategory != driverRepository.CategoryVoucher &&
		normalizedCategory != driverRepository.CategoryToken {
		return nil, ErrInvalidCategory
	}

	if cachedItems, hit, err := m.cache.Get(ctx, driverID, normalizedCategory); err == nil && hit {
		return cachedItems, nil
	}

	items, err := m.repository.GetInventory(ctx, driverID, normalizedCategory)
	if err != nil {
		return nil, err
	}

	if len(items) > 0 {
		_ = m.cache.Set(ctx, driverID, normalizedCategory, items)
		return items, nil
	}

	exists, err := m.repository.ExistsDriver(ctx, driverID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrDriverNotFound
	}

	_ = m.cache.Set(ctx, driverID, normalizedCategory, items)

	return items, nil
}

func (m *module) UseInventoryItem(ctx context.Context, driverID, inventoryID int64) (driverRepository.InventoryItem, error) {
	if driverID <= 0 {
		return driverRepository.InventoryItem{}, ErrInvalidDriverID
	}
	if inventoryID <= 0 {
		return driverRepository.InventoryItem{}, ErrInvalidItemID
	}

	item, err := m.repository.GetInventoryItem(ctx, driverID, inventoryID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			exists, existsErr := m.repository.ExistsDriver(ctx, driverID)
			if existsErr != nil {
				return driverRepository.InventoryItem{}, existsErr
			}
			if !exists {
				return driverRepository.InventoryItem{}, ErrDriverNotFound
			}
			return driverRepository.InventoryItem{}, ErrInventoryNotFound
		}
		return driverRepository.InventoryItem{}, err
	}
	if item.IsUsed {
		return driverRepository.InventoryItem{}, ErrItemAlreadyUsed
	}

	updatedItem, err := m.repository.MarkInventoryItemUsed(ctx, driverID, inventoryID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return driverRepository.InventoryItem{}, ErrItemAlreadyUsed
		}
		return driverRepository.InventoryItem{}, err
	}

	_ = m.cache.Invalidate(ctx, driverID)

	return updatedItem, nil
}

func (m *module) InjectDriverPoints(ctx context.Context, driverID, points int64) (driverRepository.Driver, error) {
	if driverID <= 0 {
		return driverRepository.Driver{}, ErrInvalidDriverID
	}
	if points <= 0 {
		return driverRepository.Driver{}, ErrInvalidPoints
	}

	driver, err := m.repository.AddDriverPoints(ctx, driverID, points)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return driverRepository.Driver{}, ErrDriverNotFound
		}
		return driverRepository.Driver{}, err
	}

	return driver, nil
}
