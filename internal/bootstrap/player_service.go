package bootstrap

import (
	"github.com/proffn/PenaltyGo/config"
	"github.com/proffn/PenaltyGo/internal/services/playerService"
	"github.com/proffn/PenaltyGo/internal/storage/pgstorage"
	"github.com/proffn/PenaltyGo/internal/storage/redisstorage"
)

func InitPlayerService(storage *pgstorage.PGstorage, cache *redisstorage.RedisStorage, cfg *config.Config) *playerService.PlayerService {

	return playerService.NewPlayerService(storage, cache, cfg.PlayerServiceSettings.MinNameLen, cfg.PlayerServiceSettings.MaxNameLen)
}
