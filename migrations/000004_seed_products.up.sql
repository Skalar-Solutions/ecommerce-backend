-- Seed produk contoh buat testing SKA-52 (Checkout multi-item) dan SKA-68/69
-- (Admin Product & Order Management) - tabel products masih 0 rows sebelum ini,
-- FE gak bisa nge-test browsing/cart/checkout tanpa data nyata buat di-fetch.
INSERT INTO products (name, price, description, stock_qty, image_url) VALUES
    ('Kaos Polos Cotton Combed 30s', 89000, 'Kaos polos bahan cotton combed 30s, adem dan gak gampang melar. Cocok buat dipakai sehari-hari atau disablon custom.', 120, 'https://picsum.photos/seed/kaos-polos/600/600.jpg'),
    ('Sepatu Sneakers Casual Pria', 259000, 'Sepatu sneakers casual dengan sol empuk, cocok dipakai jalan-jalan maupun kerja santai. Bahan breathable, ringan dipakai seharian.', 45, 'https://picsum.photos/seed/sneakers/600/600.jpg'),
    ('Tas Ransel Laptop Anti Air', 175000, 'Tas ransel dengan kompartemen khusus laptop 14 inch, bahan waterproof, cocok buat kerja maupun kuliah.', 60, 'https://picsum.photos/seed/tas-ransel/600/600.jpg'),
    ('Botol Minum Stainless Steel 500ml', 65000, 'Botol minum stainless steel, menjaga suhu air tetap dingin hingga 12 jam. Bebas BPA, aman buat kesehatan.', 200, 'https://picsum.photos/seed/botol-minum/600/600.jpg'),
    ('Powerbank 10000mAh Fast Charging', 149000, 'Powerbank kapasitas 10000mAh dengan fitur fast charging, cukup buat isi daya HP 2-3 kali penuh.', 80, 'https://picsum.photos/seed/powerbank/600/600.jpg'),
    ('Meja Lipat Multifungsi', 210000, 'Meja lipat ringan dan mudah disimpan, cocok buat kerja dari rumah, belajar, atau piknik.', 0, NULL);
