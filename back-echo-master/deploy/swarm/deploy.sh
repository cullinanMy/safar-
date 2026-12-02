#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
STACK_FILE="${STACK_FILE:-$SCRIPT_DIR/stack.yml}"
ENV_FILE="${1:-}"

if [[ -z "$ENV_FILE" ]]; then
  echo "usage: $0 <env-file>" >&2
  exit 1
fi

if [[ ! -f "$ENV_FILE" ]]; then
  echo "env file not found: $ENV_FILE" >&2
  exit 1
fi

if [[ ! -f "$STACK_FILE" ]]; then
  echo "stack file not found: $STACK_FILE" >&2
  exit 1
fi

set -a
# shellcheck disable=SC1090
. "$ENV_FILE"
set +a

STACK_ENV_FILE=$(mktemp "${TMPDIR:-/tmp}/stack-env.XXXXXX")
export STACK_ENV_FILE
trap 'rm -f "$STACK_ENV_FILE"' EXIT

write_env() {
  local key="$1"
  local value="${!key-}"
  if [[ -z "$value" && "$#" -gt 1 ]]; then
    value="$2"
  fi
  printf '%s=%s\n' "$key" "$value" >> "$STACK_ENV_FILE"
}

write_env APP_ENV production
write_env APP_VERSION dev
write_env HTTP_PORT 8080
write_env HTTP_CORS_ORIGINS http://localhost:3000
write_env HTTP_RATE_LIMIT_GLOBAL_ENABLED false
write_env HTTP_RATE_LIMIT_GLOBAL_REQUESTS 60
write_env HTTP_RATE_LIMIT_GLOBAL_WINDOW_SEC 60
write_env HTTP_RATE_LIMIT_AUTH_LOGIN_ENABLED true
write_env HTTP_RATE_LIMIT_AUTH_LOGIN_REQUESTS 5
write_env HTTP_RATE_LIMIT_AUTH_LOGIN_WINDOW_SEC 60
write_env HTTP_RATE_LIMIT_AUTH_REFRESH_ENABLED true
write_env HTTP_RATE_LIMIT_AUTH_REFRESH_REQUESTS 10
write_env HTTP_RATE_LIMIT_AUTH_REFRESH_WINDOW_SEC 60
write_env DATABASE_DSN
write_env AUTH_SIGNING_KEY
write_env AUTH_ISSUER ai-native-template
write_env AUTH_ACCESS_TOKEN_TTL_MINUTES 30
write_env AUTH_REFRESH_TOKEN_TTL_HOURS 720
write_env LOG_LEVEL info
write_env TELEGRAM_ENABLED false
write_env TELEGRAM_BOT_TOKEN
write_env TELEGRAM_POLL_TIMEOUT_SEC 30
write_env GEMINI_ENABLED false
write_env GEMINI_API_KEY
write_env GEMINI_MODEL gemini-2.0-flash
write_env GEMINI_ENDPOINT
write_env GEMINI_TIMEOUT_SEC 30
write_env OBS_TRACING_ENABLED false
write_env OTEL_EXPORTER_OTLP_ENDPOINT
write_env OTEL_EXPORTER_OTLP_INSECURE true
write_env OBS_TRACING_STDOUT false
write_env REDIS_ADDRESS
write_env REDIS_USERNAME
write_env REDIS_PASSWORD
write_env REDIS_DB 0
write_env MINIO_ENDPOINT
write_env MINIO_ACCESS_KEY_ID
write_env MINIO_SECRET_ACCESS_KEY
write_env MINIO_USE_SSL false
write_env MINIO_BUCKET app-assets
write_env MEILI_HOST
write_env MEILI_API_KEY

: "${STACK_NAME:?STACK_NAME is required}"
: "${IMAGE_REPOSITORY:?IMAGE_REPOSITORY is required}"
: "${IMAGE_TAG:?IMAGE_TAG is required}"

if [[ -n "${REGISTRY:-}" && -n "${REGISTRY_USERNAME:-}" && -n "${REGISTRY_PASSWORD:-}" ]]; then
  printf '%s' "$REGISTRY_PASSWORD" | docker login "$REGISTRY" --username "$REGISTRY_USERNAME" --password-stdin
fi

if [[ "${RUN_MIGRATIONS:-1}" == "1" ]]; then
  echo "running migrations"
  "$SCRIPT_DIR/migrate.sh" "$ENV_FILE"
else
  echo "skipping migrations"
fi

echo "deploying stack: $STACK_NAME"
docker stack deploy --compose-file "$STACK_FILE" --with-registry-auth "$STACK_NAME"

echo "verifying deployment"
"$SCRIPT_DIR/verify.sh" "$ENV_FILE"
