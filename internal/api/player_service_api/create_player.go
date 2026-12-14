package player_service_api

import (
	"context"
	"github.com/proffn/PenaltyGo/internal/api"
	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/pb/players_api"
)

func (s *PlayerServiceAPI) CreatePlayer(ctx context.Context, req *players_api.CreatePlayerRequest) (*players_api.CreatePlayerResponse, error) {
	player := &models.Player{
		Name: req.Name,
	}

	id, err := s.playerService.CreatePlayer(ctx, player)
	if err != nil {
		return nil, api.ToStatus(err)
	}

	return &players_api.CreatePlayerResponse{
		Id: id,
	}, nil
}
