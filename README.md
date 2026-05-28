# Football Team Management API

Aplikasi REST API sederhana untuk mengelola tim sepak bola amatir, dibangun menggunakan Golang, Gin, dan GORM (SQLite).

## Fitur
- **Autentikasi**: JWT Token untuk mengamankan API (Register/Login).
- **Manajemen Tim**: CRUD untuk data tim sepakbola (Soft Delete).
- **Manajemen Pemain**: CRUD untuk data pemain dengan validasi nomor punggung unik dalam satu tim (Soft Delete).
- **Penjadwalan Pertandingan**: Menambahkan jadwal pertandingan antar tim.
- **Pelaporan Hasil Pertandingan**: Melaporkan skor akhir dan pencetak gol, yang otomatis menentukan status pertandingan (HOME_WIN, AWAY_WIN, DRAW).
- **Report & Klasemen**: Menampilkan laporan pertandingan beserta data pencetak gol terbanyak per pertandingan, serta akumulasi kemenangan tiap tim hingga pertandingan tersebut selesai.

## Struktur Direktori & File
Sistem ini menggunakan Clean Architecture sederhana:
```
├── config/
│   └── database.go           # Setup koneksi dan AutoMigrate SQLite
├── controllers/
│   ├── auth_controller.go    # Login & Register
│   ├── match_controller.go   # CRUD Jadwal & Report Pertandingan
│   ├── player_controller.go  # CRUD Pemain
│   ├── report_controller.go  # Rekapitulasi Data Pertandingan
│   └── team_controller.go    # CRUD Tim
├── middleware/
│   ├── auth_middleware.go    # Validasi Header JWT
│   └── rate_limiter.go       # Rate Limiter IP-based implementation
├── models/
│   ├── goal.go
│   ├── match.go
│   ├── player.go
│   ├── team.go
│   └── user.go
├── repositories/
│   ├── match_repository.go   # Query db menggunakan Transaction (Tx)
│   ├── player_repository.go
│   ├── team_repository.go
│   └── user_repository.go
├── routes/
│   └── routes.go             # Registry semua endpoint
├── main.go                   # App Entry point
├── README.md                 # Dokumentasi cara setup dan menjalankan 
├── go.mod
└── go.sum
```

## Persiapan
1. Pastikan Anda telah menginstal [Go](https://golang.org/doc/install) (versi >= 1.20 disarankan).
2. Clone repositori ini atau ekstrak folder test ke direktori Anda.
3. Jalankan perintah instalasi dependency:
   ```sh
   go mod tidy
   ```

## Menjalankan Aplikasi
Jalankan perintah berikut pada terminal:
```sh
cp .env.example .env
go run main.go
```
Aplikasi akan otomatis:
1. Membuat file database SQLite bernama `test.db` jika belum ada.
2. Melakukan automigrate struktur tabel.
3. Berjalan di port `8080`.

## Dokumentasi API

Proyek ini telah dilengkapi dengan dokumentasi API interaktif menggunakan **Swagger**.
Setelah aplikasi berjalan (`go run main.go`), Anda dapat mengakses dokumentasi lengkap dan melakukan pengujian *endpoint* langsung melalui browser pada tautan berikut:
👉 **[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)**

> **Catatan Autentikasi:** 
> Untuk menguji *endpoint* yang diproteksi melalui Swagger, lakukan registrasi & login melalui UI tersebut untuk mendapatkan token. Lalu klik tombol **Authorize** di atas halaman dan masukkan token Anda dengan format: `Bearer <token_anda>`.

---

### Rangkuman Rute Manual
Header untuk endpoint yang diproteksi jika menggunakan Postman/cURL:
`Authorization: Bearer <token_anda>`

### Autentikasi
- `POST /api/register` (body: `{"username": "admin", "password": "password"}`)
- `POST /api/login` (body: `{"username": "admin", "password": "password"}`) - *Returns Token*

### Tim (Protected)
- `GET /api/teams`
- `GET /api/teams/:id`
- `POST /api/teams` (body: `{"name":"Tim A", "logo":"", "founded_year":2020, "base_address":"Jl. A", "base_city":"Jakarta"}`)
- `PUT /api/teams/:id`
- `DELETE /api/teams/:id`

### Pemain (Protected)
- `GET /api/players` (query params optional: `?team_id=c0469be0-e997-463e-8a5c-45391a512af9`)
- `GET /api/players/:id`
- `POST /api/players` (body: `{"team_id":"c0469be0-e997-463e-8a5c-45391a512af9", "name":"Budi", "height":170, "weight":65, "position":"penyerang", "jersey_number":10}`)
- `PUT /api/players/:id`
- `DELETE /api/players/:id`

### Pertandingan & Report (Protected)
- `POST /api/matches` (body: `{"home_team_id":"c0469be0-e997-463e-8a5c-45391a512af9", "away_team_id":"02e9ba7f-0822-456e-a1de-792eab2e7a5a", "match_date":"2023-10-15", "match_time":"15:00"}`)
- `GET /api/matches`
- `POST /api/matches/:id/report` (body: `{"home_score":2, "away_score":1, "goals":[{"player_id":"ee256b91-1d1b-4ecc-9273-58f5f5cc97fb", "minute":15}, {"player_id":"ee256b91-1d1b-4ecc-9273-58f5f5cc97fb", "minute":89}]}`)
- `GET /api/reports/matches` (Menampilkan hasil rekapitulasi pertandingan yang telah dilaporkan)
