package controller

import (
	"day-3/controller/driver"
	"day-3/controller/order"
	"day-3/controller/reward"
)

type Controller struct {
	Driver driver.Controller
	Order  order.Controller
	Reward reward.Controller
}
