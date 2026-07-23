-- 005_drop_orders_single_item_columns
-- Lanjutan dari 004_add_order_items. Kolom item_name/item_price/item_qty/
-- item_subtotal di 003_init_orders sudah tidak relevan karena 1 order
-- sekarang bisa punya banyak item (lihat order_items). Kolom total tetap
-- dipertahankan di orders sebagai grand_total keseluruhan order.
--
-- CATATAN: jalankan migration ini HANYA setelah data existing (kalau ada)
-- sudah dipindahkan manual ke order_items -- di environment dev/seed masih
-- kosong jadi aman langsung drop.

ALTER TABLE orders DROP COLUMN IF EXISTS item_name;
ALTER TABLE orders DROP COLUMN IF EXISTS item_price;
ALTER TABLE orders DROP COLUMN IF EXISTS item_qty;
ALTER TABLE orders DROP COLUMN IF EXISTS item_subtotal;
