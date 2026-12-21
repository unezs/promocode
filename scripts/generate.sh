#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."

promo=promo-service/internal/pb
activation=activation-service/internal/pb
mkdir -p "$promo/swagger" "$activation/swagger"

protoc -I api \
  --go_out="$promo" --go_opt=paths=source_relative \
  --go-grpc_out="$promo" --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out="$promo" --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out="$promo/swagger" \
  api/promo_api/promo.proto

protoc -I api \
  --go_out="$activation" --go_opt=paths=source_relative \
  --go-grpc_out="$activation" --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out="$activation" --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out="$activation/swagger" \
  api/activation_api/activation.proto

protoc -I api --go_out="$activation" --go_opt=paths=source_relative api/models/activation_model.proto

# Клиент Promo в модуле Activation, без импорта чужого internal.
protoc -I api \
  --go_out="$activation" --go_opt=paths=source_relative \
  --go-grpc_out="$activation" --go-grpc_opt=paths=source_relative \
  api/promo_api/promo.proto
