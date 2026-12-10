# Frontend Pengajuan Cuti

Frontend menggunakan Next.js App Router, TypeScript, dan Tailwind CSS.

## Menjalankan lokal

```powershell
Copy-Item .env.example .env.local
$env:PATH = "C:\Program Files\nodejs;$env:PATH"
npm run dev
```

Jika Node.js sudah ada di `PATH`, baris kedua tidak diperlukan. Untuk pemasangan
pertama atau setelah perubahan dependency, jalankan `npm install`.

Buka `http://localhost:3000`. Pastikan backend berjalan di alamat yang diatur
pada `NEXT_PUBLIC_API_URL` dan `CORS_ORIGIN` backend mengizinkan origin frontend.

Endpoint dan bentuk data mengikuti kontrak backend pada
[`../backend/docs/openapi.yaml`](../backend/docs/openapi.yaml).
