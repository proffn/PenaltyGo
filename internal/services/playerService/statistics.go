package playerService

import (
	"context"
	"errors"
	"log/slog"

	"github.com/proffn/PenaltyGo/internal/models"
)

func (s *PlayerService) UpdateStatistics(ctx context.Context, event *models.GameFinished) error {
	if event == nil {
		return errors.New("результат игры отсутствует")
	}

	if !models.ValidID(event.GameID) || !models.ValidID(event.PlayerID) {
		return models.ErrInvalidID
	}

	if event.Goals > 5 {
		return errors.New("некорректное количество голов")
	}

	s.leaderboardMu.Lock()
	defer s.leaderboardMu.Unlock()

	err := s.playerStorage.UpdateStatistics(ctx, event)
	if err != nil {
		return err
	}

	if s.cache != nil {
		err = s.cache.DeleteLeaderboard(ctx)
		if err != nil {
			slog.Error("redis delete error", "error", err)
		}
	}

	return nil
}
