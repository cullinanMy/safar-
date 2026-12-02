#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
PROJECT_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/../.." && pwd)
ENV_FILE="${1:-}"

if [[ -n "$ENV_FILE" ]]; then
  if [[ ! -f "$ENV_FILE" ]]; then
    echo "env file not found: $ENV_FILE" >&2
    exit 1
  fi

  set -a
  # shellcheck disable=SC1090
  . "$ENV_FILE"
  set +a
fi

: "${DATABASE_DSN:?DATABASE_DSN is required}"

ATLAS_IMAGE="${ATLAS_IMAGE:-arigaio/atlas:latest}"
ATLAS_ENV="${ATLAS_ENV:-local}"

if [[ -n "${MIGRATION_NETWORK:-}" ]]; then
  migration_service="atlas-migrate-$(date +%s)-$$"
  migration_node="${MIGRATION_NODE_NAME:-$(docker info --format '{{.Name}}')}"
  migration_attempts="${MIGRATION_ATTEMPTS:-120}"
  migration_sleep_seconds="${MIGRATION_SLEEP_SECONDS:-2}"
  last_state=""

  cleanup() {
    docker service rm "$migration_service" >/dev/null 2>&1 || true
  }
  trap cleanup EXIT

  docker service create \
    --detach=true \
    --name "$migration_service" \
    --restart-condition none \
    --network "$MIGRATION_NETWORK" \
    --constraint "node.hostname==$migration_node" \
    --mount "type=bind,source=$PROJECT_ROOT,target=/work" \
    --workdir /work \
    "$ATLAS_IMAGE" \
    migrate apply --env "$ATLAS_ENV" --url "$DATABASE_DSN" >/dev/null

  echo "migration service created: $migration_service on $migration_node via $MIGRATION_NETWORK"

  for _ in $(seq 1 "$migration_attempts"); do
    state=$(docker service ps "$migration_service" --no-trunc --format '{{.CurrentState}}' | head -n 1)
    if [[ "$state" != "$last_state" ]]; then
      echo "migration state: ${state:-unknown}"
      last_state="$state"
    fi
    case "$state" in
      Complete*)
        docker service logs "$migration_service" || true
        exit 0
        ;;
      Failed*|Rejected*|Shutdown*)
        docker service logs "$migration_service" || true
        docker service ps "$migration_service" --no-trunc
        exit 1
        ;;
    esac
    sleep "$migration_sleep_seconds"
  done

  docker service logs "$migration_service" || true
  docker service ps "$migration_service" --no-trunc
  echo "migration service did not complete before timeout" >&2
  exit 1
fi

docker run --rm \
  -v "$PROJECT_ROOT:/work" \
  -w /work \
  "$ATLAS_IMAGE" \
  migrate apply --env "$ATLAS_ENV" --url "$DATABASE_DSN"
