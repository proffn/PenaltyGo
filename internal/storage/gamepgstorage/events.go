package gamepgstorage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/proffn/PenaltyGo/internal/models"
)

func (storage *PGstorage) GetPendingGame(ctx context.Context) (*models.GameFinished, error) {
	query := `
		SELECT id, player_id, goals
		FROM games
		WHERE status = 'FINISHED' AND result_sent = FALSE
		ORDER BY id
		LIMIT 1
	`

	var event models.GameFinished

	err := storage.db.QueryRow(ctx, query).Scan(
		&event.GameID, &event.PlayerID, &event.Goals,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	event.Type = "game.finished"

	return &event, nil
}

func (storage *PGstorage) MarkGameSent(ctx context.Context, gameID uint64) error {
	query := `
		UPDATE games
		SET result_sent = TRUE
		WHERE id = $1
	`

	_, err := storage.db.Exec(ctx, query, gameID)

	return err
}
