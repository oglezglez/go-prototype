#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SRC_DIR="$ROOT_DIR/src"
PROTO_IMPORT_PATH="$SRC_DIR/api/proto"
PROTO_FILE="repository/v1/repository.proto"
PORT="${PORT:-19091}"
HOST="${HOST:-127.0.0.1}"
ADDR="${HOST}:${PORT}"
LOG_FILE="$(mktemp)"
PID=""

cleanup() {
  if [[ -n "$PID" ]] && kill -0 "$PID" >/dev/null 2>&1; then
    kill "$PID" >/dev/null 2>&1 || true
    wait "$PID" >/dev/null 2>&1 || true
  fi
  rm -f "$LOG_FILE"
}
trap cleanup EXIT

if ! command -v grpcurl >/dev/null 2>&1; then
  echo "grpcurl no está instalado. Instálalo con: brew install grpcurl" >&2
  exit 1
fi

# Levanta solo el adaptador gRPC en un puerto de validación.
(
  cd "$SRC_DIR"
  APP_INBOUND_ADAPTERS=grpc APP_GRPC_PORT="$PORT" go run ./cmd >"$LOG_FILE" 2>&1
) &
PID="$!"

for _ in {1..40}; do
  if grpcurl -plaintext "$ADDR" list >/dev/null 2>&1; then
    break
  fi

  if ! kill -0 "$PID" >/dev/null 2>&1; then
    echo "El servidor gRPC terminó antes de estar listo." >&2
    echo "---- logs ----" >&2
    cat "$LOG_FILE" >&2
    exit 1
  fi

  sleep 0.25
done

echo "Servicios registrados en $ADDR:"
grpcurl -plaintext "$ADDR" list

echo
echo "Respuesta de repository.v1.RepositoryService/ListItems:"
grpcurl -plaintext \
  -import-path "$PROTO_IMPORT_PATH" \
  -proto "$PROTO_FILE" \
  -d '{}' \
  "$ADDR" \
  repository.v1.RepositoryService/ListItems

echo
echo "Validacion OK"

