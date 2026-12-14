package bootstrap

import (
	server "github.com/proffn/PenaltyGo/internal/api/game_service_api"
	"github.com/proffn/PenaltyGo/internal/services/gameService"
)

func InitGameServiceAPI(gameService *gameService.GameService) *server.GameServiceAPI {
	return server.NewGameServiceAPI(gameService)
}
