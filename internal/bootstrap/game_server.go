package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	server "github.com/proffn/PenaltyGo/internal/api/game_service_api"
	"github.com/proffn/PenaltyGo/internal/pb/games_api"
	"github.com/proffn/PenaltyGo/internal/pb/players_api"
	"github.com/proffn/PenaltyGo/internal/producer"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
)

func GameAppRun(api *server.GameServiceAPI, conn *grpc.ClientConn, gameProducer *producer.GameProducer) {
	go gameProducer.Run(context.Background())

	if err := runGatewayServer(api, conn); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %v", err))
	}
}

func runGatewayServer(api *server.GameServiceAPI, conn *grpc.ClientConn) error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
		panic(fmt.Errorf("swagger file not found: %s", swaggerPath))
	}

	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})

	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()

	err := players_api.RegisterPlayerServiceHandler(ctx, mux, conn)
	if err != nil {
		return err
	}

	err = games_api.RegisterGameServiceHandlerServer(ctx, mux, api)
	if err != nil {
		return err
	}

	r.Mount("/", mux)

	slog.Info("gRPC-Gateway server listening on :8080")
	return http.ListenAndServe(":8080", r)
}
