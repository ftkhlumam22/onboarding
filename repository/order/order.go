package order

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

func (r *repository) CreateOrders(ctx context.Context, orders []Order) ([]Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	const query = `
		INSERT INTO orders (order_number, driver_id, driver_name, status, waybill)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	createdOrders := make([]Order, 0, len(orders))
	for _, order := range orders {
		createdOrder := order
		if err := tx.QueryRowContext(
			ctx,
			query,
			order.OrderNumber,
			order.DriverID,
			order.DriverName,
			order.Status,
			order.Waybill,
		).Scan(&createdOrder.ID, &createdOrder.CreatedAt); err != nil {
			return nil, err
		}
		createdOrders = append(createdOrders, createdOrder)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return createdOrders, nil
}
