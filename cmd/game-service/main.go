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
	gameStorage := bootstrap.InitGamePGStorage(cfg)
	playerClient := bootstrap.InitPlayerClient(cfg)
	defer playerClient.Close()
	gameService := bootstrap.InitGameService(gameStorage, playerClient)
	gameApi := bootstrap.InitGameServiceAPI(gameService)
	gameProducer := bootstrap.InitGameProducer(cfg, gameStorage)
	bootstrap.GameAppRun(gameApi, playerClient, gameProducer)
}
