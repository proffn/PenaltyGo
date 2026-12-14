package game_service_api

import (
	"context"
	"github.com/proffn/PenaltyGo/internal/api"
	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/pb/games_api"
	proto_models "github.com/proffn/PenaltyGo/internal/pb/models"
)

func (s *GameServiceAPI) GetGame(ctx context.Context, req *games_api.GetGameRequest) (*games_api.GetGameResponse, error) {
	if !models.ValidID(req.Id) {
		return nil, api.ToStatus(models.ErrInvalidID)
	}
	game, err := s.gameService.GetGame(ctx, req.Id)
	if err != nil {
		return nil, api.ToStatus(err)
	}

	return &games_api.GetGameResponse{
		Game: mapGameInfo(game),
	}, nil
}

func mapGameInfo(game *models.Game) *proto_models.GameInfoModel {
	return &proto_models.GameInfoModel{
		Id:       game.ID,
		PlayerId: game.PlayerID,
		Shots:    game.Shots,
		Goals:    game.Goals,
		Status:   game.Status,
	}
}
