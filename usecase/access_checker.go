package usecase

import (
	"errors"
	"strconv"
	"strings"

	"day-2-factory-design-pattern/model"
	"day-2-factory-design-pattern/validator"
)

var ErrEmptyModuleInput = errors.New("input module tidak boleh kosong")

type validatorFactory interface {
	Create(role string) (validator.AccessValidator, error)
}

type AccessChecker struct {
	validatorFactory validatorFactory
}

func NewAccessChecker(validatorFactory validatorFactory) *AccessChecker {
	return &AccessChecker{validatorFactory: validatorFactory}
}

func (c *AccessChecker) ParseModules(modulesInput string) ([]int, error) {
	rawModules := strings.Split(strings.TrimSpace(modulesInput), ",")
	if len(rawModules) == 1 && strings.TrimSpace(rawModules[0]) == "" {
		return nil, ErrEmptyModuleInput
	}

	modules := make([]int, 0, len(rawModules))
	for _, rawModule := range rawModules {
		moduleText := strings.TrimSpace(rawModule)
		if moduleText == "" {
			return nil, errors.New("format module tidak valid")
		}

		moduleID, err := strconv.Atoi(moduleText)
		if err != nil {
			return nil, errors.New("module harus berupa angka")
		}

		modules = append(modules, moduleID)
	}

	return modules, nil
}

func (c *AccessChecker) ValidateUserAccess(user model.User, modules []int) (int, bool, error) {
	accessValidator, err := c.validatorFactory.Create(user.Role)
	if err != nil {
		return 0, false, err
	}

	for _, moduleID := range modules {
		if !accessValidator.CanAccess(moduleID) {
			return moduleID, false, nil
		}
	}

	return 0, true, nil
}
