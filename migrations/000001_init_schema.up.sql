-- users: identitas login. Auth cuma lewat Google OAuth, TIDAK ADA local password
-- (lihat docs/satuklik-api.yml). google_id nullable karena akun owner di-seed
-- manual by email duluan (migration 000002) - google_id baru terisi saat
-- owner login pertama kali dan BE upsert row ini.
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    google_id VARCHAR(255) UNIQUE,
    role VARCHAR(20) NOT NULL DEFAULT 'customer' CHECK (role IN ('customer', 'owner')),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- products: katalog. image_url via input teks (bukan file upload, trim MVP),
-- makanya nullable - kolom kosong berarti FE pakai placeholder default.
-- Validasi format https://...(.jpg|.jpeg|.png|.webp) dilakukan di service
-- layer (bukan DB constraint), supaya pesan error bisa custom sesuai PRD:
-- "Format URL gambar tidak valid...".
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    price NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    description TEXT NOT NULL DEFAULT '',
    stock_qty INTEGER NOT NULL DEFAULT 0 CHECK (stock_qty >= 0),
    image_url TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- orders: 1 produk per order (tidak ada cart, sesuai One-Page Checkout).
-- payment_status & fulfillment_status WAJIB 2 kolom terpisah (lihat catatan
-- di docs/satuklik-api.yml) - payment_status cuma diubah webhook Xendit,
-- fulfillment_status cuma diubah Admin Dashboard. Jangan digabung jadi satu
-- enum, itu keputusan API contract yang sudah disepakati.
CREATE TABLE orders (
    order_id VARCHAR(64) PRIMARY KEY, -- format: ORD-{timestamp}-{random}, generated BE
    product_id INTEGER NOT NULL REFERENCES products(id),
    product_name VARCHAR(255) NOT NULL, -- snapshot nama produk saat order dibuat
    unit_price NUMERIC(12, 2) NOT NULL, -- snapshot harga saat order dibuat
    qty INTEGER NOT NULL CHECK (qty > 0),
    subtotal NUMERIC(12, 2) NOT NULL, -- unit_price * qty (= total, karena single item per order)
    payer_email VARCHAR(255) NOT NULL REFERENCES users(email),
    full_name VARCHAR(255) NOT NULL,
    phone_number VARCHAR(30) NOT NULL,
    shipping_address TEXT NOT NULL,
    city VARCHAR(100) NOT NULL,
    postal_code VARCHAR(20) NOT NULL,
    payment_status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (payment_status IN ('pending', 'paid', 'failed')),
    fulfillment_status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (fulfillment_status IN ('pending', 'diproses', 'selesai')),
    invoice_url TEXT,
    paid_at TIMESTAMP, -- diisi SEKALI saat transisi pertama ke payment_status='paid'.
                        -- Dipakai webhook handler buat guard idempotency: kalau
                        -- paid_at sudah ada, jangan trigger ulang email notifikasi.
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- index buat query yang paling sering: admin order list (terbaru di atas)
-- dan cek kepemilikan order oleh customer.
CREATE INDEX idx_orders_created_at ON orders (created_at DESC);
CREATE INDEX idx_orders_payer_email ON orders (payer_email);
