# Changelog

Catatan perubahan pada backend `satuklik-backend`, dikelompokkan per area. Format: yang terbaru di atas.

## [Unreleased]

### Auth Foundation — Google OAuth + JWT + Role Middleware (SKA-14)

Implementasi sistem auth tunggal buat Customer dan Owner, pakai Google OAuth 2.0 + JWT disimpan di httpOnly cookie. Nggak ada local password — email dari Google jadi identifier utama, role ditentuin dari hasil match ke data yang udah di-seed.

- **Setup Google OAuth Client (SKA-15)**: project & OAuth consent screen dikonfig di Google Cloud Console (scope `email` + `profile`, user type External, status Testing). `client_id`, `client_secret`, dan `redirect_uri` disimpen di `.env` (`GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL`) — nggak di-hardcode di kode.
- **OAuth Callback Handler & User Provisioning (SKA-16)**: domain baru `domain/auth/` (handler, service, routes, model) dan `domain/user/` (model, repository) — dipisah karena `auth` itu proses login, `user` itu entity-nya sendiri, biar nggak kepaksa refactor pas nanti ada fitur lain yang butuh akses User.
  - Endpoint `/auth/google/login` (redirect ke consent screen) dan `/auth/google/callback` (exchange authorization code → access token → fetch email → cek/create user)
  - User baru otomatis dapet role `customer`; email yang match sama seed `owner` tetep `owner`, nggak ke-downgrade pas login
- **JWT Issuance & httpOnly Cookie (SKA-17)**: `pkg/token/` baru (`Sign`/`Verify`) buat isolasi logika JWT dari domain manapun — dipakai `domain/auth` buat sign, dan `pkg/middleware` buat verify, tanpa saling gantung ke domain lain. JWT payload minimal (`user_id`, `email`, `role`, `exp`), TTL 7 hari, disimpen sebagai cookie `session_token` (`httpOnly`, `Secure` aktif otomatis kalau `APP_ENV=production`, `SameSite=Lax`).
  - Keputusan: **single JWT, nggak pake refresh token**. TTL 7 hari dianggap cukup buat nutupin sesi checkout yang cuma hitungan menit, jadi expired di tengah checkout praktis nggak mungkin kejadian. User re-login manual kalau udah lewat 7 hari.
- **Role Middleware (SKA-18)**: `pkg/middleware/auth.go` — `RequireRole(secret, ...roles)`, verifikasi JWT dari cookie + cek role, balikin `401` (session nggak ada/invalid) atau `403` (role nggak sesuai). Dipasang di `/admin/products` dan `/admin/orders` sebagai persiapan Track B — endpoint aslinya belum ada, cuma placeholder buat mastiin middleware-nya udah siap kepasang pas domain Product/Order mulai dikerjain.

Konfigurasi baru di `config/config.go` & `.env`: `APP_ENV`, `JWT_SECRET`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL`.

Known gap (sengaja dicatet, belum di-fix di iterasi ini):
- `state` param di `/auth/google/login` masih placeholder statis, belum random nonce — CSRF protection buat OAuth flow belum lengkap
- `google_id` di row hasil seed (`owner@satuklik.com`) masih kosong — kolom itu cuma keisi otomatis buat user yang baru dibuat lewat OAuth, bukan yang udah ada duluan di DB
- Email owner yang di-seed (`owner@satuklik.com`) masih placeholder — sebelum production, harus diganti jadi email Google asli yang dipakai owner Skalar, kalau nggak nobody bisa login sebagai owner di production

### Struktur Folder — direvisi jadi domain-first

Struktur awal (layer-first, sesuai draft ticket SKA-11) diganti total ikutin pola domain-first (`cmd/`, `config/`, `domain/<domain>/`, `pkg/`), hasil diskusi review PR #35 sama head division.

- `internal/config/config.go` → `config/config.go` (pindah ke top-level, sejajar `cmd/` dan `pkg/`)
- `internal/repository/postgres.go` → `pkg/database/database.go` — fungsi `NewPostgresConnection` diganti nama jadi `Connect`, biar konsisten sama konvensi penamaan yang dipake tim
- `internal/middlewares/` → `pkg/middleware/` (sekarang udah kepake beneran — isinya `RequireRole` dari SKA-18)
- `internal/delivery/http/` **dihapus total** — nggak ada layer setara ini di pola domain-first:
  - Health check (`/ping`) sekarang didaftarin langsung inline di `cmd/api/main.go`
  - Routing per domain (Auth udah ada, Product/Order nanti) didaftarin lewat `domain/<domain>/routes.go` masing-masing, dipanggil langsung dari `main.go` — bukan lewat router pusat
- `internal/model/` dan `internal/usecase/` dihapus — folder kosong peninggalan pola layer-first, digantiin `domain/<domain>/` yang baru dibuat pas domain-nya mulai diimplementasi

Struktur folder final:
```
cmd/api/main.go
config/config.go
pkg/
  database/database.go
  middleware/auth.go
  token/token.go
domain/
  auth/       (handler, service, routes, model)
  user/       (model, repository)
migrations/
```

### Schema Database — disinkronin ke API Contract (`docs/satuklik-api.yml`)

Migration awal (`000001_init_schema.up.sql`, `000002_seed_owner.up.sql`) dari SKA-10 belum sinkron sama API contract yang di-merge belakangan (SKA-45). Diperbaiki:

- **`users`**: kolom `password` dihapus (auth cuma lewat Google OAuth, nggak ada local password); `google_id` ditambah, nullable (baru keisi pas login pertama); `role` dikasih `CHECK` constraint (`customer` | `owner`)
- **`products`**: ditambah `description`, `stock_qty` (rename dari `stock`), `image_url` (nullable, placeholder default kalau kosong)
- **`orders`**: `order_id` diganti dari `SERIAL` jadi `VARCHAR` (format `ORD-{timestamp}-{random}`, di-generate BE); `payment_status` dan `fulfillment_status` dipisah jadi 2 kolom (sebelumnya 1 kolom `status`) — `payment_status` cuma diubah webhook Xendit, `fulfillment_status` cuma diubah Admin Dashboard; ditambah snapshot `product_name` & `unit_price` (harga dikunci saat order dibuat); ditambah `paid_at` (nullable) buat guard idempotency webhook
- Seed owner (`000002_seed_owner.up.sql`) disesuaikan — insert cuma `email` + `role`, tanpa `password`
- Ditambahin migration `.down.sql` yang sebelumnya belum ada sama sekali (`000001_init_schema.down.sql`, `000002_seed_owner.down.sql`), udah ditest naik-turun bersih lewat `migrate ... up` / `down 1`

### Infrastruktur — Docker & konfigurasi

- Tambah `Dockerfile` — multi-stage build (`golang:1.26.5-alpine` buat compile, `alpine:3.20` buat runtime image)
- `docker-compose.yml`:
  - Tambah service `app`, build dari `Dockerfile`, `depends_on: db` dengan `condition: service_healthy` (nunggu Postgres bener-bener siap sebelum app start, bukan cuma nunggu container-nya nyala)
  - Postgres image di-bump dari `postgres:15-alpine` ke `postgres:16-alpine`
  - Baris `version:` (obsolete) dibuang
- Tambah `README.md` — instruksi setup `.env`, cara jalanin lokal & lewat Docker, command migration, dan penjelasan struktur folder

### Catatan proses

- Migration fix (scope SKA-12) dan seed owner fix (scope SKA-13) digabung jadi satu commit di branch `danishhputra05/ska-10-backend-setup-schema-foundation`, karena satu kesatuan perubahan di file yang sama — bukan dipisah PR, cukup di-link ke PR #35 lewat comment di Linear
- SKA-11 awalnya sempat jalan di branch terpisah, kemudian digabung (fast-forward merge) ke branch SKA-10 supaya PR #35 jadi satu PR utuh yang nyakup seluruh fondasi backend (SKA-10 + SKA-11 + SKA-12 + SKA-13), karena keempatnya adalah subtask dari parent ticket yang sama dan dikerjakan oleh satu orang
- Auth Foundation (SKA-14 + subtask SKA-15/16/17/18) sengaja **dipisah jadi branch & PR baru** (`danishhputra05/ska-14-backend-auth-foundation-google-oauth-jwt-role-middleware`), bukan ditumpuk ke branch SKA-10 — PR #35 udah settled dan di-review duluan, jadi scope-nya tetep bersih per parent ticket, nggak kebuka lagi buat re-review yang nggak perlu
