package redisstorage

import (
	"context"
	"encoding/json"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/redis/go-redis/v9"
)

const leaderboardKey = "leaderboard"

func (storage *RedisStorage) GetLeaderboard(ctx context.Context) ([]*models.Player, error) {
	data, err := storage.client.Get(ctx, leaderboardKey).Bytes()

	if err == redis.Nil {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	var players []*models.Player

	err = json.Unmarshal(data, &players)
	if err != nil {
		return nil, err
	}

	return players, nil
}

func (storage *RedisStorage) SetLeaderboard(ctx context.Context, players []*models.Player) error {
	data, err := json.Marshal(players)
	if err != nil {
		return err
	}

	return storage.client.Set(ctx, leaderboardKey, data, storage.ttl).Err()
}

func (storage *RedisStorage) DeleteLeaderboard(ctx context.Context) error {
	return storage.client.Del(ctx, leaderboardKey).Err()
}
