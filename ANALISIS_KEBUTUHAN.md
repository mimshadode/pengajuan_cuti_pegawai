# Analisis Kebutuhan — Aplikasi Pengajuan Cuti Pegawai (BKPSDM)

## 1. Ringkasan Sistem

Aplikasi web digunakan untuk mengelola pengajuan cuti pegawai di lingkungan OPD Pemerintah Kota Yogyakarta.

Sistem melayani dua jenis pengguna:

- **Admin Kepegawaian OPD** mengelola pegawai, pengajuan, verifikasi, dan laporan di OPD-nya.
- **Pegawai** mengajukan cuti untuk diri sendiri serta melihat riwayat pengajuan miliknya.

Seluruh proses cuti dibatasi berdasarkan OPD dan hak akses masing-masing pengguna.

## 2. Tujuan Aplikasi

1. Menghitung jumlah hari cuti berdasarkan hari kerja atau hari kalender.
2. Memotong kuota cuti secara tepat hanya setelah pengajuan disetujui.
3. Menerapkan aturan khusus Cuti Besar dan Cuti Tahunan.
4. Membatasi akses data berdasarkan role dan OPD.
5. Menyediakan API, Frontend, database, dan deployment yang dapat dijalankan dengan Docker Compose.

## 3. Ruang Lingkup Modul

| Modul | Pengguna | Kebutuhan utama |
|---|---|---|
| Autentikasi | Semua | Login dengan NIP/password, JWT, profil, logout |
| Master Pegawai | Admin OPD | CRUD pegawai dalam OPD yang sama |
| Pengajuan Cuti | Admin dan Pegawai | Pengajuan, hitung hari, cek kuota, lampiran PDF |
| Verifikasi Cuti | Admin OPD | Setujui atau tolak pengajuan |
| Laporan Cuti | Semua | Melihat laporan sesuai hak akses dan filter |
| Master Referensi | Semua | Data OPD dan jenis cuti |
| Deployment | Sistem | Migration, seeder, backend, frontend, dan database |

## 4. Role dan Hak Akses

### 4.1 Admin Kepegawaian OPD

Kode role: `1`

Hak akses:

- CRUD pegawai pada OPD-nya.
- Mengajukan cuti untuk diri sendiri atau pegawai OPD-nya.
- Melihat dan memverifikasi pengajuan pada OPD-nya.
- Menghapus pengajuan berstatus PENGAJUAN atau DITOLAK.
- Melihat seluruh laporan cuti pada OPD-nya.

### 4.2 Pegawai

Kode role: `2`

Hak akses:

- Mengajukan cuti untuk diri sendiri.
- Mengedit pengajuan miliknya selama status PENGAJUAN.
- Melihat laporan cuti miliknya sendiri.
- Tidak memiliki akses ke Master Pegawai, Verifikasi Cuti, atau data pegawai lain.

### 4.3 Aturan Scoping

- Pegawai hanya dapat mengakses pengajuan miliknya sendiri.
- Admin hanya dapat mengakses data pegawai dan cuti pada OPD-nya.
- Pembatasan harus diterapkan pada Backend melalui middleware dan filter query.
- Akses lintas OPD atau lintas pemilik harus menghasilkan `403` atau `404`.

## 5. Alur Bisnis

1. Pengguna melakukan login menggunakan NIP dan password.
2. Sistem membaca identitas, role, dan kode OPD dari akun.
3. Pengguna mengajukan cuti.
4. Backend menghitung jumlah hari dan memvalidasi kuota serta lampiran.
5. Pengajuan disimpan dengan status PENGAJUAN.
6. Admin OPD meninjau pengajuan.
7. Admin menyetujui atau menolak pengajuan.
8. Pengajuan yang disetujui mengurangi kuota dan menjadi final.
9. Pengajuan yang ditolak tidak mengubah kuota.
10. Admin dapat menghapus pengajuan PENGAJUAN atau DITOLAK.

## 6. Kebutuhan Fungsional

### 6.1 Login dan Sesi

- Form login menerima NIP dan password.
- Password awal setiap pegawai sama dengan NIP.
- Password disimpan dalam bentuk bcrypt.
- Login berhasil menghasilkan JWT.
- Token membawa `sub`, `nip`, `role`, `kode_opd`, dan `exp`.
- Token kedaluwarsa mengarahkan pengguna ke halaman login.
- Sistem menampilkan nama, NIP, role, dan OPD pengguna.

### 6.2 Master Pegawai

Fitur khusus Admin:

- Melihat daftar pegawai pada OPD-nya.
- Menambah pegawai.
- Mengubah data pegawai.
- Melihat detail pegawai.
- Menghapus pegawai bila belum memiliki riwayat pengajuan.
- Mencari pegawai berdasarkan NIP atau nama.
- Menggunakan pagination.
- Menggunakan OPD Admin secara otomatis dan tidak dapat mengubah OPD.

Validasi:

- NIP wajib 18 digit angka dan unik.
- Nama wajib diisi.
- Role hanya bernilai `1` atau `2`.
- CT terpakai awal bernilai 0–12.
- Password awal pegawai baru sama dengan NIP.

Nilai plus:

- Export atau cetak daftar pegawai ke PDF.

### 6.3 Pengajuan Cuti

Field pengajuan:

- OPD, otomatis berdasarkan pengguna dan bersifat read-only.
- Pegawai, terkunci untuk Pegawai dan berupa dropdown untuk Admin OPD.
- Jenis cuti.
- Tanggal awal.
- Tanggal akhir.
- Jumlah hari, dihitung otomatis oleh Frontend dan dihitung ulang oleh Backend.
- Lampiran PDF khusus Cuti Sakit.

Fungsi pengajuan:

- Menyimpan pengajuan baru dengan status PENGAJUAN.
- Mengedit pengajuan yang masih berstatus PENGAJUAN.
- Menghapus pengajuan PENGAJUAN atau DITOLAK oleh Admin.
- Menampilkan peringatan jika tanggal, jumlah hari, atau kuota tidak valid.

### 6.4 Verifikasi Cuti

Fitur khusus Admin:

- Melihat daftar pengajuan pada OPD-nya.
- Filter berdasarkan pegawai, jenis cuti, dan status.
- Status PENGAJUAN menjadi filter default.
- Meninjau lampiran PDF Cuti Sakit.
- Menyetujui atau menolak pengajuan dengan dialog konfirmasi.
- Menampilkan sisa kuota saat proses verifikasi.

Verifikasi:

- Hanya dapat dilakukan pada pengajuan berstatus PENGAJUAN.
- Persetujuan mengurangi kuota dalam transaksi database.
- Penolakan tidak mengubah kuota.
- Pengajuan yang sudah diverifikasi tidak dapat diubah atau diverifikasi ulang.

### 6.5 Laporan Cuti

Kolom laporan:

- NIP.
- Nama pegawai.
- OPD.
- Jenis cuti.
- Tanggal awal.
- Tanggal akhir.
- Jumlah hari.
- Status.
- Lampiran.

Filter:

- Rentang tanggal.
- Jenis cuti.
- Status.
- Pegawai, khusus Admin.

Scoping:

- Admin melihat seluruh laporan pegawai pada OPD-nya.
- Pegawai hanya melihat pengajuan miliknya sendiri.

## 7. Jenis Cuti dan Perhitungan

| Kode | Nama | Kuota Tahunan | Potong Kuota | Cara Hitung | Syarat |
|---|---|---:|---|---|---|
| CT | Cuti Tahunan | 12 | Ya | Hari kerja Senin–Jumat | Cuti Besar dapat menonaktifkan CT |
| CS | Cuti Sakit | Tanpa batas | Tidak | Hari kalender | Wajib PDF maksimal 2 MB |
| CAP | Cuti Alasan Penting | Tanpa batas | Tidak | Hari kerja Senin–Jumat | — |
| CB | Cuti Besar | 40 | Ya | Hari kerja Senin–Jumat | Menonaktifkan CT pada tahun berjalan |
| CM | Cuti Melahirkan | 90 | Ya | Hari kalender | — |

### 7.1 Hari Kalender

Digunakan oleh CS dan CM:

- Tanggal awal dan tanggal akhir ikut dihitung.
- Hari Sabtu dan Minggu tetap dihitung.
- Hari libur nasional tetap dihitung karena tidak ada tabel hari libur.

### 7.2 Hari Kerja

Digunakan oleh CT, CAP, dan CB:

- Hanya menghitung Senin–Jumat.
- Sabtu dan Minggu tidak dihitung.
- Tidak ada pengurangan untuk hari libur nasional.
- Pengajuan dibatalkan jika jumlah hari hasil perhitungan adalah nol.

### 7.3 Validasi Tanggal

- Tanggal akhir tidak boleh lebih awal dari tanggal awal.
- Backend wajib menghitung ulang jumlah hari.
- Nilai jumlah hari dari Frontend tidak boleh dipercaya sebagai angka final.

## 8. Kuota dan Pemotongan

### 8.1 Sisa Kuota

Sisa kuota dihitung dengan rumus:

```text
Sisa kuota = kuota tahunan - total kuota terpakai pada tahun berjalan
```

Untuk Cuti Tahunan:

```text
Terpakai CT = CT terpakai awal seeder + pengajuan CT berstatus DISETUJUI pada tahun berjalan
```

Untuk Cuti Besar dan Cuti Melahirkan:

```text
Terpakai = total jumlah hari pengajuan berstatus DISETUJUI pada tahun berjalan
```

CS dan CAP tidak memiliki kuota.

### 8.2 Status dan Kuota

| Status | Dampak kuota |
|---|---|
| PENGAJUAN | Belum mengurangi kuota |
| DISETUJUI | Mengurangi kuota |
| DITOLAK | Tidak mengubah kuota |

### 8.3 Aturan Cuti Besar

Jika pegawai memiliki Cuti Besar berstatus DISETUJUI pada tahun berjalan:

- Sisa CT tahun tersebut otomatis menjadi 0.
- Cuti Tahunan dinonaktifkan pada tahun tersebut.
- Pengajuan atau persetujuan CT tahun tersebut ditolak dengan `422`.
- Hak CT kembali normal pada tahun berikutnya.

### 8.4 Verifikasi Ulang

Saat persetujuan dilakukan, Backend wajib:

1. Memastikan pengajuan masih berstatus PENGAJUAN.
2. Memulai transaksi database.
3. Mengunci baris pegawai.
4. Menghitung ulang jumlah hari.
5. Menghitung ulang sisa kuota.
6. Memeriksa aturan Cuti Besar.
7. Menolak persetujuan dengan `422` jika kuota tidak cukup.
8. Memperbarui status dan data verifier bila persetujuan valid.

## 9. Lampiran Cuti Sakit

Lampiran PDF berlaku khusus untuk CS.

Validasi Frontend dan Backend:

- Lampiran wajib ada.
- Ekstensi file harus PDF.
- Ukuran maksimum 2 MB.
- MIME atau magic bytes harus menunjukkan PDF dengan header `%PDF`.

Lampiran:

- Disimpan dengan nama acak, bukan nama asli pengguna.
- Disimpan pada volume Docker atau direktori upload.
- Dapat dilihat inline atau diunduh.
- Jenis selain CS tidak boleh menampilkan atau memperlakukan lampiran sebagai syarat.

## 10. Transisi Status

| Dari | Aksi | Menjadi | Pelaku |
|---|---|---|---|
| Baru | Submit | PENGAJUAN | Pegawai atau Admin |
| PENGAJUAN | Edit | PENGAJUAN | Pemilik atau Admin OPD |
| PENGAJUAN | Setujui | DISETUJUI | Admin OPD |
| PENGAJUAN | Tolak | DITOLAK | Admin OPD |
| PENGAJUAN atau DITOLAK | Hapus | Terhapus | Admin OPD |
| DISETUJUI | Edit, Tolak, atau Hapus | Tidak diperbolehkan | — |

## 11. Model Data

### 11.1 OPD

- `kode` sebagai primary key.
- `nama`.

### 11.2 Jenis Cuti

- `kode`.
- `nama`.
- `kuota_tahunan`, dapat bernilai null.
- `potong_kuota`.
- `hitung_hari`.
- `wajib_lampiran`.

### 11.3 Pegawai

- `id`.
- `nip`.
- `nama`.
- `password_hash`.
- `kode_opd`.
- `role`.
- `ct_terpakai_awal`.
- `created_at`.
- `updated_at`.

### 11.4 Pengajuan Cuti

- `id`.
- `pegawai_id`.
- `kode_opd`.
- `kode_jenis`.
- `tanggal_awal`.
- `tanggal_akhir`.
- `jumlah_hari`.
- `lampiran_path`.
- `lampiran_nama`.
- `lampiran_size`.
- `status`.
- `dibuat_oleh`.
- `diverifikasi_oleh`.
- `diverifikasi_at`.
- `created_at`.
- `updated_at`.

## 12. Daftar REST API

| Modul | Endpoint | Hak Akses |
|---|---|---|
| Auth | `POST /api/auth/login` | Publik |
| Auth | `GET /api/auth/me` | Semua role |
| Master | `GET /api/opd` | Semua role |
| Master | `GET /api/jenis-cuti` | Semua role |
| Pegawai | `GET /api/pegawai` | Admin |
| Pegawai | `POST /api/pegawai` | Admin |
| Pegawai | `GET /api/pegawai/{id}` | Admin |
| Pegawai | `PUT /api/pegawai/{id}` | Admin |
| Pegawai | `DELETE /api/pegawai/{id}` | Admin |
| Cuti | `GET /api/cuti` | Semua role sesuai scope |
| Cuti | `POST /api/cuti` | Semua role |
| Cuti | `GET /api/cuti/{id}` | Semua role sesuai scope |
| Cuti | `PUT /api/cuti/{id}` | Semua role sesuai scope |
| Cuti | `DELETE /api/cuti/{id}` | Admin |
| Lampiran | `GET /api/cuti/{id}/lampiran` | Semua role sesuai scope |
| Verifikasi | `PATCH /api/cuti/{id}/verifikasi` | Admin |

## 13. Format Respons API

Respons sukses dan gagal harus menggunakan format:

```json
{
  "success": true,
  "message": "OK",
  "data": {},
  "errors": null
}
```

Contoh respons gagal:

```json
{
  "success": false,
  "message": "Validasi gagal",
  "data": null,
  "errors": {
    "tanggal_awal": "Tanggal awal wajib diisi"
  }
}
```

## 14. Kode HTTP

| Kode | Penggunaan |
|---:|---|
| `400` | Format request atau parameter tidak valid |
| `401` | Token tidak ada, tidak valid, atau kedaluwarsa |
| `403` | Pengguna tidak memiliki role atau hak akses |
| `404` | Data tidak ditemukan atau di luar scope |
| `409` | NIP duplikat atau data masih memiliki dependensi |
| `422` | Pelanggaran aturan bisnis |

## 15. Kebutuhan Frontend

- Tampilan responsif dan rapi.
- Sidebar dinamis berdasarkan role.
- Route guard untuk halaman khusus role.
- Profil pengguna dan tombol logout.
- Loading state pada proses API.
- Pesan sukses dan error berupa toast atau notifikasi.
- Validasi form secara real-time.
- Tampilan badge status:
  - PENGAJUAN berwarna kuning.
  - DISETUJUI berwarna hijau.
  - DITOLAK berwarna merah.
- Dropdown jenis cuti menampilkan sisa kuota.
- Opsi CT dinonaktifkan jika Cuti Besar sudah disetujui pada tahun berjalan.

## 16. Keamanan

- JWT dengan masa berlaku.
- Password menggunakan bcrypt.
- Kredensial, secret JWT, dan URL API dari environment variable.
- CORS dibatasi pada origin Frontend.
- Query database menggunakan parameterized query atau ORM aman.
- Validasi file PDF di Backend.
- Nama lampiran acak untuk mencegah konflik dan path traversal.
- Pembatasan data berdasarkan role dan OPD pada setiap endpoint.
- Verifikasi kuota menggunakan transaction dan row lock.

## 17. Konfigurasi dan Deployment

Kebutuhan environment:

- `DB_HOST`
- `DB_USER`
- `DB_PASS`
- `JWT_SECRET`
- `NEXT_PUBLIC_API_URL`

Aplikasi wajib menyediakan:

- Dockerfile Backend.
- Dockerfile Frontend.
- Dockerfile database atau image PostgreSQL/MySQL resmi.
- `docker-compose.yml`.
- `.env.example`.
- Migration.
- Seeder.
- README.
- Dokumentasi API.

Perintah penerimaan deployment:

```bash
docker compose up
```

Setelah dijalankan, aplikasi harus:

- Membuat schema database.
- Menjalankan seeder.
- Menjalankan Backend.
- Menjalankan Frontend.
- Mengizinkan login menggunakan akun seeder.

## 18. Fitur Nilai Plus

Prioritas nilai tambah:

1. Export atau cetak daftar pegawai ke PDF.
2. Validasi bentrok tanggal cuti.
3. Transaction pada proses verifikasi.
4. Unit test perhitungan hari dan kuota.

Validasi bentrok dapat memeriksa tanggal yang beririsan pada pengajuan milik pegawai yang sama dengan status PENGAJUAN atau DISETUJUI.

## 19. Data Seeder Minimum

Data awal mencakup:

- 4 OPD.
- 5 jenis cuti.
- 3 status pengajuan.
- 2 role.
- 13 akun pegawai sebagaimana tercantum pada PRD.

Password awal seluruh akun sama dengan NIP masing-masing dan disimpan sebagai bcrypt hash.

## 20. Kriteria Penerimaan

### 20.1 Autentikasi dan Role

- Joko Anwar masuk sebagai Admin OPD 145.
- Roby Darwis masuk sebagai Pegawai.
- Pegawai tidak melihat menu Master Pegawai dan Verifikasi Cuti.

### 20.2 Master Pegawai

- Admin hanya melihat pegawai pada OPD-nya.
- Joko Anwar menampilkan Sisa CT 7.
- NIP dan nama divalidasi saat tambah atau edit.

### 20.3 Pengajuan Cuti

- CT 14–18 Desember 2026 dihitung 5 hari.
- CT akhir pekan menghasilkan `422` dengan jumlah hari nol.
- CS tanpa PDF ditolak.
- CS dengan PDF .jpg atau 3 MB ditolak.
- CS dengan PDF 1 MB dihitung 2 hari kalender.
- Pengajuan yang melebihi kuota ditolak.

### 20.4 Verifikasi dan Kuota

- Persetujuan mengurangi kuota.
- Penolakan tidak mengurangi kuota.
- Tika dengan sisa 4 tidak dapat memiliki pengajuan CT kedua lolos persetujuan setelah kuota habis.
- Cuti Besar Rina menonaktifkan CT pada tahun 2026.
- Pengajuan CT Rina pada tahun 2027 tetap diperbolehkan dengan sisa 12.
- Pengajuan DISETUJUI tidak dapat diedit atau dihapus.

### 20.5 Keamanan dan Scoping

- Pegawai tidak dapat memakai endpoint pegawai.
- Pegawai tidak dapat menghapus pengajuan milik orang lain.
- Admin tidak dapat membuka pengajuan OPD lain.
- Pengajuan lintas OPD menghasilkan `403` atau `404`.

### 20.6 Deployment

- `docker compose up` berhasil pada mesin bersih.
- Database termigrasi dan terseed.
- Backend dan Frontend dapat diakses.
- Login dengan data seeder berhasil.

## 21. Keputusan yang Harus Ditulis di README

1. Tahun kuota ditentukan dari tanggal awal pengajuan.
2. Pengajuan lintas tahun dilarang atau diproses sesuai asumsi yang dipilih.
3. Hari libur nasional tidak tersedia dan tidak mengurangi jumlah hari kerja.
4. Implementasi penghapusan pegawai memakai blokir atau soft delete.
5. Akses lintas OPD menggunakan `403` atau `404` secara konsisten.
6. Format pagination dan sorting dokumentasi API.

## 22. Prioritas Implementasi

1. Setup repository, database, migrasi, seeder, dan Docker Compose.
2. Implementasi login JWT serta middleware autentikasi dan role.
3. Implementasi CRUD pegawai dan referensi master.
4. Implementasi perhitungan hari dan validasi kuota.
5. Implementasi upload lampiran serta preview PDF.
6. Implementasi verifikasi dengan transaction.
7. Implementasi Frontend dan route guard.
8. Implementasi laporan dan filter.
9. Penyusunan dokumentasi API.
10. Pengujian seluruh skenario penerimaan.
