package gameService

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/pb/players_api"
)

func (s *GameService) CreateGame(ctx context.Context, playerID uint64) (uint64, error) {
	if !models.ValidID(playerID) {
		return 0, models.ErrInvalidID
	}

	_, err := s.playerClient.GetPlayer(ctx, &players_api.GetPlayerRequest{
		Id: playerID,
	})
	if err != nil {
		return 0, err
	}

	return s.gameStorage.CreateGame(ctx, playerID)
}
