#!/usr/bin/env bash
# Yangi kod kelganda serverda: qayta yig'ib, migratsiyalarni qo'llab, ishga tushiradi (bir necha soniya uzilish).
set -euo pipefail
cd "$(dirname "$0")"
docker compose build
docker compose up -d --remove-orphans
docker image prune -f >/dev/null
docker compose ps
