package helper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/redis/go-redis/v9"
)

var ErrTempStoreUnavailable = errors.New("temporary order store unavailable")

type TempOrder struct {
	OrderNumber string `json:"order_number"`
	DriverName  string `json:"driver_name"`
	Status      string `json:"status"`
}

type OrderTempStore interface {
	Save(ctx context.Context, driverID int64, order TempOrder) error
	Get(ctx context.Context, driverID int64, orderNumber string) (TempOrder, bool, error)
	Delete(ctx context.Context, driverID int64, orderNumber string) (bool, error)
	GetAll(ctx context.Context, driverID int64) ([]TempOrder, error)
	Clear(ctx context.Context, driverID int64) error
}

type redisOrderTempStore struct {
	client redis.Cmdable
}

type unavailableOrderTempStore struct{}

func NewRedisOrderTempStore(client redis.Cmdable) OrderTempStore {
	if client == nil {
		return unavailableOrderTempStore{}
	}

	return &redisOrderTempStore{client: client}
}

func (unavailableOrderTempStore) Save(context.Context, int64, TempOrder) error {
	return ErrTempStoreUnavailable
}

func (unavailableOrderTempStore) Get(context.Context, int64, string) (TempOrder, bool, error) {
	return TempOrder{}, false, ErrTempStoreUnavailable
}

func (unavailableOrderTempStore) Delete(context.Context, int64, string) (bool, error) {
	return false, ErrTempStoreUnavailable
}

func (unavailableOrderTempStore) GetAll(context.Context, int64) ([]TempOrder, error) {
	return nil, ErrTempStoreUnavailable
}

func (unavailableOrderTempStore) Clear(context.Context, int64) error {
	return ErrTempStoreUnavailable
}

func (s *redisOrderTempStore) Save(ctx context.Context, driverID int64, order TempOrder) error {
	payload, err := json.Marshal(order)
	if err != nil {
		return err
	}

	return s.client.HSet(ctx, tempOrderRedisKey(driverID), order.OrderNumber, payload).Err()
}

func (s *redisOrderTempStore) Get(ctx context.Context, driverID int64, orderNumber string) (TempOrder, bool, error) {
	value, err := s.client.HGet(ctx, tempOrderRedisKey(driverID), orderNumber).Result()
	if err == redis.Nil {
		return TempOrder{}, false, nil
	}
	if err != nil {
		return TempOrder{}, false, err
	}

	var order TempOrder
	if err := json.Unmarshal([]byte(value), &order); err != nil {
		return TempOrder{}, false, err
	}

	return order, true, nil
}

func (s *redisOrderTempStore) Delete(ctx context.Context, driverID int64, orderNumber string) (bool, error) {
	affected, err := s.client.HDel(ctx, tempOrderRedisKey(driverID), orderNumber).Result()
	if err != nil {
		return false, err
	}

	return affected == 1, nil
}

func (s *redisOrderTempStore) GetAll(ctx context.Context, driverID int64) ([]TempOrder, error) {
	values, err := s.client.HVals(ctx, tempOrderRedisKey(driverID)).Result()
	if err != nil {
		return nil, err
	}

	orders := make([]TempOrder, 0, len(values))
	for _, value := range values {
		var order TempOrder
		if err := json.Unmarshal([]byte(value), &order); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}

	sort.Slice(orders, func(i, j int) bool {
		return orders[i].OrderNumber < orders[j].OrderNumber
	})

	return orders, nil
}

func (s *redisOrderTempStore) Clear(ctx context.Context, driverID int64) error {
	return s.client.Del(ctx, tempOrderRedisKey(driverID)).Err()
}

func tempOrderRedisKey(driverID int64) string {
	return fmt.Sprintf("orders:temp:driver:%d", driverID)
}
