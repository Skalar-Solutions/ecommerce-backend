-- Hapus by name match (bukan TRUNCATE) - biar produk lain yang udah dibuat
-- manual/lewat admin CRUD setelah seed ini gak ikut kehapus pas rollback.
DELETE FROM products WHERE name IN (
    'Kaos Polos Cotton Combed 30s',
    'Sepatu Sneakers Casual Pria',
    'Tas Ransel Laptop Anti Air',
    'Botol Minum Stainless Steel 500ml',
    'Powerbank 10000mAh Fast Charging',
    'Meja Lipat Multifungsi'
);
