package bootstrap

import (
	"fmt"

	"github.com/proffn/PenaltyGo/config"
	"github.com/proffn/PenaltyGo/internal/producer"
	"github.com/proffn/PenaltyGo/internal/storage/gamepgstorage"
)

func InitGameProducer(cfg *config.Config, storage *gamepgstorage.PGstorage) *producer.GameProducer {
	broker := fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)

	return producer.NewGameProducer(storage, broker, cfg.Kafka.GameEventsTopicName)
}
