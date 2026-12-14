package playerService

import (
	"context"
	"github.com/proffn/PenaltyGo/internal/models"
)

func (s *PlayerService) CreatePlayer(ctx context.Context, player *models.Player) (uint64, error) {

	if err := s.validateInfo(player); err != nil {
		return 0, err
	}
	return s.playerStorage.CreatePlayer(ctx, player)
}
