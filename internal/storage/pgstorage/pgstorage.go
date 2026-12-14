package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type PGstorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connString string) (*PGstorage, error) {

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}
	storage := &PGstorage{
		db: db,
	}
	err = storage.initTables()
	if err != nil {
		db.Close()
		return nil, err
	}

	return storage, nil
}

func (s *PGstorage) initTables() error {
	sql := fmt.Sprintf(`
    CREATE TABLE IF NOT EXISTS %v (
        %v SERIAL PRIMARY KEY,
        %v VARCHAR(100) NOT NULL,
        %v INT NOT NULL DEFAULT 0,
        %v INT NOT NULL DEFAULT 0,
        %v INT NOT NULL DEFAULT 0
    );

    CREATE TABLE IF NOT EXISTS processed_games (
        game_id INT PRIMARY KEY,
        player_id INT NOT NULL REFERENCES players(id),
        goals INT NOT NULL CHECK (goals BETWEEN 0 AND 5)
    );`, tableName, IDColumnName, NameColumnName, GamesPlayedColumnName, GoalsColumnName, BestScoreColumnName)
	_, err := s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "init tables")
	}
	return nil
}
