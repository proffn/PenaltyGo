package gamefinishedconsumer

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/models"
)

type gameFinishedProcessor interface {
	Handle(ctx context.Context, event *models.GameFinished) error
}

type GameFinishedConsumer struct {
	gameFinishedProcessor gameFinishedProcessor
	kafkaBroker           []string
	topicName             string
}

func NewGameFinishedConsumer(processor gameFinishedProcessor, kafkaBroker []string, topicName string) *GameFinishedConsumer {
	return &GameFinishedConsumer{
		gameFinishedProcessor: processor,
		kafkaBroker:           kafkaBroker,
		topicName:             topicName,
	}
}
