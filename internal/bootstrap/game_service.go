package bootstrap

import (
	"github.com/proffn/PenaltyGo/internal/pb/players_api"
	"github.com/proffn/PenaltyGo/internal/services/gameService"
	"github.com/proffn/PenaltyGo/internal/storage/gamepgstorage"
	"google.golang.org/grpc"
)

func InitGameService(storage *gamepgstorage.PGstorage, conn *grpc.ClientConn) *gameService.GameService {

	playerClient := players_api.NewPlayerServiceClient(conn)

	return gameService.NewGameService(storage, playerClient)
}
