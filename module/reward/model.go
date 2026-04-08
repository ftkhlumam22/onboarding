package reward

import (
	"context"
	"day-3/repository"
	rewardRepository "day-3/repository/reward"
	"errors"
)

var (
	ErrInvalidDriverID    = errors.New("driver_id must be greater than 0")
	ErrInvalidBundleID    = errors.New("bundle_id must be greater than 0")
	ErrDriverNotFound     = errors.New("driver not found")
	ErrBundleNotFound     = errors.New("bundle not found")
	ErrInsufficientPoints = errors.New("insufficient points")
	ErrOutOfStock         = errors.New("bundle or item out of stock")
)

type Module interface {
	ListAvailableBundles(ctx context.Context) ([]rewardRepository.Bundle, error)
	BuyBundle(ctx context.Context, driverID, bundleID int64) (rewardRepository.Purchase, error)
}

type module struct {
	repository repository.Repository
}

func NewModule(repo repository.Repository) Module {
	return &module{repository: repo}
}
