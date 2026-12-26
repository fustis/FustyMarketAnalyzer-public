#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
out="${1:-build/public-repo}"
rm -rf -- "$out"
mkdir -p -- "$out"
tar -cf - \
  --exclude='./build' \
  --exclude='./.git' \
  --exclude='./docs/CHAT.md' \
  --exclude='./PLAN.md' \
  --exclude='./scripts/__pycache__' \
  --exclude='*.pyc' \
  --exclude='./client.cred' \
  --exclude='./client.dpapi' \
  --exclude='./.env' \
  --exclude='.env*' \
  --exclude='.dev.vars*' \
  --exclude='.secrets' \
  --exclude='*.cred' \
  --exclude='*.dpapi' \
  --exclude='*.db*' \
  --exclude='*.sqlite*' \
  --exclude='*.log' \
  --exclude='*.local' \
  --exclude='*.zip' \
  --exclude='*_token' \
  --exclude='quota.json' \
  --exclude='watchlist.json' \
  --exclude='alert_state.json' \
  --exclude='./cloud.json' \
  --exclude='./latest.json' \
  --exclude='./app-sync.json.gz' \
  --exclude='./market.db*' \
  --exclude='./worker/node_modules' \
  --exclude='./worker/.wrangler' \
  . | tar -xf - -C "$out"
echo "Публичная копия готова: $out"
echo "Проверка на случайные секреты:"
if grep -RIl --exclude-dir=.git --exclude-dir=__pycache__ --exclude='*.pyc' --exclude='go.sum' --exclude='THIRD_PARTY.txt' \
  -E 'ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|(^|[^A-Za-z0-9])[0-9]{5,14}:[A-Za-z0-9_-]{30,}|eyJ[a-zA-Z0-9_-]{20,}\.[a-zA-Z0-9_-]{20,}' "$out" 2>/dev/null; then
  echo "ВНИМАНИЕ: найдены строки, похожие на токены. Проверь файлы!" >&2
  exit 1
fi
echo "OK: похожих на токены строк не найдено (личная переписка docs/CHAT.md исключена)."
