package bootstrap

import (
	"github.com/proffn/PenaltyGo/internal/services/playerService"
	gamefinishedprocessor "github.com/proffn/PenaltyGo/internal/services/processors/game_finished_processor"
)

func InitGameFinishedProcessor(playerService *playerService.PlayerService) *gamefinishedprocessor.GameFinishedProcessor {
	return gamefinishedprocessor.NewGameFinishedProcessor(playerService)
}
