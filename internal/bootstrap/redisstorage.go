package bootstrap

import (
	"github.com/proffn/PenaltyGo/config"
	"github.com/proffn/PenaltyGo/internal/storage/redisstorage"
)

func InitRedisStorage(cfg *config.Config) *redisstorage.RedisStorage {
	return redisstorage.NewRedisStorage(cfg.Redis.Addr, cfg.Redis.TTL)
}
