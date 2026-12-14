package main

import (
	"fmt"
	"os"

	"github.com/proffn/PenaltyGo/config"
	"github.com/proffn/PenaltyGo/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	playersStorage := bootstrap.InitPGStorage(cfg)
	redisStorage := bootstrap.InitRedisStorage(cfg)
	playerService := bootstrap.InitPlayerService(playersStorage, redisStorage, cfg)
	gameProcessor := bootstrap.InitGameFinishedProcessor(playerService)
	gameConsumer := bootstrap.InitGameFinishedConsumer(cfg, gameProcessor)
	playersApi := bootstrap.InitPlayerServiceAPI(playerService)
	bootstrap.AppRun(*playersApi, gameConsumer)
}
