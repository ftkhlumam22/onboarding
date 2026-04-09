package reward

import (
	"context"
	"database/sql"
	driverRepository "day-3/repository/driver"
	"encoding/json"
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
		WITH available_bundles AS (
			SELECT
				b.id,
				b.name,
				b.price_points,
				b.stock
			FROM bundles b
			JOIN bundle_items bi ON bi.bundle_id = b.id
			GROUP BY b.id, b.name, b.price_points, b.stock
			HAVING b.stock > 0 AND MIN(bi.stock) > 0
		)
		SELECT
			ab.id,
			ab.name,
			ab.price_points,
			ab.stock,
			COALESCE(
				json_agg(
						json_build_object(
							'id', bi.id,
							'name', bi.name,
							'category', bi.category,
							'amount', bi.amount,
						'stock', bi.stock
					)
					ORDER BY bi.id
				),
				'[]'::json
			) AS items
		FROM available_bundles ab
		JOIN bundle_items bi ON bi.bundle_id = ab.id
		GROUP BY ab.id, ab.name, ab.price_points, ab.stock
		ORDER BY ab.id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bundles := make([]Bundle, 0)

	for rows.Next() {
		var bundle Bundle
		var itemsRaw []byte

		if err := rows.Scan(
			&bundle.ID,
			&bundle.Name,
			&bundle.PricePoints,
			&bundle.Stock,
			&itemsRaw,
		); err != nil {
			return nil, err
		}

		if err := json.Unmarshal(itemsRaw, &bundle.Items); err != nil {
			return nil, err
		}

		bundles = append(bundles, bundle)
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

func (t *transactionRepository) DecreaseBundleStock(ctx context.Context, bundleID int64) (bool, error) {
	result, err := t.tx.ExecContext(
		ctx,
		`UPDATE bundles SET stock = stock - 1 WHERE id = $1 AND stock > 0`,
		bundleID,
	)
	if err != nil {
		return false, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return affected == 1, nil
}

func (t *transactionRepository) DecreaseBundleItemStock(ctx context.Context, bundleItemID int64) (bool, error) {
	result, err := t.tx.ExecContext(
		ctx,
		`UPDATE bundle_items SET stock = stock - 1 WHERE id = $1 AND stock > 0`,
		bundleItemID,
	)
	if err != nil {
		return false, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return affected == 1, nil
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
