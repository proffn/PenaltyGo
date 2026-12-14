package player_service_api

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/pb/players_api"
)

type playerService interface {
	GetPlayer(ctx context.Context, id uint64) (*models.Player, error)
	CreatePlayer(ctx context.Context, player *models.Player) (uint64, error)
	GetLeaderboard(ctx context.Context) ([]*models.Player, error)
}

type PlayerServiceAPI struct {
	players_api.UnimplementedPlayerServiceServer
	playerService playerService
}

func NewPlayerServiceAPI(playerService playerService) *PlayerServiceAPI {
	return &PlayerServiceAPI{
		playerService: playerService,
	}
}
