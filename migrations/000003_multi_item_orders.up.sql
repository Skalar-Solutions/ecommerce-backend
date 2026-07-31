-- Cart masuk scope MVP (PRD revisi 19 Juli, dikonfirmasi lewat SKA-52) -
-- checkout sekarang bisa multi-item per order. orders jadi cuma nyimpen data
-- level-order, detail per-item pindah ke order_items.
CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id VARCHAR(64) NOT NULL REFERENCES orders(order_id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id),
    product_name VARCHAR(255) NOT NULL,
    unit_price NUMERIC(12, 2) NOT NULL,
    qty INTEGER NOT NULL CHECK (qty > 0),
    subtotal NUMERIC(12, 2) NOT NULL
);

CREATE INDEX idx_order_items_order_id ON order_items (order_id);

-- pindahin data order lama (kalau ada) ke order_items sebelum kolomnya dibuang
INSERT INTO order_items (order_id, product_id, product_name, unit_price, qty, subtotal)
SELECT order_id, product_id, product_name, unit_price, qty, subtotal FROM orders;

ALTER TABLE orders
    DROP COLUMN product_id,
    DROP COLUMN product_name,
    DROP COLUMN unit_price,
    DROP COLUMN qty,
    DROP COLUMN subtotal,
    ADD COLUMN total NUMERIC(12, 2) NOT NULL DEFAULT 0;

UPDATE orders o SET total = (SELECT COALESCE(SUM(subtotal), 0) FROM order_items WHERE order_id = o.order_id);

ALTER TABLE orders ALTER COLUMN total DROP DEFAULT;