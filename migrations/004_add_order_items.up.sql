-- 004_add_order_items
-- Dampak dari PRD v1.2 (Shopping Cart masuk MVP): checkout sekarang bisa
-- berisi banyak produk sekaligus dalam 1 order (dari Cart), bukan 1 order =
-- 1 produk seperti asumsi awal di 003_init_orders.
--
-- order_id -> FK ke orders(id): ini FK yang SAH dan aman, karena order_items
-- adalah child record dalam 1 transaksi yang sama (bukan snapshot lintas
-- waktu seperti product), jadi wajar terikat erat ke parent-nya.
--
-- product_id -> SENGAJA TIDAK diberi FK ke products (tetap snapshot),
-- konsisten dengan keputusan di 003_init_orders: harga/nama produk bisa
-- berubah setelah order dibuat, histori order harus tetap menunjukkan data
-- pada saat transaksi terjadi.

CREATE TABLE order_items (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id       UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,

    -- snapshot produk per item (bukan FK ke products)
    product_id     UUID,                          -- referensi informatif saja, tidak di-enforce FK
    item_name      VARCHAR(255) NOT NULL,
    item_price     NUMERIC(14,2) NOT NULL CHECK (item_price >= 0),
    item_qty       INTEGER NOT NULL CHECK (item_qty > 0),
    item_subtotal  NUMERIC(14,2) NOT NULL CHECK (item_subtotal >= 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_order_items_order_id ON order_items(order_id);
