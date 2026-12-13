#!/bin/sh
# Menerapkan migrasi goose sebelum API menerima lalu lintas (C4, C9).
# Gagal migrasi = kontainer berhenti dan deploy dianggap gagal; API lama tetap melayani.
# RUN_MIGRATIONS=false untuk replika tambahan, bila migrasi dijalankan sekali oleh satu instans atau job terpisah.
set -eu

if [ "${RUN_MIGRATIONS:-true}" = "true" ]; then
  : "${DATABASE_URL:?DATABASE_URL belum diatur}"
  echo "migrasi: menerapkan /migrations"
  /goose -dir /migrations postgres "$DATABASE_URL" up
  /goose -dir /migrations postgres "$DATABASE_URL" status
fi

exec /api
