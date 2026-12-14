package redisstorage

import (
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisStorage(addr string, ttl int) *RedisStorage {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		DialTimeout:  time.Second,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
		MaxRetries:   -1,
	})

	return &RedisStorage{
		client: client,
		ttl:    time.Duration(ttl) * time.Second,
	}
}
