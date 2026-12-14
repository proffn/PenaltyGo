package bootstrap

import (
	"log"

	"github.com/proffn/PenaltyGo/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitPlayerClient(cfg *config.Config) *grpc.ClientConn {

	conn, err := grpc.NewClient(
		cfg.GameServiceSettings.PlayerAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		log.Panic(err)
	}

	return conn
}
