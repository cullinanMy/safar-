#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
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

if [[ -z "${APP_BASE_URL:-}" ]]; then
  echo "APP_BASE_URL is empty, skipping post-deploy verification"
  exit 0
fi

READY_URL="${APP_BASE_URL%/}/readyz"
VERIFY_ATTEMPTS="${VERIFY_ATTEMPTS:-30}"
VERIFY_SLEEP_SECONDS="${VERIFY_SLEEP_SECONDS:-5}"
CURL_IMAGE="${CURL_IMAGE:-curlimages/curl:8.12.1}"

for attempt in $(seq 1 "$VERIFY_ATTEMPTS"); do
  if command -v curl >/dev/null 2>&1; then
    if curl --fail --silent --show-error "$READY_URL" >/dev/null; then
      echo "service is ready: $READY_URL"
      exit 0
    fi
  elif docker run --rm "$CURL_IMAGE" --fail --silent --show-error "$READY_URL" >/dev/null; then
    echo "service is ready: $READY_URL"
    exit 0
  fi

  echo "waiting for readiness: attempt $attempt/$VERIFY_ATTEMPTS"
  sleep "$VERIFY_SLEEP_SECONDS"
done

echo "service did not become ready: $READY_URL" >&2
exit 1
