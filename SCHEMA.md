# Satuklik — Schema Notes

Migration dipisah **1 file per tabel**, seed data disertakan **langsung di
dalam migration `.up.sql`** masing-masing tabel yang relevan.

```
migrations/
├── 001_init_users.up.sql      # tabel users + seed akun owner
├── 001_init_users.down.sql
├── 002_init_products.up.sql   # tabel products + seed produk dummy (opsional)
├── 002_init_products.down.sql
├── 003_init_orders.up.sql     # tabel orders (tanpa seed)
└── 003_init_orders.down.sql
```

## Keputusan desain

1. **`orders` tidak punya foreign key ke `products` maupun `users`.**
   - Ke `products`: data item disimpan sebagai snapshot (`item_name`,
     `item_price`, `item_qty`, `item_subtotal`) langsung di baris order,
     bukan FK. Alasannya: harga/nama produk bisa berubah setelah order
     dibuat (Owner edit produk), dan histori order harus tetap
     menunjukkan data pada saat transaksi terjadi, bukan data produk yang
     sekarang.
   - Ke `users`: data customer (`full_name`, `phone_number`,
     `shipping_address`, `city`, `postal_code`, `email`) disimpan
     langsung sebagai kolom, bukan lewat `user_id`. **Catatan:** ini
     keputusan mengikuti spesifikasi task terbaru — kalau nanti tim butuh
     fitur "riwayat order per customer" yang query cepat, perlu didiskusikan
     apakah tetap tanpa FK (query by email) atau ditambah `user_id`
     nullable lewat migration terpisah (`004_...`), bukan mengubah balik
     migration `003` yang sudah di-apply.

2. **`payment_status` dan `fulfillment_status` sengaja dipisah jadi 2
   kolom**, masing-masing dengan trigger update yang berbeda:
   - `payment_status` — ENUM `pending | paid | failed`, default `pending`,
     **hanya** diupdate dari webhook handler Xendit.
   - `fulfillment_status` — ENUM `pending | diproses | selesai`, default
     `pending`, **hanya** diupdate dari action Owner di Admin Dashboard.

   Kalau digabung jadi 1 kolom, bisa muncul invalid state seperti
   "diproses" padahal order-nya belum dibayar sama sekali. Query yang
   sering dipakai Owner (order yang sudah dibayar tapi belum diproses)
   jadi bisa langsung:
   ```sql
   SELECT * FROM orders
   WHERE payment_status = 'paid' AND fulfillment_status = 'pending';
   ```
   Sudah disiapkan composite index `idx_orders_payment_fulfillment` untuk
   query ini.

3. **Aturan transisi `fulfillment_status` TIDAK dibuat sebagai DB
   constraint** (CHECK/trigger). Aturan bisnisnya: `fulfillment_status`
   cuma boleh berubah dari `pending` kalau `payment_status = 'paid'`.
   Ini butuh logic lintas-kolom yang lebih pas divalidasi di **service
   layer Backend**, bukan di database — DB constraint di sini berisiko
   terlalu kaku/susah di-maintain kalau aturan bisnisnya berubah.

4. **`image_url` single field, bukan array**, mengikuti form Admin yang
   cuma punya satu input URL manual (bukan file upload). Konfirmasi ke FE
   apakah galeri di Product Detail Page cukup render 1 gambar ini untuk
   MVP.

5. **Seed akun owner idempotent** (`ON CONFLICT (email) DO NOTHING`) —
   aman di-re-run kapan saja tanpa bikin duplikat atau error, termasuk
   setelah environment di-reset. Lihat bagian "Re-run seed" di README.md.

## Yang belum di-cover (nunggu kebutuhan Sprint 2)
- Trigger/log untuk idempotency webhook Xendit (cegah proses ganda kalau
  Xendit kirim callback duplikat) — kemungkinan perlu kolom tambahan atau
  tabel `webhook_events` kecil kalau BE butuh audit trail.
- Keputusan final soal `user_id` di `orders` (lihat poin 1 di atas).
