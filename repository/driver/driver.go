package driver

import (
	"context"
	"database/sql"
)

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) RegisterDriver(ctx context.Context, name string, initialPoints int64) (Driver, error) {
	const query = `
		INSERT INTO drivers (name, points)
		VALUES ($1, $2)
		RETURNING id, name, points
	`

	var driver Driver
	err := r.db.QueryRowContext(ctx, query, name, initialPoints).Scan(
		&driver.ID,
		&driver.Name,
		&driver.Points,
	)
	if err != nil {
		return Driver{}, err
	}

	return driver, nil
}

func (r *repository) GetDriverByID(ctx context.Context, driverID int64) (Driver, error) {
	const query = `
		SELECT id, name, points
		FROM drivers
		WHERE id = $1
	`

	var driver Driver
	err := r.db.QueryRowContext(ctx, query, driverID).Scan(
		&driver.ID,
		&driver.Name,
		&driver.Points,
	)
	if err != nil {
		return Driver{}, err
	}

	return driver, nil
}

func (r *repository) ExistsDriver(ctx context.Context, driverID int64) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM drivers WHERE id = $1)`

	var exists bool
	if err := r.db.QueryRowContext(ctx, query, driverID).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

func (r *repository) GetInventory(ctx context.Context, driverID int64, category string) ([]InventoryItem, error) {
	query := `
		SELECT id, driver_id, bundle_id, item_name, category, amount, is_used, used_at, created_at
		FROM driver_inventory
		WHERE driver_id = $1 AND is_used = FALSE
	`
	args := []interface{}{driverID}
	if category != "" {
		query += " AND category = $2"
		args = append(args, category)
	}
	query += " ORDER BY id"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]InventoryItem, 0)
	for rows.Next() {
		item, err := scanInventoryRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *repository) GetInventoryItem(ctx context.Context, driverID, inventoryID int64) (InventoryItem, error) {
	const query = `
		SELECT id, driver_id, bundle_id, item_name, category, amount, is_used, used_at, created_at
		FROM driver_inventory
		WHERE id = $1 AND driver_id = $2
	`

	return scanInventoryRow(r.db.QueryRowContext(ctx, query, inventoryID, driverID))
}

func (r *repository) MarkInventoryItemUsed(ctx context.Context, driverID, inventoryID int64) (InventoryItem, error) {
	const query = `
		UPDATE driver_inventory
		SET is_used = TRUE, used_at = NOW()
		WHERE id = $1 AND driver_id = $2 AND is_used = FALSE
		RETURNING id, driver_id, bundle_id, item_name, category, amount, is_used, used_at, created_at
	`

	return scanInventoryRow(r.db.QueryRowContext(ctx, query, inventoryID, driverID))
}

func (r *repository) AddDriverPoints(ctx context.Context, driverID, points int64) (Driver, error) {
	const query = `
		UPDATE drivers
		SET points = points + $1
		WHERE id = $2
		RETURNING id, name, points
	`

	var driver Driver
	err := r.db.QueryRowContext(ctx, query, points, driverID).Scan(
		&driver.ID,
		&driver.Name,
		&driver.Points,
	)
	if err != nil {
		return Driver{}, err
	}

	return driver, nil
}

func scanInventoryRow(scanner interface {
	Scan(dest ...interface{}) error
}) (InventoryItem, error) {
	var item InventoryItem
	err := scanner.Scan(
		&item.ID,
		&item.DriverID,
		&item.BundleID,
		&item.Name,
		&item.Category,
		&item.Amount,
		&item.IsUsed,
		&item.UsedAt,
		&item.CreatedAt,
	)
	if err != nil {
		return InventoryItem{}, err
	}

	return item, nil
}
