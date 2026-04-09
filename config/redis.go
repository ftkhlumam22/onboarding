package config

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	defaultRedisAddr = "127.0.0.1:6379"
	defaultRedisDB   = 1
	defaultRedisPass = "semarang*1"
)

func NewRedisConnection() *redis.Client {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = defaultRedisAddr
	}

	db := defaultRedisDB
	if rawDB := os.Getenv("REDIS_DB"); rawDB != "" {
		parsed, err := strconv.Atoi(rawDB)
		if err != nil {
			log.Printf("invalid REDIS_DB value %q, fallback to %d", rawDB, defaultRedisDB)
		} else {
			db = parsed
		}
	}

	password := os.Getenv("REDIS_PASSWORD")
	if password == "" {
		password = defaultRedisPass
	}

	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		PoolSize:     20,
		MinIdleConns: 5,
	})

	pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		log.Printf("redis unavailable (%v), running without cache", err)
		_ = client.Close()
		return nil
	}

	return client
}
