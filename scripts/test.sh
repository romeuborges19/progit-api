#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

cid=$(docker run -d --rm -e POSTGRES_PASSWORD=test -e POSTGRES_DB=progit_test -p 127.0.0.1::5432 postgres:18)
trap 'docker stop "$cid" >/dev/null' EXIT

for _ in $(seq 1 30); do
  docker exec "$cid" pg_isready -h 127.0.0.1 -U postgres -d progit_test -q && break
  sleep 1
done
docker exec "$cid" pg_isready -h 127.0.0.1 -U postgres -d progit_test

port=$(docker port "$cid" 5432/tcp | head -1 | cut -d: -f2)
export TEST_DATABASE_URL="postgres://postgres:test@127.0.0.1:${port}/progit_test?sslmode=disable"
go test ./... "$@"
