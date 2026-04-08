package module

import (
	"day-3/module/driver"
	"day-3/module/reward"
)

type Module struct {
	Driver driver.Module
	Reward reward.Module
}
