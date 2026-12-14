package gamepgstorage

import (
	"context"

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
	sql := `
	CREATE TABLE IF NOT EXISTS games (
		id SERIAL PRIMARY KEY,
		player_id INT NOT NULL,
		shots INT NOT NULL DEFAULT 0 CHECK (shots BETWEEN 0 AND 5),
		goals INT NOT NULL DEFAULT 0 CHECK (goals BETWEEN 0 AND shots),
		status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE'
	);

	CREATE TABLE IF NOT EXISTS shots (
		id SERIAL PRIMARY KEY,
		game_id INT NOT NULL REFERENCES games(id),
		direction VARCHAR(10) NOT NULL,
		keeper_direction VARCHAR(10) NOT NULL,
		is_goal BOOLEAN NOT NULL
	);
	ALTER TABLE shots
	ADD COLUMN IF NOT EXISTS target_x INT,
	ADD COLUMN IF NOT EXISTS target_y INT,
	ADD COLUMN IF NOT EXISTS power INT,
	ADD COLUMN IF NOT EXISTS actual_x DOUBLE PRECISION,
	ADD COLUMN IF NOT EXISTS actual_y DOUBLE PRECISION,
	ADD COLUMN IF NOT EXISTS keeper_zone INT,
	ADD COLUMN IF NOT EXISTS result VARCHAR(10);

	ALTER TABLE games
	ADD COLUMN IF NOT EXISTS result_sent BOOLEAN NOT NULL DEFAULT FALSE;`

	_, err := s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "init tables")
	}

	return nil
}
