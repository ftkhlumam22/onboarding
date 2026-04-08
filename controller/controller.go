package controller

import (
	"day-3/controller/driver"
	"day-3/controller/reward"
)

type Controller struct {
	Driver driver.Controller
	Reward reward.Controller
}
