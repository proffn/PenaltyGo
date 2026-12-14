package gamefinishedprocessor

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/models"
)

func (p *GameFinishedProcessor) Handle(ctx context.Context, event *models.GameFinished) error {
	return p.playerService.UpdateStatistics(ctx, event)
}
