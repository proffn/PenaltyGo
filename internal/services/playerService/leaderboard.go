package playerService

import (
	"context"
	"log/slog"

	"github.com/proffn/PenaltyGo/internal/models"
)

func (s *PlayerService) GetLeaderboard(ctx context.Context) ([]*models.Player, error) {
	s.leaderboardMu.Lock()
	defer s.leaderboardMu.Unlock()

	if s.cache != nil {
		players, err := s.cache.GetLeaderboard(ctx)

		if err != nil {
			slog.Error("redis get error", "error", err)
		}

		if err == nil && players != nil {
			slog.Info("leaderboard from Redis")
			return players, nil
		}
	}

	players, err := s.playerStorage.GetLeaderboard(ctx)
	if err != nil {
		return nil, err
	}

	slog.Info("leaderboard from PostgreSQL")

	if s.cache != nil {
		err = s.cache.SetLeaderboard(ctx, players)
		if err != nil {
			slog.Error("redis set error", "error", err)
		}
	}

	return players, nil
}
