package validator

import "day-2-factory-design-pattern/model"

type RoleAValidator struct{}

func (RoleAValidator) CanAccess(moduleID int) bool {
	return moduleID == model.ModuleCreateOrder ||
		moduleID == model.ModuleOrderProgress ||
		moduleID == model.ModuleDashboardA
}
