package producer

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"time"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/segmentio/kafka-go"
)

type gameStorage interface {
	GetPendingGame(ctx context.Context) (*models.GameFinished, error)
	MarkGameSent(ctx context.Context, gameID uint64) error
}

type GameProducer struct {
	storage gameStorage
	writer  *kafka.Writer
}

func NewGameProducer(storage gameStorage, broker string, topic string) *GameProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        topic,
		RequiredAcks: kafka.RequireAll,
		BatchTimeout: 10 * time.Millisecond,
	}

	return &GameProducer{
		storage: storage,
		writer:  writer,
	}
}

func (p *GameProducer) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	defer p.writer.Close()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := p.sendGame(ctx)
			if err != nil {
				slog.Error("send game error", "error", err)
			}
		}
	}
}

func (p *GameProducer) sendGame(ctx context.Context) error {
	event, err := p.storage.GetPendingGame(ctx)
	if err != nil {
		return err
	}

	if event == nil {
		return nil
	}

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(strconv.FormatUint(event.GameID, 10)),
		Value: data,
	})

	if err != nil {
		return err
	}

	err = p.storage.MarkGameSent(ctx, event.GameID)
	if err != nil {
		return err
	}

	slog.Info("game sent to Kafka", "game_id", event.GameID)

	return nil
}
