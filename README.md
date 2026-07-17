# satuklik-db

Database setup untuk Satuklik E-Commerce MVP (PostgreSQL 16, via Docker).

## Struktur

```
satuklik-db/
├── docker-compose.yml
├── SCHEMA.md
└── migrations/
    ├── 001_init_users.up.sql      # tabel users + seed akun owner
    ├── 001_init_users.down.sql
    ├── 002_init_products.up.sql   # tabel products + seed produk dummy (opsional)
    ├── 002_init_products.down.sql
    ├── 003_init_orders.up.sql     # tabel orders (snapshot, tanpa FK)
    └── 003_init_orders.down.sql
```

## 1. Nyalakan database

```bash
docker compose up -d
docker compose ps   # pastikan statusnya "running"
```

## 2. Setup migration tool (opsional tapi direkomendasikan)

Bisa pakai `golang-migrate` supaya migration ter-track versinya secara resmi
(bukan cuma jalanin `.sql` manual satu-satu). Nama file di project ini
(`001_init_users.up.sql`, dst.) sudah kompatibel dengan format yang
dibutuhkan `golang-migrate`.

**Install:**
```bash
# butuh Go ter-install dulu
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

**Jalankan semua migration:**
```bash
migrate -path migrations -database "postgres://satuklik:satuklik_password@localhost:5432/satuklik?sslmode=disable" up
```

**Rollback semua migration:**
```bash
migrate -path migrations -database "postgres://satuklik:satuklik_password@localhost:5432/satuklik?sslmode=disable" down
```

**Cek versi migration yang sedang aktif:**
```bash
migrate -path migrations -database "postgres://satuklik:satuklik_password@localhost:5432/satuklik?sslmode=disable" version
```

## 2b. Alternatif tanpa golang-migrate (manual via docker exec)

Kalau belum sempat setup `golang-migrate`, migration tetap bisa dijalankan
manual satu-satu, urut sesuai nomor:

**Bash / Git Bash / WSL:**
```bash
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/001_init_users.up.sql
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/002_init_products.up.sql
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/003_init_orders.up.sql
```

**PowerShell:**
```powershell
Get-Content migrations/001_init_users.up.sql | docker exec -i satuklik-pg psql -U satuklik -d satuklik
Get-Content migrations/002_init_products.up.sql | docker exec -i satuklik-pg psql -U satuklik -d satuklik
Get-Content migrations/003_init_orders.up.sql | docker exec -i satuklik-pg psql -U satuklik -d satuklik
```

Rollback manual (urutan terbalik):
```bash
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/003_init_orders.down.sql
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/002_init_products.down.sql
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/001_init_users.down.sql
```

## 3. Verifikasi

```bash
docker exec -it satuklik-pg psql -U satuklik -d satuklik -c "\dt"
docker exec -it satuklik-pg psql -U satuklik -d satuklik -c "SELECT * FROM users WHERE role = 'owner';"
docker exec -it satuklik-pg psql -U satuklik -d satuklik -c "SELECT * FROM orders WHERE payment_status = 'paid' AND fulfillment_status = 'pending';"
```

Query terakhir itu contoh query yang bakal sering dipakai Owner: lihat
order yang sudah dibayar tapi belum diproses.

## Re-run seed kalau environment di-reset

Seed akun owner ada di dalam `migrations/001_init_users.up.sql` dan sudah
**idempotent** (`ON CONFLICT (email) DO NOTHING`) — artinya aman dijalankan
ulang kapan saja tanpa bikin data duplikat atau error.

Dua skenario:

- **Kalau cuma mau re-run seed** (tabel `users` masih ada, cuma mau pastikan
  akun owner ada): jalankan ulang saja file yang sama:
  ```bash
  docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/001_init_users.up.sql
  ```
  Karena idempotent, ini aman meski tabel & data lain sudah ada — baris
  `INSERT` owner akan di-skip otomatis kalau email-nya sudah terdaftar,
  bagian `CREATE TABLE`/`CREATE TYPE` akan error "already exists" (ini
  normal & tidak merusak data, cukup abaikan pesan errornya khusus untuk
  bagian itu — atau pakai `golang-migrate` yang otomatis skip migration
  yang sudah pernah di-apply).

- **Kalau environment di-reset total** (volume Docker dihapus, database
  kosong lagi): jalankan ulang urutan lengkap dari awal (`docker compose up
  -d` lalu apply migration 001 → 002 → 003 seperti langkah 2/2b di atas).
  Seed owner otomatis ikut ke-insert lagi karena ada di dalam migration 001.

## Connection string / credential untuk tim Backend

```
DATABASE_URL=postgres://satuklik:satuklik_password@localhost:5432/satuklik?sslmode=disable
```

| Field | Value |
|---|---|
| Host | localhost |
| Port | 5432 |
| Database | satuklik |
| Username | satuklik |
| Password | satuklik_password |

## Menambah migration baru (Sprint 2+)

Jangan edit file migration yang sudah pernah di-apply. Buat file baru
dengan nomor lanjutan, contoh:

```
migrations/004_add_index_orders_created_at.up.sql
migrations/004_add_index_orders_created_at.down.sql
```
