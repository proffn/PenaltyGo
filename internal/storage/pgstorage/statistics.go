package pgstorage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/proffn/PenaltyGo/internal/models"
)

func (storage *PGstorage) UpdateStatistics(ctx context.Context, event *models.GameFinished) error {
	query := `
        WITH new_game AS (
            INSERT INTO processed_games (game_id, player_id, goals)
            VALUES ($1, $2, $3)
            ON CONFLICT (game_id) DO NOTHING
            RETURNING player_id, goals
        )
        UPDATE players
        SET games_played = players.games_played + 1,
            goals = players.goals + new_game.goals,
            best_score = GREATEST(players.best_score, new_game.goals)
        FROM new_game
        WHERE players.id = new_game.player_id
    `

	_, err := storage.db.Exec(ctx, query, event.GameID, event.PlayerID, event.Goals)

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23503" &&
		pgErr.ConstraintName == "processed_games_player_id_fkey" {
		return models.ErrPlayerNotFound
	}

	return err
}
