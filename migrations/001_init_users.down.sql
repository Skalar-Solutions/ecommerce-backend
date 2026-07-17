-- Drop table otomatis ikut menghapus seed data di dalamnya.
DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS user_role;
-- pgcrypto sengaja tidak di-drop di sini karena masih dipakai tabel lain (products, orders)
