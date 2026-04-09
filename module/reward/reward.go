package reward

import (
	"context"
	"database/sql"
	driverRepository "day-3/repository/driver"
	rewardRepository "day-3/repository/reward"
	"errors"
)

func (m *module) ListAvailableBundles(ctx context.Context) ([]rewardRepository.Bundle, error) {
	bundles, err := m.repository.ListAvailableBundles(ctx)
	if err != nil {
		return nil, err
	}

	return bundles, nil
}

func (m *module) BuyBundle(ctx context.Context, driverID, bundleID int64) (rewardRepository.Purchase, error) {
	if driverID <= 0 {
		return rewardRepository.Purchase{}, ErrInvalidDriverID
	}
	if bundleID <= 0 {
		return rewardRepository.Purchase{}, ErrInvalidBundleID
	}

	purchase := rewardRepository.Purchase{}
	err := m.repository.RunInTx(ctx, func(tx rewardRepository.TxRepository) error {
		driver, err := tx.GetDriverForUpdate(ctx, driverID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrDriverNotFound
			}
			return err
		}

		bundle, err := tx.GetBundleForUpdate(ctx, bundleID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrBundleNotFound
			}
			return err
		}

		items, err := tx.GetBundleItemsForUpdate(ctx, bundleID)
		if err != nil {
			return err
		}

		if bundle.Stock <= 0 || len(items) == 0 {
			return ErrOutOfStock
		}

		if driver.Points < bundle.PricePoints {
			return ErrInsufficientPoints
		}

		driver.Points -= bundle.PricePoints
		if err := tx.UpdateDriverPoints(ctx, driverID, driver.Points); err != nil {
			return err
		}

		decreasedBundle, err := tx.DecreaseBundleStock(ctx, bundleID)
		if err != nil {
			return err
		}
		if !decreasedBundle {
			return ErrOutOfStock
		}
		bundle.Stock -= 1

		addedItems := make([]driverRepository.InventoryItem, 0, len(items))
		for _, item := range items {
			decreasedItem, err := tx.DecreaseBundleItemStock(ctx, item.ID)
			if err != nil {
				return err
			}
			if !decreasedItem {
				return ErrOutOfStock
			}

			inventoryItem, err := tx.InsertInventoryItem(ctx, driverID, bundleID, item)
			if err != nil {
				return err
			}
			addedItems = append(addedItems, inventoryItem)
		}

		purchase = rewardRepository.Purchase{
			Driver:     driver,
			Bundle:     bundle,
			AddedItems: addedItems,
		}

		return nil
	})
	if err != nil {
		return rewardRepository.Purchase{}, err
	}

	_ = m.cache.Invalidate(ctx, driverID)

	return purchase, nil
}
