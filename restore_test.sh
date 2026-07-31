#!/usr/bin/env bash
# restore_test.sh — Restore backup ke environment TERPISAH (bukan DB
# production) buat validasi file backup-nya beneran valid.
#
# Cara kerja: bikin container Postgres BARU (nama & port beda dari yang
# production), restore dump ke situ, lalu cek row count + integritas FK
# buat mastiin datanya utuh.

set -euo pipefail

# ==== KONFIGURASI ====
BACKUP_FILE="${1:?Usage: ./restore_test.sh <path-ke-file-backup.sql>}"
RESTORE_CONTAINER="satuklik-pg-restore-test"
RESTORE_PORT="5433"              # beda dari port production (5432)
DB_USER="postgres"               # sesuai docker-compose.yml Backend
DB_PASSWORD="postgres"           # sesuai docker-compose.yml Backend
DB_NAME="satuklik"
# ======================

echo "==> Membersihkan container restore-test lama (kalau ada)..."
docker rm -f "${RESTORE_CONTAINER}" >/dev/null 2>&1 || true
docker volume rm "${RESTORE_CONTAINER}_data" >/dev/null 2>&1 || true

echo "==> Menyalakan container Postgres kosong untuk restore-test..."
docker run -d \
  --name "${RESTORE_CONTAINER}" \
  -e POSTGRES_USER="${DB_USER}" \
  -e POSTGRES_PASSWORD="${DB_PASSWORD}" \
  -e POSTGRES_DB="${DB_NAME}" \
  -p "${RESTORE_PORT}:5432" \
  -v "${RESTORE_CONTAINER}_data:/var/lib/postgresql/data" \
  postgres:16-alpine

echo "==> Menunggu Postgres siap..."
until docker exec "${RESTORE_CONTAINER}" pg_isready -U "${DB_USER}" >/dev/null 2>&1; do
  sleep 1
done

echo "==> Restore dari file: ${BACKUP_FILE}"
docker exec -i "${RESTORE_CONTAINER}" psql -U "${DB_USER}" -d "${DB_NAME}" < "${BACKUP_FILE}"

echo ""
echo "==> 1. Verifikasi row count per tabel:"
docker exec -it "${RESTORE_CONTAINER}" psql -U "${DB_USER}" -d "${DB_NAME}" -c "
SELECT 'users' AS table_name, COUNT(*) FROM users
UNION ALL SELECT 'products', COUNT(*) FROM products
UNION ALL SELECT 'orders', COUNT(*) FROM orders
UNION ALL SELECT 'order_items', COUNT(*) FROM order_items;
"

echo "==> 2. Cek FK orders.payer_email -> users.email (harus 0 orphan):"
docker exec -it "${RESTORE_CONTAINER}" psql -U "${DB_USER}" -d "${DB_NAME}" -c "
SELECT COUNT(*) AS orphan_orders
FROM orders o LEFT JOIN users u ON o.payer_email = u.email
WHERE u.email IS NULL;
"

echo "==> 3. Cek FK order_items.order_id -> orders.order_id (harus 0 orphan):"
docker exec -it "${RESTORE_CONTAINER}" psql -U "${DB_USER}" -d "${DB_NAME}" -c "
SELECT COUNT(*) AS orphan_items
FROM order_items oi LEFT JOIN orders o ON oi.order_id = o.order_id
WHERE o.order_id IS NULL;
"

echo "==> 4. Cek konsistensi orders.total = SUM(order_items.subtotal) per order (harus 0 baris tidak cocok):"
docker exec -it "${RESTORE_CONTAINER}" psql -U "${DB_USER}" -d "${DB_NAME}" -c "
SELECT o.order_id, o.total, SUM(oi.subtotal) AS computed_total
FROM orders o JOIN order_items oi ON o.order_id = oi.order_id
GROUP BY o.order_id, o.total
HAVING o.total <> SUM(oi.subtotal);
"

echo ""
echo "==> Restore-test selesai. Container '${RESTORE_CONTAINER}' di port ${RESTORE_PORT} masih jalan buat dicek manual."
echo "    Setelah selesai cek, hapus container test ini:"
echo "    docker rm -f ${RESTORE_CONTAINER} && docker volume rm ${RESTORE_CONTAINER}_data"
