# FinTrack API

API Go (Gin + GORM + SQLite) untuk [FinTrack Money](https://fintrack-money.netlify.app): autentikasi, dompet, transaksi, transfer, anggaran, target tabungan, tagihan rutin, insight, dan notifikasi push.

1. Salin `.env.example` menjadi `.env` dan isi kredensial SMTP.
2. `go run .` atau `go build -o fintrack-api.exe .`
3. Tes: `go test ./...`

`JWT_SECRET` dan kunci VAPID dibuat otomatis saat pertama kali berjalan.
