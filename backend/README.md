# Backend Pengajuan Cuti

## Menjalankan seluruh aplikasi dengan Docker Compose

1. Salin `.env.example` menjadi `.env`, lalu ganti `DB_PASS` dan `JWT_SECRET`.
   Untuk deployment, atur `CORS_ORIGIN` ke origin frontend dan `DOCS_ORIGIN`
   ke origin Swagger UI. Jangan gunakan nilai contoh.
2. Dari direktori `backend`, jalankan:

   ```powershell
   docker compose --env-file .env up --build
   ```

Compose menunggu PostgreSQL sehat, menjalankan migrasi dan seeder, lalu
menjalankan seluruh layanan:

- Frontend: `http://localhost:3000`
- Backend API: `http://localhost:8080`
- Swagger UI: `http://localhost:8081`

Spesifikasi OpenAPI dimuat dari `docs/openapi.yaml`. PostgreSQL hanya di-bind ke
loopback host pada port `5433` secara default agar tidak berbenturan dengan
service lokal pada port `5432` dan tidak terbuka ke jaringan publik. Data
database dan lampiran disimpan pada named volume.

Health check API tersedia di `GET /healthz`. Swagger UI menggunakan URL API
lokal dari spesifikasi. Sebelum men-deploy dokumentasi ke internet, ubah URL
`servers` pada `docs/openapi.yaml` ke domain HTTPS API production. Gunakan
reverse proxy/hosting HTTPS untuk akses publik; jangan membagikan secret atau
data akun seed.

## Catatan aturan

- Role `1` adalah Admin Kepegawaian dan role `2` adalah Pegawai.
- Password awal akun hasil seeder sama dengan NIP; akun seeder ditujukan untuk
  pengembangan/pengujian, bukan deployment publik. Compose ini otomatis
  menjalankan seeder, jadi jangan gunakan konfigurasi/data seed bawaan untuk
  production.
- Tahun kuota pengajuan mengikuti tahun `tanggal_awal`. Pengajuan lintas tahun
  saat ini diizinkan dan seluruh hari dihitung pada tahun kuota tanggal awal.
- Lampiran Cuti Sakit harus PDF valid dan berukuran maksimal 2 MB.

## Pengujian

Jalankan unit test dengan `go test ./...`. Pengujian integrasi PostgreSQL
memerlukan `RUN_POSTGRES_INTEGRATION=1` dan variabel koneksi database
tersedia pada environment proses.
