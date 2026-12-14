package gameService

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/models"
)

func (s *GameService) GetGame(ctx context.Context, id uint64) (*models.Game, error) {
	return s.gameStorage.GetGame(ctx, id)
}
