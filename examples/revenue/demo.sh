#!/usr/bin/env bash
# Run a local provider or exercise it against an isolated, disposable database.
set -euo pipefail
cd "$(dirname "$0")"
if [[ $# -gt 1 || (${1:-} != "" && ${1:-} != --test) ]]; then
  echo "usage: ./demo.sh [--test]" >&2
  exit 2
fi
reader=$(openssl rand -hex 24)
POSTGRES_PASSWORD=$(openssl rand -hex 32)
export POSTGRES_PASSWORD
cid=$(docker run -d --rm -e POSTGRES_PASSWORD -p 127.0.0.1::5432 postgres:16-alpine)
trap 'docker rm -f "$cid" >/dev/null' EXIT
unset POSTGRES_PASSWORD
for i in {1..60}; do
  if docker exec "$cid" pg_isready -qh 127.0.0.1 -U postgres; then break; fi
  sleep 0.5
done
docker exec "$cid" pg_isready -qh 127.0.0.1 -U postgres
READER_PASSWORD="$reader" docker exec -i -e READER_PASSWORD "$cid" psql -X -v ON_ERROR_STOP=1 -U postgres < seed.sql
port=$(docker port "$cid" 5432/tcp | cut -d: -f2)
export REVENUE_DATABASE_URL="postgres://revenue_reader:$reader@127.0.0.1:$port/postgres?sslmode=disable&connect_timeout=3"
if [[ ${1:-} == --test ]]; then
  REVENUE_TEST_DATABASE_URL="$REVENUE_DATABASE_URL" go test -count=1 -race -v -run '^TestPostgres$' ./...
else
  export REVENUE_LISTEN=127.0.0.1:8080
  echo 'Serving http://127.0.0.1:8080/revenue until Ctrl+C'
  go run .
fi
