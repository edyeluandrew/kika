#!/usr/bin/env sh
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
API_DIR="$ROOT_DIR/services/api"
DATABASE_URL="${DATABASE_URL:-postgres://kika:kika@localhost:5433/kika?sslmode=disable}"

if ! command -v migrate >/dev/null 2>&1; then
  echo "golang-migrate is required: https://github.com/golang-migrate/migrate"
  exit 1
fi

migrate -path "$API_DIR/db/migrations" -database "$DATABASE_URL" "$@"
