package bootstrap

import (
	server "github.com/proffn/PenaltyGo/internal/api/player_service_api"
	"github.com/proffn/PenaltyGo/internal/services/playerService"
)

func InitPlayerServiceAPI(playerService *playerService.PlayerService) *server.PlayerServiceAPI {
	return server.NewPlayerServiceAPI(playerService)
}
