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

	driver, err := m.repository.Driver.RegisterDriver(ctx, trimmedName, driverRepository.RegisterBonusPoints)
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

	if _, err := m.repository.Driver.GetDriverByID(ctx, driverID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDriverNotFound
		}
		return nil, err
	}

	items, err := m.repository.Driver.GetInventory(ctx, driverID, normalizedCategory)
	if err != nil {
		return nil, err
	}

	return items, nil
}

func (m *module) UseInventoryItem(ctx context.Context, driverID, inventoryID int64) (driverRepository.InventoryItem, error) {
	if driverID <= 0 {
		return driverRepository.InventoryItem{}, ErrInvalidDriverID
	}
	if inventoryID <= 0 {
		return driverRepository.InventoryItem{}, ErrInvalidItemID
	}

	if _, err := m.repository.Driver.GetDriverByID(ctx, driverID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return driverRepository.InventoryItem{}, ErrDriverNotFound
		}
		return driverRepository.InventoryItem{}, err
	}

	item, err := m.repository.Driver.GetInventoryItem(ctx, driverID, inventoryID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return driverRepository.InventoryItem{}, ErrInventoryNotFound
		}
		return driverRepository.InventoryItem{}, err
	}
	if item.IsUsed {
		return driverRepository.InventoryItem{}, ErrItemAlreadyUsed
	}

	updatedItem, err := m.repository.Driver.MarkInventoryItemUsed(ctx, driverID, inventoryID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return driverRepository.InventoryItem{}, ErrItemAlreadyUsed
		}
		return driverRepository.InventoryItem{}, err
	}

	return updatedItem, nil
}

func (m *module) InjectDriverPoints(ctx context.Context, driverID, points int64) (driverRepository.Driver, error) {
	if driverID <= 0 {
		return driverRepository.Driver{}, ErrInvalidDriverID
	}
	if points <= 0 {
		return driverRepository.Driver{}, ErrInvalidPoints
	}

	driver, err := m.repository.Driver.AddDriverPoints(ctx, driverID, points)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return driverRepository.Driver{}, ErrDriverNotFound
		}
		return driverRepository.Driver{}, err
	}

	return driver, nil
}
