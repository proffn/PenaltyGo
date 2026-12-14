#!/usr/bin/env bash

set -eu

cd "$(dirname "$0")/.."

mkdir -p internal/pb/swagger

includes=(-I ./api)

if [[ -d ../protobuf-include ]]; then
  includes+=(-I ../protobuf-include)
fi

services=(
  ./api/players_api/players.proto
  ./api/games_api/games.proto
)

protoc "${includes[@]}" \
  --go_out=./internal/pb \
  --go_opt=paths=source_relative \
  --go-grpc_out=./internal/pb \
  --go-grpc_opt=paths=source_relative \
  "${services[@]}" \
  ./api/models/player_model.proto \
  ./api/models/game_model.proto

protoc "${includes[@]}" \
  --grpc-gateway_out=./internal/pb \
  --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out=./internal/pb/swagger \
  --openapiv2_opt=allow_merge=true,merge_file_name=penaltygo \
  "${services[@]}"