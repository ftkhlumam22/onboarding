package repository

import (
	"database/sql"
	"day-3/repository/driver"
	"day-3/repository/order"
	"day-3/repository/reward"
)

type Repository struct {
	Driver driver.Repository
	Order  order.Repository
	Reward reward.Repository
}

func InitRepository(db *sql.DB) Repository {
	driverRepository := driver.NewRepository(db)
	orderRepository := order.NewRepository(db)
	rewardRepository := reward.NewRepository(db)

	return Repository{
		Driver: driverRepository,
		Order:  orderRepository,
		Reward: rewardRepository,
	}
}
