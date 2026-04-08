package reward

import (
	"context"
	"database/sql"
	driverRepository "day-3/repository/driver"
)

type repository struct {
	db *sql.DB
}

type transactionRepository struct {
	tx *sql.Tx
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) ListAvailableBundles(ctx context.Context) ([]Bundle, error) {
	const query = `
		SELECT
			b.id,
			b.name,
			b.price_points,
			b.stock,
			bi.id,
			bi.name,
			bi.category,
			bi.amount,
			bi.stock
		FROM bundles b
		JOIN bundle_items bi ON bi.bundle_id = b.id
		WHERE b.stock > 0
			AND NOT EXISTS (
				SELECT 1
				FROM bundle_items item_check
				WHERE item_check.bundle_id = b.id
					AND item_check.stock <= 0
			)
		ORDER BY b.id, bi.id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bundleIndex := make(map[int64]int)
	bundles := make([]Bundle, 0)

	for rows.Next() {
		var (
			bundleID    int64
			bundleName  string
			pricePoints int64
			bundleStock int64
			item        BundleItem
		)

		if err := rows.Scan(
			&bundleID,
			&bundleName,
			&pricePoints,
			&bundleStock,
			&item.ID,
			&item.Name,
			&item.Category,
			&item.Amount,
			&item.Stock,
		); err != nil {
			return nil, err
		}

		item.BundleID = bundleID
		if idx, exists := bundleIndex[bundleID]; exists {
			bundles[idx].Items = append(bundles[idx].Items, item)
			continue
		}

		bundleIndex[bundleID] = len(bundles)
		bundles = append(bundles, Bundle{
			ID:          bundleID,
			Name:        bundleName,
			PricePoints: pricePoints,
			Stock:       bundleStock,
			Items:       []BundleItem{item},
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bundles, nil
}

func (r *repository) RunInTx(ctx context.Context, handler func(txRepository TxRepository) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := handler(&transactionRepository{tx: tx}); err != nil {
		return err
	}

	return tx.Commit()
}

func (t *transactionRepository) GetDriverForUpdate(ctx context.Context, driverID int64) (driverRepository.Driver, error) {
	const query = `SELECT id, name, points FROM drivers WHERE id = $1 FOR UPDATE`

	var driver driverRepository.Driver
	err := t.tx.QueryRowContext(ctx, query, driverID).Scan(
		&driver.ID,
		&driver.Name,
		&driver.Points,
	)
	if err != nil {
		return driverRepository.Driver{}, err
	}

	return driver, nil
}

func (t *transactionRepository) GetBundleForUpdate(ctx context.Context, bundleID int64) (Bundle, error) {
	const query = `
		SELECT id, name, price_points, stock
		FROM bundles
		WHERE id = $1
		FOR UPDATE
	`

	var bundle Bundle
	err := t.tx.QueryRowContext(ctx, query, bundleID).Scan(
		&bundle.ID,
		&bundle.Name,
		&bundle.PricePoints,
		&bundle.Stock,
	)
	if err != nil {
		return Bundle{}, err
	}

	return bundle, nil
}

func (t *transactionRepository) GetBundleItemsForUpdate(ctx context.Context, bundleID int64) ([]BundleItem, error) {
	const query = `
		SELECT id, bundle_id, name, category, amount, stock
		FROM bundle_items
		WHERE bundle_id = $1
		FOR UPDATE
	`

	rows, err := t.tx.QueryContext(ctx, query, bundleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]BundleItem, 0)
	for rows.Next() {
		var item BundleItem
		if err := rows.Scan(
			&item.ID,
			&item.BundleID,
			&item.Name,
			&item.Category,
			&item.Amount,
			&item.Stock,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (t *transactionRepository) UpdateDriverPoints(ctx context.Context, driverID, points int64) error {
	_, err := t.tx.ExecContext(
		ctx,
		`UPDATE drivers SET points = $1 WHERE id = $2`,
		points,
		driverID,
	)
	return err
}

func (t *transactionRepository) DecreaseBundleStock(ctx context.Context, bundleID int64) error {
	_, err := t.tx.ExecContext(
		ctx,
		`UPDATE bundles SET stock = stock - 1 WHERE id = $1`,
		bundleID,
	)
	return err
}

func (t *transactionRepository) DecreaseBundleItemStock(ctx context.Context, bundleItemID int64) error {
	_, err := t.tx.ExecContext(
		ctx,
		`UPDATE bundle_items SET stock = stock - 1 WHERE id = $1`,
		bundleItemID,
	)
	return err
}

func (t *transactionRepository) InsertInventoryItem(
	ctx context.Context,
	driverID, bundleID int64,
	item BundleItem,
) (driverRepository.InventoryItem, error) {
	const query = `
		INSERT INTO driver_inventory (driver_id, bundle_id, item_name, category, amount, is_used)
		VALUES ($1, $2, $3, $4, $5, FALSE)
		RETURNING id, driver_id, bundle_id, item_name, category, amount, is_used, used_at, created_at
	`

	var inventory driverRepository.InventoryItem
	err := t.tx.QueryRowContext(
		ctx,
		query,
		driverID,
		bundleID,
		item.Name,
		item.Category,
		item.Amount,
	).Scan(
		&inventory.ID,
		&inventory.DriverID,
		&inventory.BundleID,
		&inventory.Name,
		&inventory.Category,
		&inventory.Amount,
		&inventory.IsUsed,
		&inventory.UsedAt,
		&inventory.CreatedAt,
	)
	if err != nil {
		return driverRepository.InventoryItem{}, err
	}

	return inventory, nil
}
