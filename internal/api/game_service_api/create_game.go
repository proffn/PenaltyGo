package game_service_api

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/api"
	"github.com/proffn/PenaltyGo/internal/pb/games_api"
)

func (s *GameServiceAPI) CreateGame(ctx context.Context, req *games_api.CreateGameRequest) (*games_api.CreateGameResponse, error) {
	id, err := s.gameService.CreateGame(ctx, req.PlayerId)
	if err != nil {
		return nil, api.ToStatus(err)
	}

	return &games_api.CreateGameResponse{
		Id: id,
	}, nil
}
