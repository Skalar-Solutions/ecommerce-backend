-- Seed 1 akun owner manual, cuma by email (tidak ada password di sistem ini).
-- google_id sengaja dibiarkan NULL di sini - baru terisi otomatis saat email
-- ini login pertama kali lewat Google OAuth (BE upsert by email, role owner
-- dipertahankan, bukan ditimpa jadi 'customer').
INSERT INTO users (email, role)
VALUES ('owner@satuklik.com', 'owner');
