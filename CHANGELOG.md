# Changelog

Catatan perubahan pada backend `satuklik-backend`, dikelompokkan per area. Format: yang terbaru di atas.

## [Unreleased]

### Struktur Folder — direvisi jadi domain-first

Struktur awal (layer-first, sesuai draft ticket SKA-11) diganti total ikutin pola domain-first (`cmd/`, `config/`, `core/<domain>/`, `pkg/`), hasil diskusi review PR #35 sama head division.

- `internal/config/config.go` → `config/config.go` (pindah ke top-level, sejajar `cmd/` dan `pkg/`)
- `internal/repository/postgres.go` → `pkg/database/database.go` — fungsi `NewPostgresConnection` diganti nama jadi `Connect`, biar konsisten sama konvensi penamaan yang dipake tim
- `internal/middlewares/` → `pkg/middleware/` (folder disiapin buat role-check middleware, masih kosong — nunggu SKA-14/18 Auth Foundation)
- `internal/delivery/http/` **dihapus total** — nggak ada layer setara ini di pola domain-first:
  - Health check (`/ping`) sekarang didaftarin langsung inline di `cmd/api/main.go`
  - Routing per domain (Auth/Product/Order) nanti didaftarin lewat `core/<domain>/routes.go` masing-masing, dipanggil langsung dari `main.go` — bukan lewat router pusat
- `internal/model/` dan `internal/usecase/` dihapus — folder kosong peninggalan pola layer-first, digantiin `core/<domain>/` yang baru dibuat pas domain-nya (Auth/Product/Order) mulai diimplementasi

Struktur folder final:
```
cmd/api/main.go
config/config.go
pkg/
  database/database.go
  middleware/            (kosong, disiapin)
core/                    (belum ada isinya - dibuat pas Auth/Product/Order mulai dikerjain)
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
