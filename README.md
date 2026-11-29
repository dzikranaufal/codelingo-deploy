# CodeLingo

CodeLingo adalah aplikasi pembelajaran pemrograman dengan frontend
React + TypeScript dan backend Go. Repository ini berisi source code
frontend dan backend.

## Teknologi

-   **Frontend:** React, TypeScript, Vite
-   **Backend:** Go
-   **Database:** PostgreSQL (Supabase, dipakai bersama tim)
-   **ORM:** GORM

> Catatan: Sesuaikan bagian ini jika stack atau konfigurasi proyek
> berubah.

## Persiapan

Pastikan perangkat sudah memiliki:

-   [Git](https://git-scm.com/downloads)
-   [Node.js](https://nodejs.org/) (disarankan versi LTS)
-   [Go](https://go.dev/dl/)
-   VS Code (opsional)

Verifikasi instalasi melalui PowerShell:

``` powershell
git --version
node -v
npm -v
go version
```

## Mengambil project

### Clone pertama kali

``` powershell
git clone URL_REPOSITORY
cd codelingo
```

Ganti `URL_REPOSITORY` dengan URL repository GitHub CodeLingo.

### Jika project sudah pernah di-clone

``` powershell
cd codelingo
git switch main
git pull origin main
```

Jika memiliki perubahan lokal yang belum di-commit, simpan atau commit
terlebih dahulu sebelum melakukan pull. Jangan menghapus perubahan lokal
tanpa memastikan bahwa perubahan tersebut memang tidak diperlukan.

## Konfigurasi database

CodeLingo memakai satu database Supabase (PostgreSQL) yang dipakai bersama
seluruh developer. Tidak perlu menginstal database lokal. Baca juga
[panduan tim Supabase](docs/supabase-team-guide.md) sebelum mengubah skema
atau menjalankan perintah yang menulis data.

1.  Minta connection string **Session pooler** dari pengelola project
    (Supabase Dashboard > Connect > Session pooler). Kirim lewat kanal aman,
    jangan lewat repository.
2.  Salin `backend/.env.example` menjadi `backend/.env`, lalu isi
    `DATABASE_URL`, `JWT_SECRET`, dan variabel lain di dalamnya.

``` env
DATABASE_URL=postgresql://postgres.PROJECT_REF:PASSWORD@aws-0-REGION.pooler.supabase.com:5432/postgres
APP_TIMEZONE=Asia/Jakarta
SERVER_PORT=8080
JWT_SECRET=isi_dengan_secret_acak_minimal_32_karakter
```

Jangan commit atau mengunggah file `.env` yang berisi password, token,
atau secret. File tersebut sudah tercantum di `.gitignore`.

## Menjalankan backend

Buka terminal PowerShell:

``` powershell
cd backend
go mod download
go run ./cmd/server
```

Perintah `go run ./cmd/migrate` mengubah skema database **bersama**. Jalankan
hanya jika memang ada perubahan model dan sudah disepakati dengan tim
(lihat panduan tim Supabase).

Untuk membuat akun admin pertama (cukup sekali, oleh satu orang):

``` powershell
$env:ADMIN_USERNAME = "admin"
$env:ADMIN_EMAIL = "admin@example.com"
$env:ADMIN_PASSWORD = "minimal-8-karakter"
go run ./cmd/create-admin
```

Backend berjalan pada port yang ditentukan konfigurasi, misalnya
`http://localhost:8080`.

Biarkan terminal backend tetap berjalan.

## Menjalankan frontend

Buka terminal PowerShell baru dari root project:

``` powershell
cd frontend
npm install
npm run dev
```

Buka alamat yang ditampilkan Vite di terminal. Alamat default biasanya:

``` text
http://localhost:5173
```

## Urutan menjalankan aplikasi

1.  Pastikan `backend/.env` berisi `DATABASE_URL` Supabase yang benar.
2.  Jalankan server backend (migration hanya bila ada perubahan skema).
3.  Jalankan frontend dengan `npm run dev`.
4.  Buka alamat frontend dari terminal Vite.

Frontend dan backend perlu berjalan bersamaan selama pengembangan lokal.

## Mengambil update terbaru

Untuk memperbarui project dari branch `main`:

``` powershell
git switch main
git pull origin main
```

Jika dependency frontend berubah, jalankan kembali:

``` powershell
cd frontend
npm install
```

Jika terdapat perubahan migration database, ikuti instruksi migration
pada update tersebut sebelum menjalankan aplikasi.

## Workflow kontribusi

Kerjakan fitur pada branch masing-masing agar perubahan anggota kelompok
tidak saling menimpa.

``` powershell
git switch main
git pull origin main
git switch -c feature/nama-fitur
```

Setelah perubahan selesai:

``` powershell
git add .
git commit -m "feat: add nama fitur"
git push -u origin feature/nama-fitur
```

Selanjutnya, buat **Pull Request** di GitHub dari branch fitur menuju
`main`. Tunggu proses review dan persetujuan sebelum perubahan
digabungkan.

Contoh nama branch:

-   `feature/quest-improvement`
-   `fix/login-validation`
-   `docs/update-readme`

## Pemeriksaan sebelum mengirim perubahan

Backend:

``` powershell
cd backend
go test ./...
```

Frontend:

``` powershell
cd frontend
npm run build
```

Pastikan pengujian berhasil sebelum membuat Pull Request.

## Troubleshooting singkat

### Perintah `go` atau `npm` tidak dikenali

Pastikan Go atau Node.js sudah terinstal dan masuk ke PATH. Tutup lalu
buka kembali PowerShell setelah instalasi.

### Koneksi database gagal

Periksa `DATABASE_URL` pada `backend/.env`. Pastikan memakai string
**Session pooler** (host `...pooler.supabase.com`), bukan koneksi langsung
`db.<ref>.supabase.co`: koneksi langsung hanya IPv6 dan sering gagal di
jaringan yang hanya mendukung IPv4. Jika password mengandung karakter khusus
(`@ : / # ?`), ubah menjadi %-encoding. Jika memakai Transaction pooler
(port 6543), set `DB_SIMPLE_PROTOCOL=true`.

### Frontend tidak dapat terhubung ke backend

Pastikan backend aktif dan konfigurasi base URL/API pada frontend
mengarah ke alamat backend lokal yang benar.

### Ada perubahan lokal saat ingin pull

Periksa terlebih dahulu:

``` powershell
git status
```

Commit perubahan yang ingin disimpan atau gunakan stash jika memang
diperlukan. Jangan menjalankan perintah reset atau clean tanpa memahami
dampaknya.

## Fitur proyek

CodeLingo memiliki area fitur seperti:

-   Learning
-   Quest
-   Shop
-   Leaderboard
-   Admin Dashboard

Detail implementasi dan status fitur mengikuti source code terbaru pada
branch `main`.

------------------------------------------------------------------------

**Catatan untuk tim:** Panduan ini ditujukan untuk setup pengembangan
lokal di Windows menggunakan PowerShell. Periksa konfigurasi aktual
repository, khususnya file environment, port, dan migration, jika ada
perubahan pada project.

## Fitur profil, toko, dan sosial (migrasi wajib)

Dua tabel baru ditambahkan: `user_media` (foto profil dan banner) dan `follows`.
Setelah `git pull`, jalankan sekali (aman diulang, tidak menghapus data):

``` powershell
cd backend
go run ./cmd/migrate
```

Endpoint baru (semua butuh login kecuali media):

| Method | Path | Fungsi |
|---|---|---|
| POST / DELETE | `/api/v1/profile/avatar`, `/api/v1/profile/banner` | unggah (multipart, field `file`) atau hapus gambar. Foto maks. 2 MB, banner maks. 4 MB; JPEG/PNG/GIF/WebP |
| GET | `/api/v1/media/users/{username}/{avatar\|banner}` | menyajikan gambar (publik) |
| GET | `/api/v1/users/{username}` | profil publik + jumlah followers/following |
| POST / DELETE | `/api/v1/users/{username}/follow` | ikuti / berhenti mengikuti |
| GET | `/api/v1/users/{username}/followers`, `/following` | daftar |
| GET | `/api/v1/learning-path` | kini mengirim `paths`: semua path bahasa, urut `order_index` |

## Soal berkode, drag-and-drop, dan verifikasi email

**Urutan deploy (penting):** jalankan `go run ./cmd/migrate` SEBELUM server versi baru
berjalan. Migrasi menambah kolom `users.email_verified_at` dan tabel `email_tokens`, lalu
menandai semua akun lama sebagai terverifikasi (sekali saja, saat kolom pertama dibuat)
sehingga pengguna lama tetap bisa login. Server menolak start jika kolom itu belum ada.

Soal contoh drag-and-drop (hanya menambah, aman diulang, tidak menghapus apa pun):

``` powershell
cd backend
go run ./cmd/seed_dragfill
```

Format soal `dragfill` (admin API `POST /lessons/{id}/questions` dengan `"type": "dragfill"`):
`text` = kalimat soal, baris kosong, lalu kode dengan penanda `{{}}` untuk tiap slot.
`options` = potongan kode; yang `is_correct: true` diisikan ke slot 1, 2, 3 ... sesuai urutannya,
sisanya pengecoh.

Variabel lingkungan email: `RESEND_API_KEY`, `EMAIL_FROM`, `FRONTEND_URL`, `EMAIL_DEV_LOG`
(lihat `backend/.env.example`).

| Method | Path | Fungsi |
|---|---|---|
| POST | `/api/v1/auth/register` | membuat akun + kirim email verifikasi (tidak langsung login) |
| POST | `/api/v1/auth/verify-email` | `{token}` verifikasi, token sekali pakai, berlaku 24 jam |
| POST | `/api/v1/auth/resend-verification` | `{email}` kirim ulang (jeda 60 detik) |
| POST | `/api/v1/auth/forgot-password` | `{email}` kirim tautan reset (hanya email terdaftar dan terverifikasi) |
| POST | `/api/v1/auth/reset-password` | `{token, password}` token sekali pakai, berlaku 1 jam |
