package bootstrap

import (
	"log"

	"github.com/proffn/PenaltyGo/config"
	"github.com/proffn/PenaltyGo/internal/storage/gamepgstorage"
)

func InitGamePGStorage(cfg *config.Config) *gamepgstorage.PGstorage {
	connectionString := postgresDSN(cfg.Database, cfg.Database.GamesDBName)

	storage, err := gamepgstorage.NewPGStorage(connectionString)
	if err != nil {
		log.Panicf("ошибка инициализации БД, %v", err)
	}

	return storage
}
