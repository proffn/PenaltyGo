package bootstrap

import (
	"fmt"

	"github.com/proffn/PenaltyGo/config"
	gamefinishedconsumer "github.com/proffn/PenaltyGo/internal/consumer/game_finished_consumer"
	gamefinishedprocessor "github.com/proffn/PenaltyGo/internal/services/processors/game_finished_processor"
)

func InitGameFinishedConsumer(cfg *config.Config, processor *gamefinishedprocessor.GameFinishedProcessor) *gamefinishedconsumer.GameFinishedConsumer {
	kafkaBrokers := []string{
		fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port),
	}

	return gamefinishedconsumer.NewGameFinishedConsumer(processor, kafkaBrokers, cfg.Kafka.GameEventsTopicName)
}
