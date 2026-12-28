#!/usr/bin/env bash
# Stops Kakeibo and keeps your data. Run it with: bash stop.sh
cd "$(dirname "$0")" || exit 1

if [ ! -f "${KAKEIBO_ENV_FILE:-.env.install}" ]; then
  echo "Kakeibo has not been started from this folder, so there is nothing to stop."
  exit 0
fi
if ! docker compose -p "${KAKEIBO_PROJECT:-kakeibo-home}" -f docker-compose.install.yml stop; then
  echo "Kakeibo could not be stopped. Check that Docker Desktop is running." >&2
  exit 1
fi
echo "Kakeibo has stopped. Your data is kept."
