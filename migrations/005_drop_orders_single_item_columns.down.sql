-- Rollback ini mengembalikan struktur kolom, TAPI data lama sudah hilang
-- sejak up.sql dijalankan (tidak bisa di-restore otomatis). Kolom
-- dikembalikan nullable karena tidak ada data untuk mengisi NOT NULL.

ALTER TABLE orders ADD COLUMN item_name VARCHAR(255);
ALTER TABLE orders ADD COLUMN item_price NUMERIC(14,2);
ALTER TABLE orders ADD COLUMN item_qty INTEGER;
ALTER TABLE orders ADD COLUMN item_subtotal NUMERIC(14,2);
