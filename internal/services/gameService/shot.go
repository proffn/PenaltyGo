package gameService

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/models"
)

func (s *GameService) MakeShot(ctx context.Context, gameID uint64, input models.ShotInput) (*models.Game, *models.Shot, error) {
	shot, err := prepareShot(gameID, input)
	if err != nil {
		return nil, nil, err
	}

	game, err := s.gameStorage.GetGame(ctx, gameID)
	if err != nil {
		return nil, nil, err
	}

	if game.Status == "FINISHED" || game.Shots >= 5 {
		return nil, nil, models.ErrGameConflict
	}

	calculateShot(shot)

	game.Shots++

	if shot.IsGoal {
		game.Goals++
	}

	if game.Shots == 5 {
		game.Status = "FINISHED"
	}

	err = s.gameStorage.SaveShot(ctx, game, shot)
	if err != nil {
		return nil, nil, err
	}

	return game, shot, nil
}
