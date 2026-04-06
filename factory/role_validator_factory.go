package factory

import (
	"errors"
	"strings"

	"day-2-factory-design-pattern/validator"
)

var ErrUnsupportedRole = errors.New("role tidak dikenali")

type RoleValidatorFactory struct {
	roleA validator.AccessValidator
	roleB validator.AccessValidator
}

func NewRoleValidatorFactory() *RoleValidatorFactory {
	return &RoleValidatorFactory{
		roleA: validator.RoleAValidator{},
		roleB: validator.RoleBValidator{},
	}
}

func (f *RoleValidatorFactory) Create(role string) (validator.AccessValidator, error) {
	switch normalizeRole(role) {
	case "A":
		return f.roleA, nil
	case "B":
		return f.roleB, nil
	default:
		return nil, ErrUnsupportedRole
	}
}

func normalizeRole(role string) string {
	normalized := strings.ToUpper(strings.TrimSpace(role))
	normalized = strings.ReplaceAll(normalized, "_", "")
	normalized = strings.ReplaceAll(normalized, " ", "")
	return strings.TrimPrefix(normalized, "ROLE")
}
