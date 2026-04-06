package validator

type AccessValidator interface {
	CanAccess(moduleID int) bool
}
