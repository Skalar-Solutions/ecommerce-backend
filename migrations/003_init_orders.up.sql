-- 003_init_orders
-- Sesuai task description terbaru:
--
-- - orders TIDAK punya foreign key ke products. Data produk disimpan
--   sebagai snapshot (item_name, item_price, item_qty, item_subtotal) di
--   dalam baris order itu sendiri, karena harga bisa berubah setelah order
--   dibuat dan histori order tidak boleh ikut berubah.
-- - orders juga TIDAK punya foreign key ke users. Data customer (nama,
--   telepon, alamat, email) disimpan langsung sebagai kolom, bukan
--   di-link lewat user_id. (Catatan: ini beda dari draft migration
--   sebelumnya yang sempat menambahkan user_id FK — draft ini mengikuti
--   spesifikasi task terbaru. Kalau nanti tim butuh query "riwayat order
--   per customer", diskusikan dulu apakah tetap tanpa FK atau perlu
--   ditambah user_id nullable di migration terpisah.)
-- - payment_status dan fulfillment_status SENGAJA dipisah jadi 2 kolom:
--     payment_status     ENUM(pending, paid, failed) — HANYA diupdate dari
--                         webhook handler Xendit.
--     fulfillment_status ENUM(pending, diproses, selesai) — HANYA diupdate
--                         dari action Owner di Admin Dashboard.
--   Alasan dipisah: beda trigger (webhook vs Owner manual) dan beda owner
--   state. Kalau digabung jadi 1 kolom, bakal muncul invalid state kayak
--   "diproses" padahal belum dibayar.
-- - Aturan "fulfillment_status cuma boleh berubah dari 'pending' kalau
--   payment_status = 'paid'" SENGAJA TIDAK dibuat sebagai DB constraint
--   (CHECK/trigger), karena butuh cross-column conditional logic yang
--   lebih pas divalidasi di service layer Backend, bukan di level database.

CREATE TYPE payment_status AS ENUM ('pending', 'paid', 'failed');
CREATE TYPE fulfillment_status AS ENUM ('pending', 'diproses', 'selesai');

CREATE TABLE orders (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id          VARCHAR(64) NOT NULL UNIQUE,   -- external_id ke Xendit, format: ORD-{timestamp}-{random}

    -- customer data (snapshot langsung, bukan FK ke users)
    full_name         VARCHAR(255) NOT NULL,
    phone_number      VARCHAR(50) NOT NULL,
    shipping_address  TEXT NOT NULL,
    city              VARCHAR(100) NOT NULL,
    postal_code       VARCHAR(20) NOT NULL,
    email             VARCHAR(255) NOT NULL,

    -- item snapshot (bukan FK ke products)
    item_name         VARCHAR(255) NOT NULL,
    item_price        NUMERIC(14,2) NOT NULL CHECK (item_price >= 0),
    item_qty          INTEGER NOT NULL CHECK (item_qty > 0),
    item_subtotal     NUMERIC(14,2) NOT NULL CHECK (item_subtotal >= 0),

    total             NUMERIC(14,2) NOT NULL CHECK (total >= 0),

    payment_status      payment_status NOT NULL DEFAULT 'pending',      -- diupdate cuma dari webhook handler
    fulfillment_status  fulfillment_status NOT NULL DEFAULT 'pending',  -- diupdate cuma dari Owner action

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_orders_order_id ON orders(order_id);
CREATE INDEX idx_orders_payment_status ON orders(payment_status);
-- Composite index untuk query yang sering dipakai Owner: cari order yang
-- sudah dibayar tapi belum diproses.
CREATE INDEX idx_orders_payment_fulfillment ON orders(payment_status, fulfillment_status);
CREATE INDEX idx_orders_created_at ON orders(created_at DESC);
