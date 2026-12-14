package bootstrap

import (
	"fmt"
	"log"

	"github.com/proffn/PenaltyGo/config"
	"github.com/proffn/PenaltyGo/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGstorage {
	connectionString := postgresDSN(cfg.Database, cfg.Database.DBName)

	storage, err := pgstorage.NewPGStorage(connectionString)
	if err != nil {
		log.Panicf("ошибка инициализации БД, %v", err)
	}

	return storage
}

func postgresDSN(db config.DatabaseConfig, name string) string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		db.Username,
		db.Password,
		db.Host,
		db.Port,
		name,
		db.SSLMode,
	)
}
