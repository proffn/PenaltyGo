package playerService

import (
	"context"
	"github.com/proffn/PenaltyGo/internal/models"
)

func (s *PlayerService) GetPlayer(ctx context.Context, id uint64) (*models.Player, error) {
	return s.playerStorage.GetPlayer(ctx, id)
}
