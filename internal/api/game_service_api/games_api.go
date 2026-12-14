package game_service_api

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/pb/games_api"
)

type gameService interface {
	CreateGame(ctx context.Context, playerID uint64) (uint64, error)
	GetGame(ctx context.Context, id uint64) (*models.Game, error)
	MakeShot(ctx context.Context, gameID uint64, input models.ShotInput) (*models.Game, *models.Shot, error)
}

type GameServiceAPI struct {
	games_api.UnimplementedGameServiceServer
	gameService gameService
}

func NewGameServiceAPI(gameService gameService) *GameServiceAPI {
	return &GameServiceAPI{
		gameService: gameService,
	}
}
