package gamepgstorage

import (
	"context"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
	"github.com/proffn/PenaltyGo/internal/models"
)

func (storage *PGstorage) GetGame(ctx context.Context, id uint64) (*models.Game, error) {
	query := storage.getQuery(id)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}

	var game models.Game
	err = storage.db.QueryRow(ctx, queryText, args...).Scan(
		&game.ID, &game.PlayerID, &game.Shots, &game.Goals, &game.Status,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrGameNotFound
	}

	if err != nil {
		return nil, errors.Wrap(err, "failed to scan row")
	}

	return &game, nil
}

func (storage *PGstorage) getQuery(id uint64) squirrel.Sqlizer {
	q := squirrel.Select(IDColumnName, PlayerIDColumnName, ShotsColumnName, GoalsColumnName, StatusColumnName).
		From(gameTableName).
		Where(squirrel.Eq{IDColumnName: id}).
		PlaceholderFormat(squirrel.Dollar)

	return q
}
