package order

import (
	"context"
	"time"
)

const StatusSubmitted = "submitted"

type Repository interface {
	CreateOrders(ctx context.Context, orders []Order) ([]Order, error)
}

type Order struct {
	ID          int64     `json:"id"`
	OrderNumber string    `json:"order_number"`
	DriverID    int64     `json:"-"`
	DriverName  string    `json:"driver_name"`
	Status      string    `json:"status"`
	Waybill     string    `json:"waybill"`
	CreatedAt   time.Time `json:"created_at"`
}
