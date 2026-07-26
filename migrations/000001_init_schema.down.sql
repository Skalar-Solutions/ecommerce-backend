-- Urutan drop wajib kebalikan dari create karena FK: orders -> products/users dulu.
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS users;
