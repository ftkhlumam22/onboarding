package helper

import (
	"context"
	driverRepository "day-3/repository/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const defaultInventoryCacheTTL = 5 * time.Minute

type InventoryCache interface {
	Get(ctx context.Context, driverID int64, category string) ([]driverRepository.InventoryItem, bool, error)
	Set(ctx context.Context, driverID int64, category string, items []driverRepository.InventoryItem) error
	Invalidate(ctx context.Context, driverID int64) error
}

type noopInventoryCache struct{}

func NewNoopInventoryCache() InventoryCache {
	return noopInventoryCache{}
}

func (noopInventoryCache) Get(_ context.Context, _ int64, _ string) ([]driverRepository.InventoryItem, bool, error) {
	return nil, false, nil
}

func (noopInventoryCache) Set(_ context.Context, _ int64, _ string, _ []driverRepository.InventoryItem) error {
	return nil
}

func (noopInventoryCache) Invalidate(_ context.Context, _ int64) error {
	return nil
}

type redisInventoryCache struct {
	client redis.Cmdable
	ttl    time.Duration
}

func NewRedisInventoryCache(client redis.Cmdable, ttl time.Duration) InventoryCache {
	if client == nil {
		return NewNoopInventoryCache()
	}
	if ttl <= 0 {
		ttl = defaultInventoryCacheTTL
	}

	return &redisInventoryCache{
		client: client,
		ttl:    ttl,
	}
}

func (c *redisInventoryCache) Get(ctx context.Context, driverID int64, category string) ([]driverRepository.InventoryItem, bool, error) {
	key := inventoryCacheKey(driverID, category)
	value, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var items []driverRepository.InventoryItem
	if err := json.Unmarshal([]byte(value), &items); err != nil {
		return nil, false, err
	}

	return items, true, nil
}

func (c *redisInventoryCache) Set(
	ctx context.Context,
	driverID int64,
	category string,
	items []driverRepository.InventoryItem,
) error {
	key := inventoryCacheKey(driverID, category)
	payload, err := json.Marshal(items)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, payload, c.ttl).Err()
}

func (c *redisInventoryCache) Invalidate(ctx context.Context, driverID int64) error {
	keys := []string{
		inventoryCacheKey(driverID, ""),
		inventoryCacheKey(driverID, driverRepository.CategoryVoucher),
		inventoryCacheKey(driverID, driverRepository.CategoryToken),
	}

	return c.client.Del(ctx, keys...).Err()
}

func inventoryCacheKey(driverID int64, category string) string {
	cacheCategory := NormalizeLower(category)
	if cacheCategory == "" {
		cacheCategory = "all"
	}

	return fmt.Sprintf("inventory:driver:%d:%s", driverID, cacheCategory)
}
