# Backup & Restore Plan — Satuklik 


## Cara menjalankan

### 1. Bikin backup

```bash
cd backup/
chmod +x backup.sh restore_test.sh
./backup.sh
```

Jalankan dari folder yang **sama** dengan `docker-compose.yml` Backend
(script ini pakai `docker compose exec`, bukan `docker exec`, jadi harus
posisi di situ biar Docker Compose tau compose file mana yang dimaksud).

Output: `backups/satuklik_backup_{timestamp}.sql`

### 2. Pindahkan ke storage terpisah 

```bash
scp backups/satuklik_backup_*.sql user@laptop-atau-storage-lain:/path/tujuan/
```

Backup nggak boleh cuma nangkring di disk VPS yang sama dengan
database-nya — kalau VPS-nya kenapa-kenapa, backup-nya ikut hilang.

### 3. Test restore

```bash
./restore_test.sh backups/satuklik_backup_{timestamp}.sql
```

Script ini otomatis:
1. Nyalain container Postgres baru yang kosong (port `5433`, terpisah
   total dari production).
2. Restore file backup ke situ.
3. Jalanin 4 pengecekan validasi di bawah, otomatis print hasilnya.

## Cara validasi berhasil — 4 kriteria, semua harus lolos

| # | Yang dicek | Kriteria lolos |
|---|---|---|
| 1 | Row count `users`, `products`, `orders`, `order_items` | Sama persis dengan row count di DB sumber (lihat query pembanding di bawah) |
| 2 | FK `orders.payer_email → users.email` | `orphan_orders` = **0** |
| 3 | FK `order_items.order_id → orders.order_id` | `orphan_items` = **0** |
| 4 | `orders.total` = `SUM(order_items.subtotal)` per order | **0 baris muncul** di hasil query (kalau ada baris muncul, berarti ada order yang totalnya nggak konsisten) |

Query pembanding row count di DB sumber (jalankan di database asli,
bandingkan manual dengan hasil step 1 di atas):

```bash
docker compose exec db psql -U postgres -d satuklik -c "
SELECT 'users' AS table_name, COUNT(*) FROM users
UNION ALL SELECT 'products', COUNT(*) FROM products
UNION ALL SELECT 'orders', COUNT(*) FROM orders
UNION ALL SELECT 'order_items', COUNT(*) FROM order_items;
"
```

**Backup dinyatakan valid** kalau ke-4 kriteria di atas semuanya lolos.
Kalau ada satu aja yang gagal, backup dianggap **tidak reliable** — cari
tau dulu di step mana masalahnya sebelum dipakai buat apapun.

### 4. Bersihkan environment test

```bash
docker rm -f satuklik-pg-restore-test
docker volume rm satuklik-pg-restore-test_data
```

## Kapan backup ini wajib dijalankan

- Sebelum migration baru yang mengubah struktur tabel (`ALTER`/`DROP
  COLUMN`, dll — bukan cuma nambah data).
- Kapan pun ada perubahan besar yang berisiko ke data production.

