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

### Kelas
- `POST /kelas` — Tambah kelas (admin / guru)
- `GET /kelas` — Daftar semua kelas (autentikasi diperlukan)
- `GET /kelas/:id` — Detail kelas
- `PUT /kelas/:id` — Update kelas (admin / guru)
- `DELETE /kelas/:id` — Hapus kelas (admin)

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

## Checklist Implementasi Backend

- [x] Setup project & install dependency
- [x] Koneksi database & auto-migrate (`sistem_absensi` di MySQL)
- [x] Model User, Kelas, Absensi
- [x] Endpoint Auth (register & login)
- [x] Endpoint Absensi (CRUD)
- [x] Endpoint Kelas (CRUD)
- [x] Endpoint User (admin)
- [x] JWT Middleware & CORS Middleware
- [x] Role-based access control
- [x] Verifikasi build (`go vet`, `go build`) & health check (`GET /`)

---

## Progress Integrasi Frontend (Flutter)

Repo Flutter lokal: `D:\flutter\attendance\junggle` (`DarkProgrammer66/absensi`)

- [x] Tambah dependency `http` dan `shared_preferences`
- [x] Buat `lib/config/api_config.dart` (`10.0.2.2:3000` untuk Android Emulator, `localhost:3000` untuk Web/Desktop)
- [x] Buat model `UserModel`, `KelasModel`, `AbsensiModel`
- [x] Buat `ApiClient`, `AuthService`, `KelasService`, `AbsensiService`
- [x] Sambungkan `SignUpScreen` ke `AuthService.register()` & `login()`
- [x] Sambungkan `SignInScreen` ke `AuthService.login()`
- [ ] Test end-to-end Sign Up & Sign In dengan backend aktif (`go run main.go`)
- [ ] Sambungkan `DashboardScreen`, `TeacherDashboardScreen`, `ManageAttendanceScreen`, dan `ProfileScreen` ke API
