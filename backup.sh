#!/usr/bin/env bash
# backup.sh — Snapshot database Satuklik pakai pg_dump

# Kredensial default di compose Backend: POSTGRES_USER=postgres,
# POSTGRES_DB=satuklik. GANTI kalau di VPS staging/production beda.
#
# Jalankan script ini dari folder yang sama dengan docker-compose.yml
# Backend (atau sesuaikan --project-directory kalau beda lokasi).

set -euo pipefail

# ==== KONFIGURASI — sesuaikan setelah akses VPS ada ====
COMPOSE_SERVICE="db"             # nama service di docker-compose.yml Backend
DB_USER="postgres"               # sesuai docker-compose.yml Backend saat ini
DB_NAME="satuklik"
BACKUP_DIR="./backups"           # folder LOKAL, terpisah dari volume Docker DB
# =========================================================

TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
FILENAME="satuklik_backup_${TIMESTAMP}.sql"
FILEPATH="${BACKUP_DIR}/${FILENAME}"

mkdir -p "${BACKUP_DIR}"

echo "==> Membuat backup dari service '${COMPOSE_SERVICE}'..."
docker compose exec -T "${COMPOSE_SERVICE}" pg_dump -U "${DB_USER}" -d "${DB_NAME}" --format=plain --no-owner --no-privileges > "${FILEPATH}"

if [ -s "${FILEPATH}" ]; then
  SIZE=$(du -h "${FILEPATH}" | cut -f1)
  echo "==> Backup berhasil: ${FILEPATH} (${SIZE})"
else
  echo "!!! Backup GAGAL atau file kosong. Cek koneksi ke service/DB." >&2
  exit 1
fi

echo "==> INGAT: pindahkan file ini ke storage terpisah dari VPS (scp/rsync/cloud storage)."
echo "    Contoh: scp ${FILEPATH} user@laptop-atau-storage-lain:/path/tujuan/"
