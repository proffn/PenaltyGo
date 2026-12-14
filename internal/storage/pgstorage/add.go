package pgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
	"github.com/proffn/PenaltyGo/internal/models"
)

func (storage *PGstorage) CreatePlayer(ctx context.Context, player *models.Player) (uint64, error) {
	query := storage.createQuery(player)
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

func (storage *PGstorage) createQuery(player *models.Player) squirrel.Sqlizer {
	q := squirrel.Insert(tableName).Columns(NameColumnName).
		Values(player.Name).
		Suffix("RETURNING " + IDColumnName).
		PlaceholderFormat(squirrel.Dollar)
	return q
}
