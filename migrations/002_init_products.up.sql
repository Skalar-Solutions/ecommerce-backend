-- 002_init_products
-- Sesuai task: id, name, price, description, stock_qty, image_url,
-- created_at, updated_at.
-- Dikelola penuh oleh Owner (CRUD), read-only oleh Customer.
-- image_url single field (bukan array) — form Admin cuma 1 input URL manual,
-- bukan file upload (lihat SCHEMA.md untuk detail keputusan ini).

CREATE TABLE products (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         VARCHAR(255) NOT NULL,
    price        NUMERIC(14,2) NOT NULL CHECK (price >= 0),
    description  TEXT NOT NULL,
    stock_qty    INTEGER NOT NULL DEFAULT 0 CHECK (stock_qty >= 0),
    image_url    TEXT,                          -- nullable -> FE pakai placeholder default
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_products_name ON products(name);

-- SEED opsional: produk dummy untuk keperluan testing FE/BE.
-- Di luar Acceptance Criteria resmi task ini (yang wajib cuma seed owner di
-- 001_init_users), tapi berguna supaya listing produk nggak kosong pas
-- integrasi awal. Aman dihapus/comment-out kalau tidak diperlukan.
INSERT INTO products (name, description, price, stock_qty, image_url) VALUES
('Kaos Polos Katun', 'Kaos katun combed 30s, nyaman dipakai harian.', 89000, 25, 'https://example.com/img/kaos-polos.jpg'),
('Tote Bag Canvas', 'Tote bag kanvas tebal, muat laptop 14 inci.', 55000, 40, 'https://example.com/img/tote-bag.jpg'),
('Botol Minum Stainless', 'Botol minum stainless steel 500ml, insulasi panas/dingin.', 120000, 15, 'https://example.com/img/botol-minum.jpg');
