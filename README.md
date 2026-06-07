# Jokes4Bapak Backend

Backend REST API untuk layanan koleksi jokes "bapak-bapak" berbahasa Indonesia, dibangun dengan **Go**, **Gin**, dan **PostgreSQL**. Menyediakan endpoint publik untuk menjelajahi jokes dan kategori, mencatat interaksi pengguna, menampilkan daftar trending otomatis berbasis cron job, serta endpoint admin yang dilindungi autentikasi JWT.

---

## Fitur Utama

- **Eksplorasi Jokes & Kategori** — Pagination, filter kategori, pencarian teks (`ILIKE`), joke acak (`random`), dan daftar kategori lengkap dengan jumlah jokes, emote, deskripsi, serta warna.
- **Pelacakan Interaksi Guest** — Mencatat interaksi (`view`, `ngakak`, `receh`, `apasih`, `share`) dengan proteksi duplikasi per kombinasi `(guest_id, id_joke, jenis_interaksi)`.
- **Agregasi Trending Otomatis** — Background cron job menghitung skor interaksi berkala dan menyajikannya dalam rentang `daily`, `weekly`, `monthly`, dan `all`.
- **Panel Admin Berbasis JWT** — Login admin dengan token JWT (`HS256`, masa berlaku 24 jam) untuk operasi CRUD jokes.
- **Keamanan & Keandalan Produksi** — Dilengkapi middleware `gin.Recovery()`, HTTP security headers (termasuk HSTS di production), CORS terkonfigurasi, IP-based rate limiter, structured logging dengan Zap, dan graceful shutdown.
- **Dokumentasi Swagger** — Antarmuka API interaktif tersedia pada endpoint `/swagger/index.html`.
- **Database Migration & Seeder** — Manajemen skema SQL dan data awal otomatis melalui `Makefile`.

---

## Tech Stack

| Komponen | Teknologi |
| :--- | :--- |
| Bahasa | Go 1.25 |
| Web Framework | [Gin](https://github.com/gin-gonic/gin) |
| Database & Driver | PostgreSQL + [pgx/v5](https://github.com/jackc/pgx) (`pgxpool`) |
| Autentikasi | [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt) |
| Scheduler / Cron | [robfig/cron/v3](https://github.com/robfig/cron) |
| Logging | [Uber Zap](https://github.com/uber-go/zap) |
| Rate Limiting | `golang.org/x/time/rate` |
| CORS | `github.com/gin-contrib/cors` |
| API Docs | [Swaggo / gin-swagger](https://github.com/swaggo/gin-swagger) |
| Testing | `testing` + [testify](https://github.com/stretchr/testify) |

---

## Struktur Proyek

```text
.
├── cmd/
│   ├── api/main.go             # Entry point server API, cron, middleware, dan graceful shutdown
│   └── seed/main.go            # Entry point CLI untuk seeding database
├── docs/                       # File dokumentasi Swagger (docs.go, swagger.json, swagger.yaml)
├── internal/
│   ├── config/config.go        # Loader konfigurasi dari environment / .env
│   ├── database/
│   │   ├── database.go         # Inisialisasi connection pool PostgreSQL (pgxpool)
│   │   ├── migrations/         # File migrasi SQL (up & down)
│   │   └── seed/seeder.go      # Seeder admin, kategori, jokes, interaksi, & daily stats
│   ├── jobs/
│   │   └── trending_job.go     # Cron job agregasi skor trending
│   ├── middleware/
│   │   ├── cors.go             # Konfigurasi CORS per environment
│   │   ├── middleware.go       # Middleware autentikasi JWT (BearerAuth)
│   │   ├── ratelimiter.go      # IP-based rate limiter + pembersihan visitor otomatis
│   │   └── security_headers.go # Security headers (CSP, X-Frame-Options, HSTS, dll.)
│   ├── modules/
│   │   ├── admin/              # Login admin & CRUD jokes terproteksi
│   │   ├── interaction/        # Pencatatan interaksi guest
│   │   ├── joke/               # Query jokes & kategori
│   │   └── trending/           # Endpoint jokes trending
│   ├── routes/routes.go        # Registrasi route API & Swagger
│   └── shared/
│       ├── auth/               # Generator token JWT
│       ├── logger/             # Setup logger Zap & Gin logger middleware
│       └── response/           # Helper standar JSON response & error
├── .env.example
├── Makefile
├── go.mod
└── go.sum
```

---

## Prasyarat

- **Go** `>= 1.25`
- **PostgreSQL**
- **[golang-migrate CLI](https://github.com/golang-migrate/migrate)** *(untuk menjalankan target migrasi di `Makefile`)*
- **[swag CLI](https://github.com/swaggo/swag)** *(opsional, hanya jika ingin me-regenerate dokumen Swagger)*

---

## Memulai (Getting Started)

### 1. Clone Repository

```bash
git clone https://github.com/AbiPasundan/jokes4bapak-backend.git
cd jokes4bapak-backend
```

### 2. Konfigurasi Environment

Salin file contoh environment lalu sesuaikan isinya:

```bash
cp .env.example .env
```

### 3. Migrasi Database

Pastikan database PostgreSQL sudah berjalan dan `DATABASE_URL` di `.env` valid, lalu jalankan migrasi:

```bash
make migrate-up
```

### 4. Seeding Database (Opsional)

Untuk mengisi data awal (user admin dari `.env`, 8 kategori bawaan beserta jokes, contoh interaksi, dan data statistik harian 7 hari terakhir):

```bash
make seed
```

> **Perhatian:** Seeder menjalankan `TRUNCATE ... RESTART IDENTITY CASCADE` pada seluruh tabel sebelum memasukkan data baru. Jangan dijalankan pada database produksi yang sudah berisi data aktif.

### 5. Menjalankan Server

Mode development:

```bash
make dev
# atau
go run cmd/api/main.go
```

Build binary untuk dijalankan secara langsung:

```bash
make build
./bin/api
```

---

## Konfigurasi Environment

| Variabel | Wajib | Default | Keterangan |
| :--- | :---: | :--- | :--- |
| `DATABASE_URL` | Ya | - | Connection string PostgreSQL |
| `JWT_SECRET` | Ya | - | Secret key untuk signing & verifikasi JWT |
| `ADMIN_USERNAME` | Ya | - | Username akun admin untuk login & seeder |
| `ADMIN_PASSWORD` | Ya | - | Password akun admin untuk login & seeder |
| `PORT` | Tidak | `3001` | Port HTTP server (`3003` pada `.env.example`) |
| `APP_ENV` | Tidak | `development` | `development` atau `production` (mengatur mode Gin, format log Zap, HSTS, CORS, dan host/scheme Swagger) |
| `APP_HOST` | Tidak | `localhost` | Hostname yang digunakan oleh konfigurasi dinamis Swagger |
| `CRON_INTERVAL` | Tidak | `*/5 * * * *` | Ekspresi cron untuk job agregasi trending |
| `RATE_LIMIT_RPS` | Tidak | `10` | Batas request per detik per IP (`20` pada `.env.example`) |
| `RATE_LIMIT_BURST` | Tidak | `20` | Kapasitas burst rate limiter per IP (`50` pada `.env.example`) |
| `ALLOWED_ORIGINS` | Tidak | Allow all *(dev)* | Daftar origin CORS dipisahkan koma; pada `APP_ENV=production` wildcard dinonaktifkan |
| `ALLOWED_METHODS` | Tidak | `GET,POST,PUT,PATCH,DELETE,HEAD,OPTIONS` | Daftar HTTP method CORS dipisahkan koma |
| `ALLOWED_HEADERS` | Tidak | `Origin,Content-Length,Content-Type,Authorization,Accept,X-Requested-With` | Daftar header CORS yang diizinkan dipisahkan koma |

---

## Perintah Makefile

| Perintah | Deskripsi |
| :--- | :--- |
| `make dev` / `make run` | Menjalankan server API secara langsung (`go run cmd/api/main.go`) |
| `make build` | Mengompilasi binary ke `bin/api` |
| `make migrate-up` | Menjalankan seluruh migrasi SQL ke atas |
| `make migrate-down` | Mengembalikan migrasi SQL ke bawah |
| `make migrate-force` | Memaksa versi migrasi ke versi `1` |
| `make migrate-create` | Membuat file migrasi SQL baru secara interaktif |
| `make seed` | Menjalankan database seeder (`go run cmd/seed/main.go`) |
| `make swaggo` | Memperbarui file dokumentasi Swagger (`swag init -g cmd/api/main.go`) |

---

## Dokumentasi API

Setelah server berjalan, dokumentasi interaktif Swagger UI dapat diakses di:

```text
http://localhost:<PORT>/swagger/index.html
```

Semua endpoint API berada di bawah prefix `/api`.

### Jokes & Kategori (Publik)

| Method | Endpoint | Deskripsi | Query / Path Param |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/jokes` | Daftar jokes dengan pagination & filter | `page` (default `1`), `limit` (default `10`), `category`, `search` |
| `GET` | `/api/jokes/random` | Mengambil satu joke secara acak | - |
| `GET` | `/api/jokes/:id` | Mengambil detail joke berdasarkan ID | `id` (int) |
| `GET` | `/api/jokes/categories/:id` | Mengambil semua joke dalam satu kategori | `id` (string ID kategori) |
| `GET` | `/api/categories` | Daftar semua kategori beserta `total_jokes` | - |

### Interaksi (Publik)

| Method | Endpoint | Deskripsi | Request Body |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/interactions` | Mencatat interaksi guest terhadap sebuah joke | `{"id_joke": 1, "guest_id": "guest_123", "jenis": "ngakak"}` |

Nilai `jenis` yang valid: `view`, `ngakak`, `receh`, `apasih`, `share`. Setiap kombinasi `(guest_id, id_joke, jenis)` hanya dapat dikirim satu kali.

### Trending (Publik)

| Method | Endpoint | Deskripsi | Query Param |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/trending` | Daftar maksimal 100 jokes dengan skor tertinggi | `type` (wajib): `daily`, `weekly`, `monthly`, atau `all` |

### Admin

| Method | Endpoint | Auth | Deskripsi | Request Body |
| :--- | :--- | :---: | :--- | :--- |
| `POST` | `/api/admin/login` | Publik | Autentikasi admin untuk mendapatkan JWT token | `{"username": "...", "password": "..."}` |
| `POST` | `/api/admin/jokes` | Bearer JWT | Menambahkan joke baru | `{"konten_joke": "...", "id_kategori": "..."}` |
| `PUT` | `/api/admin/jokes/:id` | Bearer JWT | Memperbarui isi atau kategori joke | `{"konten_joke": "...", "id_kategori": "..."}` |
| `DELETE` | `/api/admin/jokes/:id` | Bearer JWT | Menghapus joke berdasarkan ID | - |

Sertakan header berikut untuk mengakses endpoint admin yang terproteksi:

```text
Authorization: Bearer <token>
```

---

## Skema Database & Agregasi Trending

Migrasi awal (`internal/database/migrations/000001_init.up.sql`) mendefinisikan 5 tabel utama dan 1 tipe enum (`jenis_interaksi`):

- `admin` — Menyimpan kredensial admin (`id_admin`, `username`, `password_hash`, `created_at`).
- `category` — Menyimpan kategori joke (`id_kategori`, `nama_kategori`, `emote`, `description`, `color`, `created_at`).
- `joke` — Menyimpan konten joke yang berelasi ke `category`.
- `joke_interaction` — Menyimpan interaksi unik per `(guest_id, id_joke, jenis_interaksi)`.
- `joke_stats_daily` — Menyimpan agregasi harian (`total_view`, `total_reaction`, `total_share`, `score`) per `(id_joke, tanggal)`.

Cron job `AggregateTrending` di `internal/jobs/trending_job.go` berjalan sesuai `CRON_INTERVAL` (default setiap 5 menit), memproses interaksi dalam 5 menit terakhir, dan menghitung skor trending dengan rumus:

$$\text{score} = (\text{total\_view} \times 1) + (\text{total\_reaction} \times 5) + (\text{total\_share} \times 10)$$

*(Kategori `ngakak`, `receh`, dan `apasih` dihitung sebagai `total_reaction`.)*

---

## Pengujian

Unit test tersedia pada modul `interaction` dan `trending` (`service_test.go`). Untuk menjalankan seluruh pengujian:

```bash
go test ./...
```
