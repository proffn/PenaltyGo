package pgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
	"github.com/proffn/PenaltyGo/internal/models"
)

func (storage *PGstorage) GetPlayer(ctx context.Context, id uint64) (*models.Player, error) {
	query := storage.getQuery(id)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}

	var player models.Player

	err = storage.db.QueryRow(ctx, queryText, args...).Scan(
		&player.ID, &player.Name, &player.GamesPlayed, &player.Goals, &player.BestScore,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrPlayerNotFound
	}

	if err != nil {
		return nil, errors.Wrap(err, "failed to scan row")
	}

	return &player, nil
}

func (storage *PGstorage) getQuery(id uint64) squirrel.Sqlizer {
	q := squirrel.Select(IDColumnName, NameColumnName, GamesPlayedColumnName, GoalsColumnName, BestScoreColumnName).
		From(tableName).
		Where(squirrel.Eq{IDColumnName: id}).
		PlaceholderFormat(squirrel.Dollar)

	return q
}
