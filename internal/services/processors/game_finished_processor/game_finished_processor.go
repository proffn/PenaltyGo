package gamefinishedprocessor

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/models"
)

type playerService interface {
	UpdateStatistics(ctx context.Context, event *models.GameFinished) error
}

type GameFinishedProcessor struct {
	playerService playerService
}

func NewGameFinishedProcessor(playerService playerService) *GameFinishedProcessor {
	return &GameFinishedProcessor{
		playerService: playerService,
	}
}
