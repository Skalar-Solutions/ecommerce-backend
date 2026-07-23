# Satuklik — Schema Notes

Dibangun berdasarkan PRD Satuklik v1.2 (perubahan utama: Shopping Cart
masuk MVP, checkout sekarang multi-produk per order lewat Cart).

Migration dipisah **1 file per tabel**, seed data disertakan langsung di
dalam migration `.up.sql` yang relevan.

```
migrations/
├── 001_init_users.up.sql        # tabel users + seed akun owner
├── 001_init_users.down.sql
├── 002_init_products.up.sql     # tabel products + seed produk dummy (opsional)
├── 002_init_products.down.sql
├── 003_init_orders.up.sql       # tabel orders (level order, tanpa detail item)
├── 003_init_orders.down.sql
├── 004_init_order_items.up.sql  # tabel order_items (detail per item, multi-produk per order)
└── 004_init_order_items.down.sql
```

## Keputusan desain

1. **`orders` dan `order_items` dipisah jadi 2 tabel**, bukan 1 tabel
   dengan kolom item tunggal. Sebabnya: PRD v1.2 menambahkan Shopping
   Cart — checkout sekarang bisa berisi banyak produk sekaligus dalam 1
   order (`order_items[]` di detail requirement Checkout), bukan 1 order
   = 1 produk seperti draft PRD sebelumnya.
   - `order_items.order_id` **PUNYA** FK ke `orders(id)` — sah, karena
     `order_items` adalah child record dalam transaksi yang sama, bukan
     snapshot lintas waktu.
   - `order_items.product_id` **TIDAK** punya FK ke `products` — tetap
     snapshot (`item_name`, `item_price`, `item_qty`, `item_subtotal`),
     karena harga/nama produk bisa berubah setelah order dibuat dan
     histori order harus tetap menunjukkan data saat transaksi terjadi.
   - `orders` sendiri **tidak** punya FK ke `users` — data customer
     (`full_name`, `phone_number`, `shipping_address`, `city`,
     `postal_code`, `email`) disimpan langsung sebagai kolom. Catatan:
     kalau nanti butuh "riwayat order per customer", perlu didiskusikan
     apakah tetap tanpa FK atau ditambah `user_id` nullable lewat
     migration terpisah.

2. **Shopping Cart sendiri tidak punya tabel DB.** Sesuai PRD, Cart
   sepenuhnya client-side (localStorage), tidak persist antar device.
   Data cart baru "mendarat" ke DB (jadi `orders` + `order_items`) begitu
   customer klik "Bayar Sekarang" di Checkout.

3. **`payment_status` vs `fulfillment_status` dipisah jadi 2 kolom di
   `orders`.**
   - `payment_status` — ENUM `pending | paid | failed`, default
     `pending`, hanya diupdate dari webhook handler Xendit (PRD:
     `'PAID'→paid`, `'EXPIRED'→failed`, `'PENDING'→pending`).
   - `fulfillment_status` — ENUM `pending | diproses | selesai`, default
     `pending`, hanya diupdate dari action Owner di Admin Dashboard.

   Query yang sering dipakai Owner (order yang sudah dibayar tapi belum
   diproses) jadi bisa langsung:
   ```sql
   SELECT * FROM orders
   WHERE payment_status = 'paid' AND fulfillment_status = 'pending';
   ```
   Didukung composite index `idx_orders_payment_fulfillment`.

4. **Aturan transisi `fulfillment_status` TIDAK dibuat sebagai DB
   constraint** — butuh cross-column logic ("cuma boleh pindah dari
   `pending` kalau `payment_status = 'paid'`") yang lebih pas divalidasi
   di service layer Backend.

5. **`products.created_at` wajib ada** — dipakai untuk sort
   "Terbaru/Terlama" di Product List Page (PRD v1.1). Index tambahan di
   `name`, `created_at`, dan `price` untuk mendukung search & sort
   tanpa full table scan.

6. **`image_url` single field, bukan array**, mengikuti form Admin yang
   cuma punya satu input URL manual (bukan file upload). Konfirmasi ke FE
   apakah galeri di Product Detail Page cukup render 1 gambar ini untuk
   MVP (PRD masih minta `images[]` array di PDP).

7. **Seed akun owner idempotent** (`ON CONFLICT (email) DO NOTHING`) —
   aman di-re-run kapan saja tanpa bikin duplikat atau error.

## Yang belum di-cover (nunggu kebutuhan Sprint 2)
- Field `category` untuk filter produk — sengaja ditunda ke Backlog Phase
  2 sesuai PRD, belum ada di schema MVP ini.
- Trigger/log untuk idempotency webhook Xendit (cegah proses ganda kalau
  Xendit kirim callback duplikat).
- Keputusan final soal `user_id` di `orders` (lihat poin 1 di atas).
