package player_service_api

import (
	"context"
	"github.com/proffn/PenaltyGo/internal/api"
	"github.com/proffn/PenaltyGo/internal/models"
	proto_models "github.com/proffn/PenaltyGo/internal/pb/models"
	"github.com/proffn/PenaltyGo/internal/pb/players_api"
	"log"
)

func (s *PlayerServiceAPI) GetPlayer(ctx context.Context, req *players_api.GetPlayerRequest) (*players_api.GetPlayerResponse, error) {
	if !models.ValidID(req.Id) {
		return nil, api.ToStatus(models.ErrInvalidID)
	}
	log.Printf("Received request with ID: %v", req.Id)

	player, err := s.playerService.GetPlayer(ctx, req.Id)
	if err != nil {
		return nil, api.ToStatus(err)
	}

	return &players_api.GetPlayerResponse{
		Player: mapPlayerInfo(player),
	}, nil
}

func mapPlayerInfo(player *models.Player) *proto_models.PlayerInfoModel {
	return &proto_models.PlayerInfoModel{
		Id:          player.ID,
		Name:        player.Name,
		GamesPlayed: player.GamesPlayed,
		Goals:       player.Goals,
		BestScore:   player.BestScore,
	}
}
