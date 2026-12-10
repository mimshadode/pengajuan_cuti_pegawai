*Soal Tes Praktik Fullstack Web Developer (2026) — Versi 2 | Diskominfo Kota Yogyakarta*

## 3. Data Referensi & Data Awal (Seeder)

### Master Jenis Cuti

| Kode | Nama Cuti | Kuota Tahunan | Potong Kuota | Hitung Hari | Syarat Khusus |
| :--- | :--- | :---: | :---: | :--- | :--- |
| `CT` | CUTI TAHUNAN | 12 | Ya | Hari Kerja (Sen–Jum) | - |
| `CS` | CUTI SAKIT | Tanpa batas | Tidak | Hari Kalender | Wajib PDF max 2 MB |
| `CAP` | CUTI ALASAN PENTING | Tanpa batas | Tidak | Hari Kerja (Sen–Jum) | - |
| `CB` | CUTI BESAR | 40 | Ya | Hari Kerja (Sen–Jum) | Jika diambil, CT (Cuti Tahunan) tahun berjalan nonaktif |
| `CM` | CUTI MELAHIRKAN | 90 | Ya | Hari Kalender | - |

### Master Status, Role & OPD
* **Status Pengajuan:** `1` = PENGAJUAN, `2` = DISETUJUI, `3` = DITOLAK
* **Role:** `1` = Admin Kepegawaian, `2` = Pegawai
* **OPD:**
  * `145` = DINAS KOMUNIKASI INFORMATIKA DAN PERSANDIAN
  * `147` = DINAS KESEHATAN
  * `164` = DINAS PENDIDIKAN PEMUDA DAN OLAHRAGA
  * `159` = DINAS PEMADAM KEBAKARAN DAN PENYELAMATAN

### Data Awal Pegawai *(Login: Username & Password awal = NIP masing-masing)*

| NIP | Nama Pegawai | Kode OPD | Role | Cuti Tahunan (CT) Terpakai |
| :--- | :--- | :---: | :---: | :---: |
| `199401302019021001` | JOKO ANWAR | 145 | 1 | 5 |
| `199110312019021003` | ROBY DARWIS | 145 | 2 | 0 |
| `199309062011011001` | ROCKY PUTIRAY | 145 | 2 | 2 |
| `199011192019021002` | SAMSUL BAHRI | 145 | 2 | 10 |
| `199704122015032001` | TIKA PUTRI | 145 | 2 | 8 |
| `199201182016041006` | DINA LARASATI | 145 | 2 | 5 |
| `199405212019021005` | BRAHIM RABAJ | 145 | 2 | 1 |
| `199410282010011003` | SUTIKNO | 147 | 1 | 1 |
| `199710042019021001` | CANDRA AJI | 147 | 2 | 5 |
| `199905272019032011` | SITI ROHANA | 164 | 1 | 8 |
| `199202062020122017` | MAHMUD | 164 | 2 | 12 |
| `199508172020121001` | AGUS SANTOSO | 159 | 1 | 3 |
| `199603122021012002` | RINA WIJAYA | 159 | 2 | 0 |

---

## 4. Aturan Bisnis Inti

### 1. Perhitungan Jumlah Hari:
* **CS (Cuti Sakit)** dan **CM (Cuti Melahirkan)** dihitung berdasarkan **hari kalender** (inklusif).
* **CT (Cuti Tahunan)**, **CAP (Cuti Alasan Penting)**, dan **CB (Cuti Besar)** dihitung berdasarkan **hari kerja Senin–Jumat** (hari libur nasional diabaikan).
* Tolak pengajuan jika `tanggal_akhir < tanggal_awal` atau `jumlah hari kerja = 0`.

### 2. Pengurangan, Sisa Kuota & Aturan Cuti Besar (`CB`):
* Sisa kuota dihitung dari `kuota_tahunan - terpakai` (untuk CT (Cuti Tahunan) gunakan data awal di tabel pegawai; CS (Cuti Sakit) & CAP (Cuti Alasan Penting) tidak memotong kuota).
* Saat pengajuan (`Status = 1`), validasi `jumlah_hari <= sisa_kuota` (kuota **belum** dipotong).
* Kuota **baru berkurang** ketika Admin OPD memverifikasi menjadi `2 (DISETUJUI)` (cek ulang sisa kuota sebelum menyetujui). Jika `3 (DITOLAK)`, kuota tidak berubah.
* **Aturan `CB` (Cuti Besar) menonaktifkan `CT` (Cuti Tahunan):** Jika pegawai sudah mengambil **Cuti Besar (`CB`)** dan berstatus `2 (DISETUJUI)` pada tahun berjalan, maka di Backend **sisa kuota Cuti Tahunan (`CT`) untuk tahun berjalan otomatis menjadi `0`** (hangus/nonaktif, termasuk jika sebelumnya masih ada sisa kuota CT). Pengajuan CT (Cuti Tahunan) di tahun tersebut wajib ditolak oleh Backend (`422 Unprocessable Entity`), di Frontend opsi CT ditampilkan *disabled* dengan sisa kuota 0, dan hak CT kembali normal (12 hari) pada tahun berikutnya.

### 3. Edit, Hapus & Lampiran:
* **Edit** hanya diperbolehkan saat status masih `1 (PENGAJUAN)`.
* **Hapus** hanya untuk **Admin Kepegawaian** (pengajuan yang sudah DISETUJUI bersifat final).
* Khusus **Cuti Sakit (`CS`)** wajib upload lampiran **PDF maksimal 2 MB** (validasi di Frontend & Backend).

### 4. Hak Akses & Scoping OPD:
* Autentikasi menggunakan **JWT** (password di-hash di DB).
* Pegawai hanya bisa mengajukan & melihat datanya sendiri; Admin hanya bisa mengelola, memverifikasi, & melihat data pegawai di **OPD-nya sendiri**.

---

## 5. Fitur Wajib (Frontend Next.js + Backend Golang)

### A. Tampilan / Interface (UI)

#### 1. Login & Layout Utama:
* Form Login (NIP & Password).
* Setelah login: **Profil User & Logout** di pojok kanan atas, **Sidebar menu** di sebelah kiri yang tampil dinamis sesuai role.

#### 2. Modul Master Data Pegawai *(Khusus Admin OPD)*:
* Tabel data pegawai di OPD Admin (NIP, Nama, OPD, Role, Sisa Kuota CT (Cuti Tahunan)).
* Fitur **Tambah, Edit, Detail, dan Hapus** pegawai.

#### 3. Modul Pengajuan Cuti *(Admin & Pegawai)*:
* Form: OPD *(otomatis sesuai user)*, Pegawai *(Pegawai terkunci ke diri sendiri; Admin bisa pilih pegawai OPD-nya)*, Jenis Cuti + info sisa kuota, Tanggal Awal & Akhir (**otomatis hitung & tampilkan jumlah hari**), Upload PDF max 2 MB *(muncul/wajib khusus `CS` / Cuti Sakit)*, tombol Submit.
* Daftar pengajuan dengan tombol **Edit** (hanya saat PENGAJUAN) & **Hapus** (khusus Admin).

#### 4. Modul Verifikasi Cuti *(Khusus Admin OPD)*:
* Daftar pengajuan cuti di OPD Admin dengan filter (Pegawai, Jenis Cuti, Status).
* Tombol **Preview Lampiran PDF** (khusus CS / Cuti Sakit) dan tombol verifikasi **Setujui / Tolak**.

#### 5. Modul Laporan Cuti *(Admin & Pegawai)*:
* Tabel laporan (NIP, Nama, OPD, Jenis Cuti, Tanggal Awal–Akhir, Jumlah Hari, Status, Preview Lampiran).
* Filter: Rentang Tanggal, Jenis Cuti, Status Verifikasi *(dan Pegawai khusus Admin)*.

### B. Daftar REST API Wajib (Golang)

| Modul | Endpoint | Keterangan |
| :--- | :--- | :--- |
| **Auth** | `POST /api/auth/login`, `GET /api/auth/me` | Login JWT & profil user + sisa kuota |
| **Master** | `GET /api/opd`, `GET /api/jenis-cuti` | Data referensi OPD & jenis cuti |
| **Pegawai** | `GET, POST, PUT, DELETE /api/pegawai` | CRUD pegawai (khusus Admin OPD) |
| **Pengajuan & Laporan** | `GET, POST, PUT, DELETE /api/cuti` | Pengajuan (multipart/form-data), filter laporan & aksi edit/hapus |
| **Lampiran** | `GET /api/cuti/{id}/lampiran` | Preview/unduh lampiran PDF |
| **Verifikasi** | `PATCH /api/cuti/{id}/verifikasi` | Setujui (2) / Tolak (3) khusus Admin OPD |

### C. Fitur Nilai Plus *(Opsional — Jika Masih Ada Waktu)*
* Tombol **Cetak / Export PDF** daftar data pegawai.
* Validasi tanggal cuti bentrok *(overlap)* dan penggunaan *DB Transaction* saat verifikasi.
* Unit Test untuk fungsi perhitungan hari cuti & kuota.

---

## 6. Deliverables & Kriteria Penilaian

**Yang Dikumpulkan:** Source code Backend (Golang) + Frontend (Next.js), script/file Database (Migration & Seeder), `README.md` cara menjalankan aplikasi, dan **Dokumentasi API** (Postman Collection atau Swagger). Seluruh deliverables di atas **dikumpulkan dalam bentuk Dockerfile** dengan ketentuan: Dockerfile untuk Backend (Golang) dan Frontend (Next.js), serta `docker-compose.yml` yang menjalankan Backend, Frontend, dan Database (termasuk migration, seeder, dan dokumentasi API) sehingga aplikasi dapat dijalankan dengan satu perintah `docker compose up`. Petunjuk lengkap ditulis di `README.md`.

| Aspek Penilaian | Bobot | Fokus Evaluasi |
| :--- | :---: | :--- |
| **Fungsionalitas & Logika Bisnis** | 30% | CRUD berjalan baik, hitung hari kerja vs kalender akurat, validasi & pemotongan kuota tepat, upload & preview PDF lancar. |
| **Kualitas UI/UX & Kemudahan Penggunaan** | 25% | Tampilan rapi & nyaman digunakan, navigasi jelas sesuai role, auto-hitung hari & validasi form responsif, pesan sukses/error jelas. |
| **Keamanan & Hak Akses (Role/OPD)** | 15% | Autentikasi JWT, hashing password, pembatasan akses sesuai Role & OPD di Frontend maupun Backend. |
| **Dokumentasi API** | 15% | Postman Collection / Swagger lengkap mencakup seluruh endpoint, contoh request/response, auth token, dan siap langsung dijalankan. |
| **Kerapian Kode & Nilai Plus** | 15% | Struktur proyek bersih, `README.md` jelas, serta fitur opsional (Export PDF, anti-overlap, DB transaction, atau Unit Test). |

<br>

> *~ Selamat Mengerjakan, Semoga Sukses ~*