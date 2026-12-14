package gamepgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

func (storage *PGstorage) CreateGame(ctx context.Context, playerID uint64) (uint64, error) {
	query := storage.createQuery(playerID)
	queryText, args, err := query.ToSql()
	if err != nil {
		return 0, errors.Wrap(err, "generate query error")
	}

	var id uint64
	err = storage.db.QueryRow(ctx, queryText, args...).Scan(&id)
	if err != nil {
		return 0, errors.Wrap(err, "exec query")
	}

	return id, nil
}

func (storage *PGstorage) createQuery(playerID uint64) squirrel.Sqlizer {
	q := squirrel.Insert(gameTableName).Columns(PlayerIDColumnName).
		Values(playerID).
		Suffix("RETURNING " + IDColumnName).
		PlaceholderFormat(squirrel.Dollar)

	return q
}
