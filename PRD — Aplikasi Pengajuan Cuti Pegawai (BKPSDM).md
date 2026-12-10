# PRD — Aplikasi Pengajuan Cuti Pegawai (BKPSDM)

Disusun dari Soal Tes Praktik Fullstack Web Developer (2026) Versi 2, Diskominfo Kota Yogyakarta · Waktu pengerjaan 08.00–12.00 (4 jam)

## 1. Ringkasan Produk

Aplikasi web untuk mengelola pengajuan cuti pegawai di seluruh OPD Pemerintah Kota Yogyakarta. Pegawai mengajukan cuti secara mandiri, Admin Kepegawaian OPD memverifikasi (setuju/tolak), dan sistem menghitung jumlah hari serta sisa kuota secara otomatis sesuai aturan tiap jenis cuti. Seluruh data dibatasi per OPD.

**Tujuan utama:**

1. Menghitung jumlah hari cuti secara akurat (hari kerja vs hari kalender).
2. Memotong kuota secara tepat hanya saat pengajuan disetujui, termasuk aturan khusus Cuti Besar yang menonaktifkan Cuti Tahunan.
3. Menjamin keamanan akses berbasis role dan OPD.
4. Dapat dijalankan dengan satu perintah `docker compose up`.

## 2. Teknologi

| Lapisan | Pilihan |
| --- | --- |
| Backend | Golang (Gin, Fiber, Echo, Chi, atau net/http) |
| Frontend | Next.js (boleh Tailwind CSS, Ant Design, MUI, Bootstrap, atau template UI) |
| Database | PostgreSQL atau MySQL/MariaDB |
| Dokumentasi API | Postman Collection (.json) atau Swagger/OpenAPI |
| Deployment | Dockerfile (Backend & Frontend) + docker-compose.yml (BE, FE, DB, migration, seeder) |

Rekomendasi agar cepat dalam 4 jam: Gin + GORM atau sqlx, PostgreSQL, golang-migrate atau migrasi SQL saat startup, Next.js App Router + Tailwind atau Ant Design, swaggo untuk Swagger.

## 3. Pengguna & Hak Akses

| Role | Kode | Hak Akses |
| --- | --- | --- |
| Admin Kepegawaian (Admin OPD) | 1 | CRUD data pegawai di OPD-nya; mengajukan cuti (untuk diri sendiri atau pegawai OPD-nya); memverifikasi (Setuju/Tolak) cuti pegawai di OPD-nya; menghapus pengajuan cuti; melihat seluruh laporan cuti di OPD-nya |
| Pegawai | 2 | Mengajukan cuti untuk dirinya sendiri; mengedit pengajuan selama belum diverifikasi; melihat laporan cuti miliknya sendiri |

**Aturan scoping:** Pegawai hanya bisa mengajukan dan melihat datanya sendiri. Admin hanya bisa mengelola, memverifikasi, dan melihat data pegawai di OPD-nya sendiri. Scoping wajib ditegakkan di Backend (bukan hanya disembunyikan di Frontend).

## 4. Alur Proses Bisnis

1. **Login (JWT)** dengan NIP & password → sistem membaca role dan OPD.
2. **Master Data Pegawai** (khusus Admin OPD): CRUD pegawai OPD-nya. Bonus: Export PDF.
3. **Form Pengajuan Cuti** (semua role): hitung hari otomatis + cek kuota, lampiran PDF ≤ 2 MB khusus Cuti Sakit. Status awal: 1 (PENGAJUAN).
4. **Verifikasi Admin OPD**: preview lampiran PDF, Setujui/Tolak. Edit hanya saat status 1.
5. Hasil verifikasi:
   - **Setuju → Status 2 (DISETUJUI):** kuota berkurang, final (tidak bisa diedit/dihapus).
   - **Tolak → Status 3 (DITOLAK):** kuota tetap, dapat dihapus Admin OPD.
6. **Laporan & Filter Cuti**: Admin melihat semua pegawai satu OPD; Pegawai hanya data pribadi. Filter rentang tanggal, jenis cuti, status verifikasi, dan preview lampiran PDF.

**Transisi status yang valid:**

| Dari | Aksi | Ke | Pelaku |
| --- | --- | --- | --- |
| (baru) | Submit | 1 PENGAJUAN | Pegawai / Admin |
| 1 | Edit | 1 | Pemilik pengajuan / Admin OPD |
| 1 | Setujui | 2 DISETUJUI | Admin OPD |
| 1 | Tolak | 3 DITOLAK | Admin OPD |
| 1 atau 3 | Hapus | (terhapus) | Admin OPD |
| 2 | apa pun | ditolak (final) | — |

## 5. Data Referensi (Seeder)

### 5.1 Master Jenis Cuti

| Kode | Nama Cuti | Kuota Tahunan | Potong Kuota | Hitung Hari | Syarat Khusus |
| --- | --- | --- | --- | --- | --- |
| CT | Cuti Tahunan | 12 | Ya | Hari kerja (Sen–Jum) | — |
| CS | Cuti Sakit | Tanpa batas | Tidak | Hari kalender | Wajib PDF maks 2 MB |
| CAP | Cuti Alasan Penting | Tanpa batas | Tidak | Hari kerja (Sen–Jum) | — |
| CB | Cuti Besar | 40 | Ya | Hari kerja (Sen–Jum) | Jika diambil, CT tahun berjalan nonaktif |
| CM | Cuti Melahirkan | 90 | Ya | Hari kalender | — |

### 5.2 Master Status, Role & OPD

- **Status pengajuan:** 1 = PENGAJUAN, 2 = DISETUJUI, 3 = DITOLAK
- **Role:** 1 = Admin Kepegawaian, 2 = Pegawai
- **OPD:** 145 = Dinas Komunikasi Informatika dan Persandian; 147 = Dinas Kesehatan; 164 = Dinas Pendidikan Pemuda dan Olahraga; 159 = Dinas Pemadam Kebakaran dan Penyelamatan

### 5.3 Data Awal Pegawai

Login: username dan password awal = NIP masing-masing (password disimpan dalam bentuk hash bcrypt).

| NIP | Nama | OPD | Role | CT Terpakai | Sisa CT |
| --- | --- | --- | --- | --- | --- |
| 199401302019021001 | JOKO ANWAR | 145 | 1 | 5 | 7 |
| 199110312019021003 | ROBY DARWIS | 145 | 2 | 0 | 12 |
| 199309062011011001 | ROCKY PUTIRAY | 145 | 2 | 2 | 10 |
| 199011192019021002 | SAMSUL BAHRI | 145 | 2 | 10 | 2 |
| 199704122015032001 | TIKA PUTRI | 145 | 2 | 8 | 4 |
| 199201182016041006 | DINA LARASATI | 145 | 2 | 5 | 7 |
| 199405212019021005 | BRAHIM RABAJ | 145 | 2 | 1 | 11 |
| 199410282010011003 | SUTIKNO | 147 | 1 | 1 | 11 |
| 199710042019021001 | CANDRA AJI | 147 | 2 | 5 | 7 |
| 199905272019032011 | SITI ROHANA | 164 | 1 | 8 | 4 |
| 199202062020122017 | MAHMUD | 164 | 2 | 12 | 0 |
| 199508172020121001 | AGUS SANTOSO | 159 | 1 | 3 | 9 |
| 199603122021012002 | RINA WIJAYA | 159 | 2 | 0 | 12 |

Catatan: kolom Sisa CT adalah hasil hitung (12 − terpakai), bukan kolom seeder. Cocokkan ejaan nama dengan lembar soal asli saat menulis seeder.

## 6. Aturan Bisnis Inti

### 6.1 Perhitungan Jumlah Hari

- **CS dan CM:** hari kalender, inklusif (tanggal awal dan akhir ikut dihitung).
- **CT, CAP, dan CB:** hari kerja Senin–Jumat, inklusif. Hari libur nasional diabaikan (tidak perlu tabel libur).
- Tolak pengajuan jika `tanggal_akhir < tanggal_awal` atau jumlah hari = 0 (misalnya CT yang hanya mencakup Sabtu–Minggu).
- Jumlah hari dihitung ulang di Backend; nilai dari Frontend hanya untuk tampilan.

Pseudocode:

```go
func HitungHari(awal, akhir time.Time, mode string) (int, error) {
    if akhir.Before(awal) { return 0, ErrTanggalTidakValid }
    n := 0
    for d := awal; !d.After(akhir); d = d.AddDate(0, 0, 1) {
        if mode == "KALENDER" || (d.Weekday() != time.Saturday && d.Weekday() != time.Sunday) {
            n++
        }
    }
    if n == 0 { return 0, ErrJumlahHariNol }
    return n, nil
}
```

### 6.2 Kuota, Pengurangan & Aturan Cuti Besar

- **Sisa kuota = kuota\_tahunan − terpakai** pada tahun berjalan.
- **Terpakai CT** = nilai awal di tabel pegawai (seeder) + total jumlah\_hari pengajuan CT berstatus 2 pada tahun berjalan.
- **Terpakai CB / CM** = total jumlah\_hari pengajuan berstatus 2 untuk jenis tersebut pada tahun berjalan.
- **CS dan CAP** tidak memotong kuota (tanpa batas).
- **Saat pengajuan (status 1):** validasi `jumlah_hari <= sisa_kuota`. Kuota belum dipotong.
- **Saat disetujui (status 2):** cek ulang sisa kuota sebelum menyetujui; jika tidak cukup → 422. Kuota baru berkurang di sini.
- **Saat ditolak (status 3):** kuota tidak berubah.
- **Aturan CB menonaktifkan CT:** jika pegawai punya CB berstatus 2 pada tahun berjalan, sisa CT tahun itu otomatis 0 (hangus/nonaktif, walaupun sebelumnya masih ada sisa). Pengajuan maupun persetujuan CT pada tahun itu wajib ditolak Backend dengan **422 Unprocessable Entity**. Di Frontend, opsi CT tampil **disabled** dengan sisa kuota 0. Hak CT kembali normal (12 hari) pada tahun berikutnya.

Pseudocode sisa kuota:

```go
func SisaKuota(p Pegawai, jenis JenisCuti, tahun int) *int {
    if !jenis.PotongKuota { return nil } // tanpa batas
    if jenis.Kode == "CT" && AdaCBDisetujui(p.ID, tahun) { return ptr(0) }
    terpakai := SumDisetujui(p.ID, jenis.Kode, tahun)
    if jenis.Kode == "CT" { terpakai += p.CTTerpakaiAwal }
    return ptr(max(0, *jenis.KuotaTahunan - terpakai))
}
```

### 6.3 Edit, Hapus & Lampiran

- **Edit** hanya diperbolehkan saat status 1 (PENGAJUAN). Validasi hari, kuota, dan lampiran diulang saat edit.
- **Hapus** hanya untuk Admin Kepegawaian, dan hanya untuk status 1 atau 3. Pengajuan berstatus 2 bersifat final.
- **Khusus CS:** wajib upload lampiran PDF maksimal 2 MB. Validasi di Frontend dan Backend (cek ukuran, ekstensi, dan MIME/magic bytes `%PDF`). Untuk jenis selain CS, lampiran tidak ditampilkan/diabaikan.

### 6.4 Keamanan & Scoping OPD

- Autentikasi JWT (Bearer token); claims minimal: `sub` (id pegawai), `nip`, `role`, `kode_opd`, `exp`.
- Password di-hash di database (bcrypt).
- Middleware: `AuthRequired` dan `RoleRequired(1)`.
- Setiap query untuk Admin difilter `kode_opd = claims.kode_opd`; untuk Pegawai difilter `pegawai_id = claims.sub`. Akses lintas OPD atau milik orang lain dikembalikan 404 (agar tidak membocorkan keberadaan data) atau 403.

## 7. Kebutuhan Fungsional — Frontend

### 7.1 Login & Layout Utama

- Form login: NIP & password, dengan pesan error yang jelas.
- Setelah login: profil user (nama, NIP, role, OPD) dan tombol logout di pojok kanan atas.
- Sidebar kiri dinamis sesuai role:
  - Admin: Dashboard, Master Pegawai, Pengajuan Cuti, Verifikasi Cuti, Laporan Cuti.
  - Pegawai: Dashboard, Pengajuan Cuti, Laporan Cuti.
- Route guard: halaman khusus Admin tidak dapat diakses Pegawai; token kedaluwarsa mengarahkan ke login.

### 7.2 Master Data Pegawai (khusus Admin OPD)

- Tabel pegawai di OPD Admin: NIP, Nama, OPD, Role, Sisa Kuota CT.
- Fitur Tambah, Edit, Detail, dan Hapus (dengan dialog konfirmasi).
- OPD terisi otomatis sesuai OPD admin dan tidak bisa diubah. Password awal pegawai baru = NIP.
- Validasi: NIP 18 digit angka dan unik, nama wajib, role 1/2, CT terpakai 0–12.
- Bonus: tombol Cetak/Export PDF daftar pegawai.

### 7.3 Pengajuan Cuti (Admin & Pegawai)

Field form:

| Field | Perilaku |
| --- | --- |
| OPD | Otomatis sesuai user, read-only |
| Pegawai | Pegawai: terkunci ke diri sendiri. Admin: dropdown pegawai OPD-nya |
| Jenis Cuti | Dropdown + info sisa kuota ("tanpa batas" untuk CS/CAP). CT disabled dengan sisa 0 jika CB sudah disetujui tahun ini |
| Tanggal Awal & Akhir | Date picker; jumlah hari otomatis dihitung dan ditampilkan sesuai jenis |
| Lampiran PDF | Muncul dan wajib hanya untuk CS; maks 2 MB |
| Tombol Submit | Disabled bila validasi gagal; tampilkan pesan sukses/error |

- Daftar pengajuan dengan tombol **Edit** (hanya saat status PENGAJUAN) dan **Hapus** (khusus Admin, status 1/3).
- Peringatan di form jika jumlah hari melebihi sisa kuota atau bernilai 0.

### 7.4 Verifikasi Cuti (khusus Admin OPD)

- Daftar pengajuan cuti di OPD Admin dengan filter Pegawai, Jenis Cuti, dan Status (default: PENGAJUAN).
- Tombol Preview Lampiran PDF (khusus CS) yang membuka viewer PDF (modal/iframe).
- Tombol Setujui / Tolak dengan dialog konfirmasi; tampilkan sisa kuota pegawai saat verifikasi.

### 7.5 Laporan Cuti (Admin & Pegawai)

- Kolom: NIP, Nama, OPD, Jenis Cuti, Tanggal Awal–Akhir, Jumlah Hari, Status, Preview Lampiran.
- Filter: rentang tanggal, jenis cuti, status verifikasi; filter pegawai khusus Admin.
- Status ditampilkan sebagai badge berwarna (PENGAJUAN kuning, DISETUJUI hijau, DITOLAK merah).

## 8. Kebutuhan Fungsional — REST API (Golang)

Format respons standar:

```json
{ "success": true, "message": "OK", "data": {}, "errors": null }
```

### 8.1 Daftar Endpoint Wajib

| Modul | Endpoint | Akses | Keterangan |
| --- | --- | --- | --- |
| Auth | POST /api/auth/login | Publik | Login, mengembalikan JWT + data user |
| Auth | GET /api/auth/me | Semua role | Profil user + sisa kuota per jenis cuti |
| Master | GET /api/opd | Semua role | Data referensi OPD |
| Master | GET /api/jenis-cuti | Semua role | Data referensi jenis cuti |
| Pegawai | GET, POST /api/pegawai; GET, PUT, DELETE /api/pegawai/{id} | Admin | CRUD pegawai di OPD admin |
| Pengajuan & Laporan | GET, POST /api/cuti; GET, PUT, DELETE /api/cuti/{id} | Semua role (DELETE: Admin) | Pengajuan multipart/form-data, filter laporan, edit/hapus |
| Lampiran | GET /api/cuti/{id}/lampiran | Semua role (sesuai scoping) | Preview (inline) / unduh lampiran PDF |
| Verifikasi | PATCH /api/cuti/{id}/verifikasi | Admin | Setujui (2) / Tolak (3) |

### 8.2 Detail Endpoint

**POST /api/auth/login**

- Body: `{ "nip": "199401302019021001", "password": "199401302019021001" }`
- 200: `{ token, user: { id, nip, nama, role, opd: { kode, nama } } }`
- 401: NIP atau password salah.

**GET /api/auth/me**

- 200: `{ id, nip, nama, role, opd, sisa_kuota: { CT: 7, CB: 40, CM: 90, CS: null, CAP: null }, ct_nonaktif: false }`

**GET /api/pegawai** — query `search`, `page`, `limit`. Selalu difilter OPD admin.

**POST /api/pegawai** — body `{ nip, nama, role, ct_terpakai }`; `kode_opd` diambil dari token. 409 jika NIP sudah ada.

**DELETE /api/pegawai/{id}** — 409 jika pegawai masih memiliki riwayat pengajuan (atau gunakan soft delete). Admin tidak dapat menghapus dirinya sendiri.

**GET /api/cuti** — query `tanggal_dari`, `tanggal_sampai`, `kode_jenis`, `status`, `pegawai_id` (Admin saja). Filter rentang tanggal memakai irisan: `tanggal_awal <= tanggal_sampai AND tanggal_akhir >= tanggal_dari`.

**POST /api/cuti** (multipart/form-data)

- Field: `kode_jenis`, `tanggal_awal` (YYYY-MM-DD), `tanggal_akhir`, `lampiran` (file, wajib untuk CS), `pegawai_id` (hanya dipakai bila Admin; Pegawai selalu diri sendiri).
- Backend: validasi pegawai dalam scope → hitung hari → cek CB/CT → cek sisa kuota → validasi lampiran → simpan file → insert status 1.
- 201: data pengajuan. 422: tanggal tidak valid, jumlah hari 0, kuota tidak cukup, CT nonaktif, lampiran tidak valid.

**PUT /api/cuti/{id}** — sama seperti POST; 422 jika status ≠ 1.

**DELETE /api/cuti/{id}** — Admin saja; 422 jika status 2; hapus file lampiran juga.

**GET /api/cuti/{id}/lampiran** — `Content-Type: application/pdf`, `Content-Disposition: inline` (atau `attachment` dengan `?download=1`). 404 jika tidak ada lampiran.

**PATCH /api/cuti/{id}/verifikasi**

- Body: `{ "status": 2 }` atau `{ "status": 3 }`.
- Hanya untuk status 1; selain itu 422.
- Untuk status 2: jalankan dalam DB transaction, kunci baris pegawai (`SELECT ... FOR UPDATE`), hitung ulang sisa kuota dan aturan CB/CT, lalu update status, `diverifikasi_oleh`, dan `diverifikasi_at`.

### 8.3 Kode Error

| Kode | Kapan |
| --- | --- |
| 400 | Format request salah (JSON/tanggal tidak terbaca) |
| 401 | Token tidak ada/tidak valid/kedaluwarsa, login gagal |
| 403 | Role tidak berhak (misalnya Pegawai mengakses /api/pegawai) |
| 404 | Data tidak ditemukan atau di luar scope OPD/pemilik |
| 409 | NIP duplikat, pegawai masih punya riwayat cuti |
| 422 | Pelanggaran aturan bisnis: tanggal, hari = 0, kuota, CT nonaktif, lampiran, status bukan 1 |

## 9. Model Data

**opd** — `kode` (PK, int), `nama`.

**jenis\_cuti** — `kode` (PK, varchar: CT/CS/CAP/CB/CM), `nama`, `kuota_tahunan` (int, nullable = tanpa batas), `potong_kuota` (bool), `hitung_hari` (enum KERJA/KALENDER), `wajib_lampiran` (bool).

**pegawai** — `id` (PK), `nip` (varchar 18, unique), `nama`, `password_hash`, `kode_opd` (FK opd), `role` (smallint 1/2), `ct_terpakai_awal` (int, default 0), `created_at`, `updated_at`.

**pengajuan\_cuti** — `id` (PK), `pegawai_id` (FK), `kode_opd` (snapshot, untuk filter cepat), `kode_jenis` (FK), `tanggal_awal`, `tanggal_akhir`, `jumlah_hari`, `lampiran_path` (nullable), `lampiran_nama`, `lampiran_size`, `status` (smallint, default 1), `dibuat_oleh` (FK pegawai), `diverifikasi_oleh` (FK, nullable), `diverifikasi_at` (nullable), `created_at`, `updated_at`.

Indeks: `pengajuan_cuti(pegawai_id, kode_jenis, status, tanggal_awal)`, `pengajuan_cuti(kode_opd, status)`. Constraint: `CHECK (tanggal_akhir >= tanggal_awal)`, `CHECK (status IN (1,2,3))`.

Lampiran disimpan di volume Docker (misalnya `/app/uploads`) dengan nama file acak (UUID), bukan nama asli dari user.

## 10. Kebutuhan Non-Fungsional

- **Keamanan:** bcrypt, JWT secret dari environment variable, CORS terbatas ke origin Frontend, query terparameterisasi, validasi file di server.
- **Konsistensi data:** verifikasi memakai DB transaction (nilai plus) untuk mencegah kuota terpotong ganda.
- **UI/UX:** tampilan rapi dan responsif, navigasi sesuai role, validasi form real-time, notifikasi toast sukses/error, loading state.
- **Konfigurasi:** semua kredensial lewat `.env` (`DB_HOST`, `DB_USER`, `DB_PASS`, `JWT_SECRET`, `NEXT_PUBLIC_API_URL`), sediakan `.env.example`.
- **Zona waktu:** Asia/Jakarta; tanggal cuti disimpan sebagai `DATE` (tanpa jam).

## 11. Fitur Nilai Plus (Opsional)

1. Tombol Cetak/Export PDF daftar pegawai.
2. Validasi tanggal cuti bentrok (overlap) dengan pengajuan lain milik pegawai yang sama berstatus 1 atau 2 → 422.
3. DB transaction saat verifikasi.
4. Unit test untuk fungsi perhitungan hari cuti dan kuota.

## 12. Kriteria Penerimaan (Skenario Uji dengan Data Seeder)

Tanggal contoh: 10 Des 2026 = Kamis, 14 Des 2026 = Senin.

| # | Skenario | Hasil yang Diharapkan |
| --- | --- | --- |
| 1 | Login JOKO ANWAR (NIP sebagai password) | Masuk sebagai Admin OPD 145; sidebar menampilkan menu admin |
| 2 | Login ROBY DARWIS | Masuk sebagai Pegawai; tidak ada menu Master Pegawai & Verifikasi |
| 3 | Admin 145 membuka Master Pegawai | Hanya 7 pegawai OPD 145 tampil; Sisa CT JOKO = 7 |
| 4 | ROBY ajukan CT 14–18 Des 2026 | Jumlah hari = 5; status 1; sisa CT belum berubah (12) |
| 5 | ROBY ajukan CT 12–13 Des 2026 (Sabtu–Minggu) | 422, jumlah hari = 0 |
| 6 | ROBY ajukan CS 12–13 Des 2026 tanpa PDF | 422, lampiran wajib |
| 7 | ROBY ajukan CS dengan PDF 3 MB / file .jpg | Ditolak di Frontend dan 422 di Backend |
| 8 | ROBY ajukan CS 12–13 Des 2026 dengan PDF 1 MB | Jumlah hari = 2 (hari kalender); status 1 |
| 9 | MAHMUD (terpakai 12) ajukan CT 1 hari | 422, kuota tidak cukup |
| 10 | TIKA (sisa 4) punya dua pengajuan CT 3 hari; Admin menyetujui yang pertama lalu yang kedua | Pertama → 2 (sisa 1); kedua → 422 saat cek ulang kuota |
| 11 | Admin 159 menyetujui CB milik RINA tahun 2026 | Sisa CT RINA tahun 2026 = 0; opsi CT disabled; pengajuan CT → 422 |
| 12 | RINA ajukan CT dengan tanggal tahun 2027 | Diperbolehkan; sisa CT 2027 = 12 |
| 13 | Admin menolak pengajuan | Status 3; kuota tetap; tombol Hapus tersedia |
| 14 | Edit / hapus pengajuan berstatus 2 | 422, final |
| 15 | Pegawai memanggil DELETE /api/cuti/{id} atau GET /api/pegawai | 403 |
| 16 | Admin 145 membuka /api/cuti/{id} milik pegawai OPD 147 | 404/403 |
| 17 | Pegawai membuka laporan | Hanya pengajuan miliknya; filter tanggal, jenis, status berfungsi |
| 18 | `docker compose up` di mesin bersih | DB termigrasi & terseed, BE dan FE dapat diakses, login berhasil |

## 13. Deliverables

- Source code Backend (Golang) dan Frontend (Next.js).
- Script/file database: migration dan seeder.
- `README.md`: cara menjalankan aplikasi, akun uji, struktur proyek, dan catatan asumsi.
- Dokumentasi API: Postman Collection (.json) atau Swagger, mencakup seluruh endpoint, contoh request/response, auth token, siap langsung dijalankan.
- `Dockerfile` untuk Backend dan Frontend, serta `docker-compose.yml` yang menjalankan Backend, Frontend, dan Database (termasuk migration, seeder, dan dokumentasi API) dengan satu perintah `docker compose up`.
- Pengumpulan melalui tautan yang tercantum pada lembar soal.

Struktur repositori yang disarankan:

```
/backend   (cmd/, internal/handler, service, repository, middleware, migrations/, seed/, Dockerfile)
/frontend  (app/, components/, lib/api.ts, Dockerfile)
/docs      (postman_collection.json atau openapi.yaml)
docker-compose.yml
.env.example
README.md
```

## 14. Kriteria Penilaian

| Aspek | Bobot | Fokus Evaluasi |
| --- | --- | --- |
| Fungsionalitas & Logika Bisnis | 30% | CRUD berjalan, hitung hari kerja vs kalender akurat, validasi & pemotongan kuota tepat, upload & preview PDF lancar |
| Kualitas UI/UX & Kemudahan Penggunaan | 25% | Tampilan rapi & nyaman, navigasi jelas sesuai role, auto-hitung hari & validasi form responsif, pesan sukses/error jelas |
| Keamanan & Hak Akses (Role/OPD) | 15% | Autentikasi JWT, hashing password, pembatasan akses sesuai role & OPD di Frontend maupun Backend |
| Dokumentasi API | 15% | Postman/Swagger lengkap, contoh request/response, auth token, siap dijalankan |
| Kerapian Kode & Nilai Plus | 15% | Struktur proyek bersih, README jelas, fitur opsional (Export PDF, anti-overlap, DB transaction, unit test) |

## 15. Rencana Kerja 4 Jam

| Waktu | Kegiatan |
| --- | --- |
| 08.00–08.20 | Setup repo, docker-compose (DB), skeleton Go & Next.js |
| 08.20–08.50 | Migration + seeder, auth (login, me, JWT middleware, bcrypt) |
| 08.50–09.50 | API cuti: hitung hari, kuota, CB/CT, upload/lampiran, verifikasi (transaction) |
| 09.50–10.10 | API pegawai + referensi; uji cepat via Postman/Swagger |
| 10.10–11.15 | Frontend: login, layout + sidebar, pengajuan, verifikasi, laporan, master pegawai |
| 11.15–11.40 | Dockerfile BE/FE, uji `docker compose up` dari nol |
| 11.40–12.00 | README, ekspor Postman/Swagger, nilai plus jika sempat, kumpulkan |

## 16. Asumsi & Pertanyaan Terbuka

1. **Tahun berjalan** ditentukan dari `tanggal_awal` pengajuan. Cuti yang melewati pergantian tahun dihitung ke tahun tanggal awal (atau dilarang lintas tahun — pilih salah satu dan tulis di README).
2. **Data CT terpakai seeder** dianggap sebagai pemakaian tahun 2026 saja; tahun berikutnya mulai dari 0.
3. **Admin memverifikasi cuti miliknya sendiri** diizinkan karena tiap OPD di seeder hanya punya satu admin.
4. **Pengajuan CT yang masih status 1** ketika CB disetujui akan gagal saat diverifikasi (422) dan sebaiknya ditolak admin.
5. **Hapus pegawai** diblokir jika masih punya riwayat cuti, agar laporan tetap utuh.
6. **Edit pengajuan oleh Admin** diizinkan untuk pengajuan berstatus 1 di OPD-nya, sesuai catatan "Edit saat status 1" pada alur verifikasi.
