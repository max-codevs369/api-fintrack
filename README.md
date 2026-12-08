# FinTrack API

API Go (Gin + GORM + SQLite) untuk [FinTrack Money](https://fintrack-money.netlify.app): autentikasi, dompet, transaksi, transfer, anggaran, target tabungan, tagihan rutin, insight, dan notifikasi push.

1. Salin `.env.example` menjadi `.env` dan isi kredensial SMTP.
2. `go run .` atau `go build -o fintrack-api.exe .`
3. Tes: `go test ./...`

`JWT_SECRET` dan kunci VAPID dibuat otomatis saat pertama kali berjalan.

## Deploy (VPS + Neon)

Produksi berjalan di VPS sebagai service systemd `fintrack-api` (port 8090 di balik nginx, https://fintrack-api.mibersduoanam.my.id) dengan database PostgreSQL Neon.

- Perbarui API: `powershell -ExecutionPolicy Bypass -File deploy/deploy.ps1`
- Konfigurasi server ada di `/opt/fintrack-api/env` (`DATABASE_URL`, SMTP, `PORT=8090`).
- Pindahkan data SQLite lama: isi `DATABASE_URL` di `.env`, lalu `go run ./cmd/migrate -from auth.db`.

Tanpa `DATABASE_URL`, API memakai SQLite (`DB_PATH`). Kunci login, kunci push, dan SMTP disimpan di tabel `settings`.

## Lisensi

Kode ini dirilis dengan [Lisensi MIT](LICENSE). Kamu bebas memakai, mengubah, dan membagikannya, asal pemberitahuan hak cipta di file `LICENSE` tetap disertakan.
