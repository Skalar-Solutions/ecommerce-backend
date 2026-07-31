ALTER TABLE orders
    ADD COLUMN product_id INTEGER REFERENCES products(id),
    ADD COLUMN product_name VARCHAR(255),
    ADD COLUMN unit_price NUMERIC(12, 2),
    ADD COLUMN qty INTEGER,
    ADD COLUMN subtotal NUMERIC(12, 2);

-- catatan: kalau ada order dengan >1 item, rollback ini cuma ambil item
-- pertamanya doang (data lain hilang) - down migration ini buat dev/testing,
-- BUKAN buat rollback data production beneran.
UPDATE orders o
SET product_id = oi.product_id, product_name = oi.product_name,
    unit_price = oi.unit_price, qty = oi.qty, subtotal = oi.subtotal
FROM (
    SELECT DISTINCT ON (order_id) order_id, product_id, product_name, unit_price, qty, subtotal
    FROM order_items ORDER BY order_id, id
) oi
WHERE o.order_id = oi.order_id;

ALTER TABLE orders
    ALTER COLUMN product_id SET NOT NULL,
    ALTER COLUMN product_name SET NOT NULL,
    ALTER COLUMN unit_price SET NOT NULL,
    ALTER COLUMN qty SET NOT NULL,
    ALTER COLUMN subtotal SET NOT NULL,
    DROP COLUMN total;

DROP TABLE order_items;