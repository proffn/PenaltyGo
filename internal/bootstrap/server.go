package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	server "github.com/proffn/PenaltyGo/internal/api/player_service_api"
	gamefinishedconsumer "github.com/proffn/PenaltyGo/internal/consumer/game_finished_consumer"
	"github.com/proffn/PenaltyGo/internal/pb/players_api"
	"google.golang.org/grpc"
)

func AppRun(api server.PlayerServiceAPI, gameConsumer *gamefinishedconsumer.GameFinishedConsumer) {
	go gameConsumer.Consume(context.Background())

	if err := runGRPCServer(api); err != nil {
		panic(fmt.Errorf("failed to run gRPC server: %v", err))
	}
}

func runGRPCServer(api server.PlayerServiceAPI) error {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	players_api.RegisterPlayerServiceServer(s, &api)

	slog.Info("gRPC server listening on :50051")
	return s.Serve(lis)
}
