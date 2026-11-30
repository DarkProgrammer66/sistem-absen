# Planning: Sistem Absensi — Go + Fiber + GORM + MySQL

## Overview

Buat project REST API untuk sistem absensi menggunakan:
- **Language:** Go (Golang)
- **Framework:** [Fiber](https://gofiber.io/)
- **ORM:** [GORM](https://gorm.io/)
- **Database:** MySQL

---

## 1. Setup Project

- Inisialisasi Go module baru (`go mod init`)
- Install dependency: `fiber`, `gorm`, driver MySQL (`gorm.io/driver/mysql`), dan `godotenv` untuk env
- Buat struktur folder project:
  ```
  sistem-absensi/
  ├── main.go
  ├── .env
  ├── config/
  ├── models/
  ├── handlers/
  ├── routes/
  └── middleware/
  ```

---

## 2. Konfigurasi Database

- Buat file `.env` untuk menyimpan kredensial database (host, port, user, password, nama DB)
- Buat fungsi koneksi database di folder `config/` menggunakan GORM + driver MySQL
- Jalankan auto-migrate saat aplikasi start

---

## 3. Models

Buat minimal 3 model/tabel:

### `User`
- ID, nama, email, password, role (admin / siswa / guru), timestamps

### `Kelas`
- ID, nama kelas, timestamps

### `Absensi`
- ID, user_id (FK), kelas_id (FK), tanggal, status (hadir / izin / sakit / alpha), timestamps

---

## 4. Fitur & Endpoint API

### Auth
- `POST /auth/register` — Daftarkan user baru
- `POST /auth/login` — Login, kembalikan JWT token

### Absensi
- `POST /absensi` — Tambah data absensi (autentikasi diperlukan)
- `GET /absensi` — Lihat semua absensi (bisa filter by tanggal / kelas)
- `GET /absensi/:id` — Detail absensi
- `PUT /absensi/:id` — Update status absensi
- `DELETE /absensi/:id` — Hapus data absensi

### User (Admin only)
- `GET /users` — Daftar semua user
- `GET /users/:id` — Detail user
- `PUT /users/:id` — Update data user
- `DELETE /users/:id` — Hapus user

---

## 5. Middleware

- **JWT Auth Middleware** — Proteksi endpoint yang butuh login
- **Role Middleware** — Batasi akses berdasarkan role (admin vs siswa/guru)

---

## 6. Response Format

Semua response menggunakan format JSON standar:
```json
{
  "success": true,
  "message": "...",
  "data": { ... }
}
```

---

## 7. Hal yang Perlu Diperhatikan

- Gunakan `bcrypt` untuk hash password
- Gunakan `golang-jwt/jwt` untuk token JWT
- Validasi input dasar di setiap endpoint
- Pisahkan logic ke handler, bukan di route langsung

---

## Checklist Implementasi

- [ ] Setup project & install dependency
- [ ] Koneksi database & auto-migrate
- [ ] Model User, Kelas, Absensi
- [ ] Endpoint Auth (register & login)
- [ ] Endpoint Absensi (CRUD)
- [ ] Endpoint User (admin)
- [ ] JWT Middleware
- [ ] Role-based access control
- [ ] Testing manual dengan Postman / curl
