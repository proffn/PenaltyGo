package player_service_api

import (
	"context"
	"github.com/proffn/PenaltyGo/internal/api"
	proto_models "github.com/proffn/PenaltyGo/internal/pb/models"
	"github.com/proffn/PenaltyGo/internal/pb/players_api"
)

func (s *PlayerServiceAPI) GetLeaderboard(ctx context.Context, req *players_api.GetLeaderboardRequest) (*players_api.GetLeaderboardResponse, error) {
	players, err := s.playerService.GetLeaderboard(ctx)
	if err != nil {
		return nil, api.ToStatus(err)
	}

	result := make([]*proto_models.PlayerInfoModel, 0)

	for _, player := range players {
		result = append(result, mapPlayerInfo(player))
	}

	return &players_api.GetLeaderboardResponse{
		Players: result,
	}, nil
}
