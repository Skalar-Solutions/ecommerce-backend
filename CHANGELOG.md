# Changelog

Catatan perubahan pada backend `satuklik-backend`, dikelompokkan per area. Format: yang terbaru di atas.

## [Unreleased]

### Payment Sandbox — Xendit Integration (SKA-19)

Integrasi Xendit Invoice API di environment test mode, dibungkus lewat Provider interface in-house biar domain logic order/payment nggak coupled langsung ke SDK Xendit.

- **Xendit Test Mode Setup (SKA-20)**: akun & API key test mode Xendit dikonfig, permission key di-set khusus **Invoice: Write** (bukan default). Credential disimpen di `.env` (`XENDIT_SECRET_KEY`, `XENDIT_CALLBACK_TOKEN`) — nggak di-hardcode.
- **Provider Interface Design (SKA-21)**: `domain/payment/` baru — `Provider` interface (`CreateInvoice`, `VerifyCallback`) yang gateway-agnostic, plus `XenditProvider` sebagai implementasi konkret pake SDK `xendit-go/v7`. Domain `order` manggil lewat interface ini doang, nggak pernah import SDK Xendit langsung — jadi provider lain bisa ditambah ke depan tanpa refactor besar. Divalidasi pake unit test yang nge-swap `XenditProvider` ke mock provider, order flow tetep jalan tanpa ubah kode.
- **Create Invoice Implementation (SKA-22)**: domain baru `domain/order/` (model, repository, service, handler, routes) dan `domain/product/` (minimal — cuma `GetByID`, buat validasi stok/harga; bukan CRUD lengkap, `GET /products` list belum dikerjain, itu scope terpisah).
  - Endpoint `POST /orders`: validasi `qty <= stock_qty`, generate `order_id` (format `ORD-{timestamp}-{random}`), simpen order `payment_status = pending`, baru call Xendit `CreateInvoice`, simpen `invoice_url`. Auth wajib (cookie valid, role apa aja).
  - Endpoint `GET /orders/:order_id`: detail order, cuma bisa diakses pemilik order (`payer_email` match JWT) atau role `owner`.
  - **Keputusan desain — kegagalan invoice creation**: `payment_status` dikunci `CHECK` constraint (`pending`/`paid`/`failed`), jadi kalau Xendit API gagal/timeout pas create invoice, order tetep kesimpen `pending` dengan `invoice_url = NULL` (bukan bikin status baru kayak `invoice_creation_failed` yang bakal nabrak constraint). `invoice_url` NULL itu yang jadi sinyal "invoice gagal dibuat" — beda dari order pending normal yang invoice_url-nya keisi. Response ke client tetep error jelas (502), nggak silent fail.
- **Webhook Handler & Testing (SKA-23)**: endpoint `POST /webhooks/xendit`, verifikasi header `X-CALLBACK-TOKEN`, mapping status Xendit → internal (`PAID`→`paid`, `EXPIRED`→`failed`, lainnya→`pending`).
  - **Idempotency & anti-regresi**: `UpdatePaymentStatus` di repository pake guard SQL (`WHERE payment_status = 'pending' OR payment_status = $1`) — webhook yang sama dikirim ulang (retry Xendit) nggak nge-trigger update ganda (`paid_at` cuma keisi sekali, di transisi PERTAMA ke `paid`), dan status final (`paid`/`failed`) nggak bisa ke-downgrade balik ke `pending` sama callback yang telat/nyasar.
  - Testing: 10 skenario table-driven unit test (`domain/order/webhook_test.go`) — paid pertama kali, paid retry, expired, pending, invalid token, malformed payload, order nggak ketemu, anti-regresi paid→pending, token kosong, expired retry. Semua `PASS`.

Konfigurasi baru: `XENDIT_SECRET_KEY`, `XENDIT_CALLBACK_TOKEN` di `.env` & `config/config.go`.

### Order — Redesign Multi-Item Cart (SKA-52 gap, ditemuin pas SKA-22 udah "selesai")

`POST /orders` awalnya (SKA-22) didesain per-transaksi tunggal (1 `product_id` + `qty` per order), sesuai draft ticket saat itu. FE ngasih tau eksplisit (referensi PRD v1.2 "Cart in MVP scope" + ticket SKA-52) bahwa Checkout harus bisa kirim semua item Cart sekaligus dalam satu order/invoice. Dicek ke `docs/satuklik-api.yml` — kontrak juga emang udah nyebut `order_items[]`, cuma implementasi + draft ticket awal yang ketinggalan.

- **Schema**: migration baru `000003_multi_item_orders` — tabel `order_items` baru (one-to-many dari `orders`), data lama di-migrate masuk situ, kolom `product_id/product_name/unit_price/qty/subtotal` di `orders` didrop, diganti 1 kolom `total` (di-backfill dari SUM `order_items.subtotal`). `.down.sql` disediain tapi eksplisit lossy (rollback ambil 1 item pertama per order doang) — bukan buat dipakai di rollback data production real, cuma dev-safety-net.
- **Request body `POST /orders`**: `product_id` + `qty` tunggal → `items: [{product_id, qty}, ...]` (array, min 1 item). Validasi stok & keberadaan produk sekarang jalan buat SEMUA item dulu sebelum nulis apapun ke DB (all-or-nothing) — kalau satu item gagal (stok kurang/produk nggak ada), seluruh order batal, nggak ada partial order kesimpen.
- **Keputusan sadar — belum ada row locking**: validasi stok multi-item ini belum pake `SELECT ... FOR UPDATE`, jadi ada celah race condition kalau 2 checkout barengan ngerebutin stok terakhir yang sama. Diterima sebagai limitation di skala MVP, dicatat di sini biar keliatan pas nanti ada report double-sold.
- Response `GET /orders/:order_id` — `order_summary.items` sekarang array (dulu single object).
- `domain/order/webhook_test.go` (10 skenario) & `domain/payment/provider_test.go` nggak kesentuh perubahan ini — test double-nya cuma reference `OrderID`/`PaymentStatus`, bukan struktur item.

### Product & Admin Endpoints — Live (SKA-68, SKA-69, gap Product Customer-Facing)

FE ngetes SKA-52 dan nemu 4 endpoint yang belum ada/masih stub, ngeblok sisa ticket Sprint 2 (Product List, PDP, Admin Product Management, Admin Order Management). Dicek ke Linear: `admin/products` (SKA-68) dan `admin/orders` (SKA-69) udah ada tiketnya (assigned ke BE, status Todo) — tinggal dikerjain. `GET /products` publik ternyata **belum pernah ada tiketnya sama sekali** — gap perencanaan lagi, pola yang sama kayak `/auth/me` kemarin. Diputuskan langsung dikerjain tanpa bikin tiket baru dulu (SKA-52 udah ke-block, nunggu tiket baru cuma nambah delay).

- **`GET /products`** (publik, tanpa login): list ringkas — `product_id`, `thumbnail_url`, `name`, `price`.
- **`GET /products/:product_id`** (publik, tanpa login): detail — `product_id`, `images[]`, `name`, `price`, `description`, `stock_qty`.
  - **Catatan gap kontrak vs schema DB**: `docs/satuklik-api.yml` minta field `images` (array, buat galeri foto), tapi tabel `products` (dari SKA-12) cuma punya 1 kolom `image_url`. Diselesaikan dengan bungkus `image_url` jadi array 1 elemen di response (`images: [image_url]`) — bentuk response tetep sesuai kontrak tanpa perlu migration baru buat multi-image. Kalau ke depan produk beneran butuh multi-foto, itu perlu tabel `product_images` terpisah — bukan scope MVP sekarang.
  - Produk dengan `image_url = NULL` (belum diisi admin) di-fallback ke placeholder image di response, sesuai catatan kontrak "Null/kosong = pakai placeholder default di sisi customer."
- **`GET/POST/PUT/DELETE /admin/products`** (role `owner`, SKA-68): CRUD penuh, `DELETE` hard delete. Validasi `image_url` (kalau diisi, wajib `https://` + berakhiran `.jpg/.jpeg/.png/.webp`) jalan di service layer (bukan DB constraint), sesuai catatan yang emang udah ada di komentar migration SKA-12 dari awal.
- **`GET /admin/orders`** & **`PATCH /admin/orders/:order_id/status`** (role `owner`, SKA-69): list semua order (`created_at` DESC) dan update `fulfillment_status` doang — `payment_status` read-only di endpoint ini, cuma webhook Xendit yang boleh ubah. MVP sengaja nggak enforce urutan transisi status, Owner bebas pilih dari dropdown.
- **Seed data produk** (`000004_seed_products`): tabel `products` sebelumnya 0 rows, gak ada yang bisa dites FE. Seed 6 produk contoh, salah satunya sengaja `stock_qty = 0` + `image_url = NULL` buat nge-test state "habis stok" dan "placeholder image" di FE.
- `domain/product/service.go` ditambah (sebelumnya cuma ada `repository.go`) — nyamain pola arsitektur handler→service→repository yang udah dipakai `domain/order`, biar validasi (format `image_url`, field wajib) hidup di satu tempat yang testable, bukan nyebar di handler.
- `SKA-67` ("Checkout Live — Order Creation & Payment Webhook") dicek juga — scope-nya ternyata sama persis kayak yang udah dibangun & PASS di SKA-22/23 (Payment Sandbox). Satu sub-scope yang sempet keliatan gap: success metric-nya nyebut "webhook update → email masuk", tapi gak ada kode pengiriman email sama sekali di `ProcessWebhook`. Dicek ke SDK Xendit (`CreateInvoiceRequest.ShouldSendEmail`, default gak pernah di-set eksplisit di `xendit_provider.go`) — dan **dikonfirmasi manual**: email notifikasi pembayaran beneran masuk ke `payer_email` otomatis dari sisi Xendit begitu invoice lunas, tanpa kode tambahan apapun di BE. SKA-67 dinyatakan selesai, nanti tinggal di-link/di-Done-in pas PR dibuka — bukan kerjaan baru.

### CORS Middleware (laporan FE)

FE report: request dari `http://localhost:5173` ke `/auth/me` di-block browser (`No 'Access-Control-Allow-Origin' header`) walau BE proses request-nya sukses (200) — khas symptom CORS header nggak ada sama sekali di response, browser yang nolak nerusin ke JS.

- Tambah `middleware.CORSWithConfig` (Echo v4) di `cmd/api/main.go`, langsung setelah `middleware.Recover()`, sebelum semua route didaftarin.
- `AllowOrigins` di-set eksplisit ke `cfg.FrontendURL` — **bukan** wildcard `*`, karena `AllowCredentials: true` (cookie session butuh ini) dan spec CORS nggak ngizinin wildcard origin dibarengin credentials.
- `FrontendURL` default diganti dari `http://localhost:3000` ke **`http://localhost:5173`** (port asli Vite dev server FE).

### Auth Foundation — Perbaikan Alignment ke API Contract

Setelah SKA-14 (Auth Foundation) selesai, ketauan implementasinya nyimpang dari `docs/satuklik-api.yml` yang udah lebih dulu ada (ditulis sebelum SKA-16/17 dikerjain, tapi nggak sempet di-cross-check pas itu). Diperbaiki:

- Nama cookie: `session_token` → **`session`** (sesuai kontrak)
- `POST /auth/google/callback`: awalnya balikin JSON (`{email, role}`), sekarang **redirect ke FE** (`FRONTEND_URL`) — sesuai kontrak, karena ini browser full-page navigation, bukan AJAX call. Redirect ke `?error=oauth_failed` kalau gagal.
- `GET /auth/google/login`: nerima query param `redirect` opsional, di-passing sebagai OAuth `state`, dibaca lagi di callback buat nentuin tujuan redirect setelah login (`resolveRedirect` — nolak redirect ke `/admin/*` buat role non-`owner`, fallback ke default per role)
- Ditambah 2 endpoint yang ternyata udah ada di kontrak tapi kelewat di breakdown tiket SKA-15/16/17/18: **`GET /auth/me`** (cek status login, dipake FE buat prefill Checkout) dan **`POST /auth/logout`** (clear cookie)
- **Bug ketauan sekalian**: `pkg/middleware/auth.go` (`RequireRole`) masih baca cookie `session_token` walau handler udah ganti ke `session` — semua route ter-guard (`/admin/*`, `/orders`, `/auth/me`) sempet selalu 401 sampai ini kefix. Pelajaran: pas ganti nama sesuatu yang dipake lintas file, cek semua pemakainya, jangan cuma satu tempat.

Konfigurasi baru: `FRONTEND_URL` (default `http://localhost:3000`) di `.env` & `config/config.go`.

### Struktur Folder — direvisi jadi domain-first

Struktur awal (layer-first, sesuai draft ticket SKA-11) diganti total ikutin pola domain-first (`cmd/`, `config/`, `domain/<domain>/`, `pkg/`), hasil diskusi review PR #35 sama head division.

- `internal/config/config.go` → `config/config.go` (pindah ke top-level, sejajar `cmd/` dan `pkg/`)
- `internal/repository/postgres.go` → `pkg/database/database.go` — fungsi `NewPostgresConnection` diganti nama jadi `Connect`, biar konsisten sama konvensi penamaan yang dipake tim
- `internal/middlewares/` → `pkg/middleware/` (sekarang udah kepake beneran — isinya `RequireRole` dari SKA-18)
- `internal/delivery/http/` **dihapus total** — nggak ada layer setara ini di pola domain-first:
  - Health check (`/ping`) sekarang didaftarin langsung inline di `cmd/api/main.go`
  - Routing per domain didaftarin lewat `domain/<domain>/routes.go` masing-masing, dipanggil langsung dari `main.go` — bukan lewat router pusat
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
  product/    (model, repository - minimal, cuma GetByID)
  order/      (model, repository, service, handler, routes)
  payment/    (provider interface, xendit_provider)
migrations/
```

### Schema Database — disinkronin ke API Contract (`docs/satuklik-api.yml`)

Migration awal (`000001_init_schema.up.sql`, `000002_seed_owner.up.sql`) dari SKA-10 belum sinkron sama API contract yang di-merge belakangan (SKA-45). Diperbaiki:

- **`users`**: kolom `password` dihapus (auth cuma lewat Google OAuth, nggak ada local password); `google_id` ditambah, nullable (baru keisi pas login pertama); `role` dikasih `CHECK` constraint (`customer` | `owner`)
- **`products`**: ditambah `description`, `stock_qty` (rename dari `stock`), `image_url` (nullable, placeholder default kalau kosong)
- **`orders`**: `order_id` diganti dari `SERIAL` jadi `VARCHAR` (format `ORD-{timestamp}-{random}`, di-generate BE); `payment_status` dan `fulfillment_status` dipisah jadi 2 kolom (sebelumnya 1 kolom `status`) — `payment_status` cuma diubah webhook Xendit, `fulfillment_status` cuma diubah Admin Dashboard; ditambah snapshot `product_name` & `unit_price` (harga dikunci saat order dibuat); ditambah `paid_at` (nullable) buat guard idempotency webhook
- Seed owner (`000002_seed_owner.up.sql`) disesuaikan — insert cuma `email` + `role`, tanpa `password`
- Ditambahin migration `.down.sql` yang sebelumnya belum ada sama sekali (`000001_init_schema.down.sql`, `000002_seed_owner.down.sql`), udah ditest naik-turun bersih lewat `migrate ... up` / `down 1`

### Catatan Desain / Keputusan Pending

- **Timezone timestamp**: semua kolom waktu (`created_at`, `updated_at`, `paid_at`) pake tipe `TIMESTAMP` **tanpa** time zone, dan Postgres di container jalan default UTC. Jadi semua timestamp yang kesimpen itu UTC, BUKAN WIB. Ini belum dikonfirmasi eksplisit ke FE — kalau FE nampilin timestamp apa adanya tanpa convert `+7`, jam yang keliatan ke user bakal mundur 7 jam dari yang sebenernya. **Perlu disepakati sama FE/HD sebelum Admin Dashboard atau Order Confirmation nampilin timestamp ke user.**
- `state` param di `/auth/google/login` dipake buat redirect target, TAPI ini belum proteksi CSRF beneran (siapapun bisa kirim state sembarang, nggak ada verifikasi balik ke sesi asal). Belum di-fix di iterasi ini.
- `google_id` di row hasil seed (`owner@satuklik.com`) masih kosong — kolom itu cuma keisi otomatis buat user yang baru dibuat lewat OAuth, bukan yang udah ada duluan di DB.
- Email owner yang di-seed (`owner@satuklik.com`) masih placeholder — sebelum production, harus diganti jadi email Google asli yang dipakai owner Skalar.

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
- Payment Sandbox (SKA-19 + subtask SKA-20/21/22/23) juga dipisah jadi branch sendiri (`danishhputra05/ska-19-backend-payment-sandbox-xendit-integration`), numpuk di atas branch SKA-14 (bukan `main`) karena masih depend ke kode SKA-14 yang belum di-merge — nanti PR-nya di-base ke branch SKA-14 dulu, baru di-retarget ke `main` setelah SKA-14 kelar direview
- Ditemuin 2 gap perencanaan pas ngerjain SKA-16 dan SKA-22: endpoint `/auth/google/login`, `/auth/me`, `/auth/logout`, dan domain Product (baca-baca minimal) itu semua udah ada di `docs/satuklik-api.yml` tapi nggak pernah jadi subtask tersendiri di Linear. Ditangani langsung sebagai bagian dari scope tiket yang lagi jalan (bukan nunggu ticket baru dibikin), karena kalau enggak, endpoint yang udah didokumentasiin itu nggak akan pernah keimplementasi.
- Gap ke-3 di pola yang sama: `POST /orders` single-item (SKA-22) ternyata udah nyimpang dari `docs/satuklik-api.yml` (yang emang udah nyebut `order_items[]`) sejak awal — kelewat karena draft ticket SKA-22 sendiri nulisnya single-item. Baru ketauan pas FE ngerjain SKA-52 dan nabrak mismatch ini. Pola berulang: kontrak API lebih otoritatif/akurat dari draft ticket, jadi cross-check ke `docs/satuklik-api.yml` sebelum mulai implementasi domain baru sekarang jadi kebiasaan standar, bukan langkah opsional.
