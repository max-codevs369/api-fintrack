# FinTrack API

API Go (Gin + GORM + SQLite) untuk [FinTrack Money](https://fintrack-money.netlify.app): autentikasi, dompet, transaksi, transfer, anggaran, target tabungan, tagihan rutin, insight, dan notifikasi push.

1. Salin `.env.example` menjadi `.env` dan isi kredensial SMTP.
2. `go run .` atau `go build -o fintrack-api.exe .`
3. Tes: `go test ./...`

`JWT_SECRET` dan kunci VAPID dibuat otomatis saat pertama kali berjalan.

## Deploy gratis (Render + Neon)

1. Buat database PostgreSQL di Neon, salin connection string-nya.
2. Pindahkan data lama: isi `DATABASE_URL` di `.env`, lalu `go run ./cmd/migrate -from auth.db`.
3. Di Render buat Web Service dari repo ini (runtime Docker, instance Free) dengan environment `DATABASE_URL` dan `SCHEDULER_MINUTES=30`.

Tanpa `DATABASE_URL`, API memakai SQLite (`DB_PATH`). Kunci login, kunci push, dan SMTP disimpan di tabel `settings` sehingga di Render cukup mengisi `DATABASE_URL`.
