package gamepgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
	"github.com/proffn/PenaltyGo/internal/models"
)

func (storage *PGstorage) SaveShot(ctx context.Context, game *models.Game, shot *models.Shot) error {
	tx, err := storage.db.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "begin transaction")
	}
	defer tx.Rollback(ctx)

	queryText, args, err := storage.updateGameQuery(game).ToSql()
	if err != nil {
		return errors.Wrap(err, "generate update query")
	}

	result, err := tx.Exec(ctx, queryText, args...)
	if err != nil {
		return errors.Wrap(err, "update game")
	}

	if result.RowsAffected() == 0 {
		return models.ErrGameConflict
	}

	queryText, args, err = storage.shotQuery(shot).ToSql()
	if err != nil {
		return errors.Wrap(err, "generate shot query")
	}

	err = tx.QueryRow(ctx, queryText, args...).Scan(&shot.ID)
	if err != nil {
		return errors.Wrap(err, "save shot")
	}

	return tx.Commit(ctx)
}

func (storage *PGstorage) updateGameQuery(game *models.Game) squirrel.Sqlizer {
	q := squirrel.Update(gameTableName).
		Set(ShotsColumnName, game.Shots).
		Set(GoalsColumnName, game.Goals).
		Set(StatusColumnName, game.Status).
		Where(squirrel.Eq{
			IDColumnName:     game.ID,
			ShotsColumnName:  game.Shots - 1,
			StatusColumnName: "ACTIVE",
		}).
		PlaceholderFormat(squirrel.Dollar)

	return q
}

func (storage *PGstorage) shotQuery(shot *models.Shot) squirrel.Sqlizer {
	q := squirrel.Insert(shotTableName).
		Columns(
			GameIDColumnName, DirectionColumnName, KeeperDirectionColumnName, IsGoalColumnName,
			TargetXColumnName, TargetYColumnName, PowerColumnName,
			ActualXColumnName, ActualYColumnName, KeeperZoneColumnName, ResultColumnName,
		).
		Values(
			shot.GameID, shot.Direction, shot.KeeperDirection, shot.IsGoal,
			shot.TargetX, shot.TargetY, shot.Power,
			shot.ActualX, shot.ActualY, shot.KeeperZone, shot.Result,
		).
		Suffix("RETURNING " + IDColumnName).
		PlaceholderFormat(squirrel.Dollar)

	return q
}
