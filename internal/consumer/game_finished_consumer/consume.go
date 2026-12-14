package gamefinishedconsumer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *GameFinishedConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.kafkaBroker,
		GroupID:           "PlayerService_group",
		Topic:             c.topicName,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
		StartOffset:       kafka.FirstOffset,
	})

	defer r.Close()

	for {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}

			slog.Error("consumer error", "error", err)
			time.Sleep(time.Second)
			continue
		}

		var event models.GameFinished

		err = json.Unmarshal(msg.Value, &event)

		if err != nil || event.Type != "game.finished" ||
			!models.ValidID(event.GameID) ||
			!models.ValidID(event.PlayerID) ||
			event.Goals > 5 {

			slog.Error("invalid game event", "offset", msg.Offset)
		} else {
			for {
				err = c.gameFinishedProcessor.Handle(ctx, &event)

				if err == nil {
					slog.Info("game processed", "game_id", event.GameID)
					break
				}

				if ctx.Err() != nil {
					return
				}

				if errors.Is(err, models.ErrPlayerNotFound) ||
					errors.Is(err, models.ErrInvalidID) {

					slog.Error("game event rejected",
						"game_id", event.GameID,
						"player_id", event.PlayerID,
						"error", err,
					)

					break
				}

				slog.Error("handle game error", "error", err)
				time.Sleep(2 * time.Second)
			}
		}

		err = r.CommitMessages(ctx, msg)
		if err != nil {
			slog.Error("commit message error", "error", err)
		}
	}
}
