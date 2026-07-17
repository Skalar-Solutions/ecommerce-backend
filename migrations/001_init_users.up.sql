-- 001_init_users
-- Sesuai task: id, email, google_id, role (enum customer|owner), created_at.
-- Login satu pintu (Google OAuth) untuk Customer & Owner.
-- Seed akun owner disertakan di sini (bukan file terpisah) — sesuai PRD:
-- tidak ada flow "daftar jadi owner", akun owner di-seed manual.

CREATE EXTENSION IF NOT EXISTS "pgcrypto"; -- untuk gen_random_uuid(), dipakai semua tabel

CREATE TYPE user_role AS ENUM ('customer', 'owner');

CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       VARCHAR(255) NOT NULL UNIQUE,
    google_id   VARCHAR(255) UNIQUE,           -- diisi setelah callback Google sukses, NULL sebelum login pertama
    role        user_role NOT NULL DEFAULT 'customer',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_users_email ON users(email);

-- SEED: akun owner
-- google_id sengaja NULL, baru terisi otomatis saat owner login pertama
-- kali lewat Google OAuth. Ganti email di bawah dengan email Google owner
-- yang sebenarnya sebelum dipakai serius.
--
-- Idempotent (ON CONFLICT DO NOTHING) -> aman di-re-run kalau environment
-- di-reset atau migration ini dijalankan ulang, tidak akan bikin duplikat
-- atau error.
INSERT INTO users (email, role)
VALUES ('owner@satuklik.example', 'owner')
ON CONFLICT (email) DO NOTHING;
