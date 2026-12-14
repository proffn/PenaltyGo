package gameService

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/pb/players_api"
)

type GameStorage interface {
	CreateGame(ctx context.Context, playerID uint64) (uint64, error)
	GetGame(ctx context.Context, id uint64) (*models.Game, error)
	SaveShot(ctx context.Context, game *models.Game, shot *models.Shot) error
}

type GameService struct {
	gameStorage  GameStorage
	playerClient players_api.PlayerServiceClient
}

func NewGameService(gameStorage GameStorage, playerClient players_api.PlayerServiceClient) *GameService {
	return &GameService{
		gameStorage:  gameStorage,
		playerClient: playerClient,
	}
}
