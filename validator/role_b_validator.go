package validator

import "day-2-factory-design-pattern/model"

type RoleBValidator struct{}

func (RoleBValidator) CanAccess(moduleID int) bool {
	return moduleID == model.ModuleCreateOrder ||
		moduleID == model.ModuleOrderProgress ||
		moduleID == model.ModuleDashboardB
}
