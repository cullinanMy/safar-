#!/usr/bin/env bash
# Yangi kod kelganda serverda: qayta yig'ib, migratsiyalarni qo'llab, ishga tushiradi (bir necha soniya uzilish).
set -euo pipefail
cd "$(dirname "$0")"
docker compose build
docker compose up -d --remove-orphans
# Compose ba'zan yangi qurilgan web obrazini "o'zgarmagan" deb hisoblab, eski konteynerni qoldiradi
# (Mini App eski versiyada qoladi). Konteyner obrazi tegdagi obrazdan farq qilsa — majburan yangilaymiz.
for svc in web api bot; do
  cid=$(docker compose ps -q "$svc" 2>/dev/null || true)
  [ -n "$cid" ] || continue
  want=$(docker image inspect -f '{{.Id}}' "safar/$([ "$svc" = web ] && echo web || echo backend):latest" 2>/dev/null || true)
  have=$(docker inspect -f '{{.Image}}' "$cid" 2>/dev/null || true)
  if [ -n "$want" ] && [ "$want" != "$have" ]; then
    echo "→ $svc eski obrazda, yangilanmoqda"
    docker compose up -d --no-deps --force-recreate "$svc"
  fi
done
docker image prune -f >/dev/null
docker compose ps
