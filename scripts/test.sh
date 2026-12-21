#!/usr/bin/env bash
# Roda todos os testes com Postgres e Redis descartáveis (Docker).
# Uso: scripts/test.sh [argumentos extras do go test]
#   scripts/test.sh -run TestFeed ./routes/
#   scripts/test.sh -coverpkg=./... -coverprofile=cover.out ./...
set -euo pipefail
cd "$(dirname "$0")/.."

suffix="$$"
pg="hauz-test-pg-$suffix"
redis="hauz-test-redis-$suffix"
trap 'docker rm -f "$pg" "$redis" >/dev/null 2>&1 || true' EXIT

docker run -d --name "$pg" -e POSTGRES_PASSWORD=test -e POSTGRES_DB=hauz_test \
  --tmpfs /var/lib/postgresql/data -p 127.0.0.1::5432 "${TEST_PG_IMAGE:-pgvector/pgvector:pg16}" \
  -c fsync=off -c synchronous_commit=off -c full_page_writes=off >/dev/null
docker run -d --name "$redis" -p 127.0.0.1::6379 "${TEST_REDIS_IMAGE:-redis:8-alpine}" >/dev/null

# Espera a conexão TCP: durante a inicialização o Postgres só atende no socket local.
for _ in $(seq 1 60); do
  docker exec "$pg" pg_isready -q -h 127.0.0.1 -U postgres && break
  sleep 0.5
done

export TEST_DATABASE_URL="postgres://postgres:test@$(docker port "$pg" 5432/tcp)/hauz_test?sslmode=disable"
export TEST_REDIS_URL="redis://$(docker port "$redis" 6379/tcp)"

args=("$@")
[[ " $* " == *"./"* ]] || args+=(./...)
go test -count=1 "${args[@]}"
