package pgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
	"github.com/proffn/PenaltyGo/internal/models"
)

func (storage *PGstorage) GetLeaderboard(ctx context.Context) ([]*models.Player, error) {
	query := storage.leaderboardQuery()
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}

	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "query error")
	}
	defer rows.Close()

	players := make([]*models.Player, 0)

	for rows.Next() {
		var player models.Player

		err := rows.Scan(
			&player.ID,
			&player.Name,
			&player.GamesPlayed,
			&player.Goals,
			&player.BestScore,
		)

		if err != nil {
			return nil, errors.Wrap(err, "failed to scan row")
		}

		players = append(players, &player)
	}

	return players, rows.Err()
}

func (storage *PGstorage) leaderboardQuery() squirrel.Sqlizer {
	q := squirrel.Select(
		IDColumnName,
		NameColumnName,
		GamesPlayedColumnName,
		GoalsColumnName,
		BestScoreColumnName,
	).
		From(tableName).
		Where(squirrel.Gt{GamesPlayedColumnName: 0}).
		OrderBy("best_score DESC", "goals DESC", "id ASC").
		Limit(10).
		PlaceholderFormat(squirrel.Dollar)

	return q
}
