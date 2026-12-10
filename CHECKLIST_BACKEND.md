# Checklist Pengerjaan Backend

## 1. Persiapan Proyek

- [x] Buat struktur backend Go.
- [x] Pilih framework `net/http` bawaan Go.
- [x] Buat struktur dasar `cmd`, `internal/handler`, `internal/service`, `internal/repository`, `migrations`, dan `seed`.
- [x] Konfigurasi variabel environment.
- [x] Tambahkan `DB_HOST`, `DB_USER`, `DB_PASS`, `DB_NAME`, `JWT_SECRET`, dan `UPLOAD_DIR`.
- [x] Sediakan `.env.example`.
- [x] Tambahkan koneksi PostgreSQL menggunakan pgx.
- [x] Verifikasi koneksi database dengan kredensial PostgreSQL lokal.
- [ ] Pastikan koneksi database menggunakan query terparameterisasi pada seluruh repository.
- [x] Tambahkan response API standar:

  ```json
  {
    "success": true,
    "message": "OK",
    "data": {},
    "errors": null
  }
  ```

- [ ] Tambahkan handler HTTP untuk `400`, `401`, `403`, `404`, `409`, dan `422`.

## 2. Database dan Migrasi

- [x] Buat migration tabel `opd`.
- [x] Siapkan seeder OPD 145, 147, 164, dan 159.
- [x] Buat migration tabel `jenis_cuti`.
- [x] Siapkan seeder jenis CT, CS, CAP, CB, dan CM.
- [x] Buat migration tabel `pegawai`.
- [x] Buat migration tabel `pengajuan_cuti`.
- [x] Tambahkan foreign key ke OPD, jenis cuti, dan pegawai.
- [x] Tambahkan constraint status `1`, `2`, atau `3`.
- [x] Tambahkan constraint tanggal akhir tidak boleh lebih kecil dari tanggal awal.
- [x] Tambahkan indeks:
  - [x] `pegawai(nip)` melalui constraint unique.
  - [x] `pengajuan_cuti(pegawai_id, kode_jenis, status, tanggal_awal)`.
  - [x] `pengajuan_cuti(kode_opd, status)`.
- [x] Sediakan migration ledger agar migration tidak dijalankan ulang.
- [x] Jalankan migration pada database PostgreSQL lokal.
- [ ] Pastikan migration berjalan otomatis atau melalui service khusus saat Docker Compose dijalankan.

## 3. Seeder

- [x] Buat seeder master OPD.
- [x] Buat seeder master jenis cuti.
- [ ] Buat seeder master status.
- [ ] Buat seeder master role.
- [x] Buat seeder 13 pegawai sesuai PRD.
- [x] Hash password awal dengan bcrypt.
- [x] Pastikan password awal sama dengan NIP.
- [x] Pastikan setiap pegawai terhubung ke OPD yang benar.
- [x] Pastikan CT terpakai awal sesuai data PRD.
- [x] Pastikan seeder tidak membuat data pegawai duplikat saat dijalankan ulang.
- [x] Sediakan akun Admin untuk OPD 145, 147, 164, dan 159.
- [x] Jalankan seeder pada database PostgreSQL lokal.

## 4. Model dan Repository

- [x] Buat model `OPD`.
- [x] Buat model `JenisCuti`.
- [x] Buat model `Pegawai`.
- [x] Buat model `PengajuanCuti`.
- [x] Buat DTO login, profil, pegawai, pengajuan, dan verifikasi.
- [x] Buat repository pegawai.
- [x] Buat repository cuti.
- [x] Buat repository referensi.
- [x] Gunakan `EmployeeRepository.GetByNIP` sebagai lookup identitas untuk autentikasi.
- [x] Tambahkan pencarian dan pagination pada daftar pegawai.
- [x] Tambahkan filter dan scope OPD/pemilik pada daftar cuti.
- [x] Tambahkan lock baris pegawai untuk proses verifikasi.

## 5. Middleware Autentikasi

- [x] Buat endpoint parsing Bearer token.
- [x] Validasi signature JWT.
- [x] Validasi masa berlaku JWT.
- [x] Validasi claim `sub`.
- [x] Validasi claim `nip`.
- [x] Validasi claim `role`.
- [x] Validasi claim `kode_opd`.
- [x] Buat middleware `AuthRequired`.
- [x] Buat middleware `RoleRequired(1)`.
- [x] Return `401` jika token tidak ada atau tidak valid.
- [x] Return `403` jika role tidak berhak.
- [x] Baca identitas pengguna dari claims, bukan dari body request.

## 6. Endpoint Autentikasi

### 6.1 Login

- [x] Buat `POST /api/auth/login`.
- [x] Terima field `nip` dan `password`.
- [x] Validasi format JSON request.
- [x] Cari pegawai berdasarkan NIP.
- [x] Cocokkan password menggunakan bcrypt.
- [x] Buat JWT berisi `sub`, `nip`, `role`, `kode_opd`, dan `exp`.
- [x] Return `200` dengan token dan data pengguna.
- [x] Return `401` untuk NIP atau password salah.

### 6.2 Profil

- [x] Buat `GET /api/auth/me`.
- [x] Ambil identitas dari JWT.
- [x] Return data OPD pengguna.
- [x] Hitung sisa kuota CT.
- [x] Hitung sisa kuota CB.
- [x] Hitung sisa kuota CM.
- [x] Return `null` untuk CS dan CAP.
- [x] Tandai `ct_nonaktif` jika Cuti Besar sudah disetujui pada tahun berjalan.

## 7. Endpoint Referensi

### 7.1 OPD

- [x] Buat `GET /api/opd`.
- [x] Batasi endpoint pada pengguna yang sudah login.
- [x] Return kode dan nama OPD.

### 7.2 Jenis Cuti

- [x] Buat `GET /api/jenis-cuti`.
- [x] Batasi endpoint pada pengguna yang sudah login.
- [x] Return kuota tahunan.
- [x] Return cara hitung hari.
- [x] Return status potong kuota.
- [x] Return status wajib lampiran.

## 8. Endpoint Master Pegawai

- [x] Tambahkan middleware `RoleRequired(1)` pada seluruh endpoint pegawai.
- [x] Buat `GET /api/pegawai`.
- [x] Tambahkan filter `search`.
- [x] Tambahkan filter `page`.
- [x] Tambahkan filter `limit`.
- [x] Filter seluruh query berdasarkan `kode_opd` dari JWT.
- [x] Buat `POST /api/pegawai`.
- [x] Ambil `kode_opd` dari JWT, bukan dari body.
- [x] Password awal pegawai baru sama dengan NIP.
- [x] Hash password menggunakan bcrypt.
- [x] Validasi NIP tepat 18 digit dan hanya angka.
- [x] Pastikan NIP unik.
- [x] Return `409` jika NIP duplikat.
- [x] Validasi nama wajib diisi.
- [x] Validasi role bernilai `1` atau `2`.
- [x] Validasi CT terpakai bernilai 0–12.
- [x] Buat `GET /api/pegawai/{id}`.
- [x] Pastikan pegawai berada dalam OPD admin.
- [x] Return `404` untuk pegawai di luar scope.
- [x] Buat `PUT /api/pegawai/{id}`.
- [x] Pastikan pegawai berada dalam OPD admin.
- [x] Buat `DELETE /api/pegawai/{id}`.
- [x] Admin tidak dapat menghapus dirinya sendiri.
- [x] Blokir penghapusan jika pegawai memiliki riwayat cuti.
- [x] Return `409` jika pegawai masih memiliki riwayat pengajuan.

## 9. Perhitungan Hari Cuti

- [x] Buat unit test fungsi perhitungan hari.
- [x] Validasi tanggal awal tidak boleh lebih besar dari tanggal akhir.
- [x] Buat mode perhitungan `KALENDER`.
- [x] Buat mode perhitungan `KERJA`.
- [x] Hitung CS dan CM dengan hari kalender inklusif.
- [x] Hitung CT, CAP, dan CB dengan hari kerja Senin–Jumat.
- [x] Abaikan Sabtu dan Minggu untuk mode hari kerja.
- [x] Return error jika tanggal tidak valid.
- [x] Return error jika jumlah hari hasil perhitungan adalah nol.
- [x] Hitung ulang jumlah hari di Backend pada proses create dan update.
- [x] Jangan percaya nilai jumlah hari dari request atau Frontend.

## 10. Perhitungan Kuota

- [x] Buat fungsi hitung kuota per jenis cuti.
- [x] Tentukan tahun kuota dari tahun `tanggal_awal`.
- [x] Return `null` untuk CS dan CAP.
- [x] Hitung kuota CT awal ditambah pengajuan CT berstatus 2 pada tahun berjalan.
- [x] Hitung kuota CB berdasarkan pengajuan berstatus 2 pada tahun berjalan.
- [x] Hitung kuota CM berdasarkan pengajuan berstatus 2 pada tahun berjalan.
- [x] Pastikan sisa kuota tidak bernilai negatif.
- [x] Tambahkan aturan Cuti Besar menonaktifkan CT pada tahun berjalan.
- [x] Pastikan CT kembali normal pada tahun berikutnya.
- [x] Tolak pengajuan CT dengan `422` jika ada CB disetujui pada tahun yang sama.
- [x] Cek kuota saat pengajuan dibuat.
- [x] Cek ulang kuota saat pengajuan disetujui.
- [x] Jangan mengurangi kuota pada status PENGAJUAN atau DITOLAK.
- [x] Jangan mengurangi kuota dua kali pada proses persetujuan.

## 11. Validasi Pengajuan Cuti

- [x] Buat validasi pemilik atau target pegawai berdasarkan role.
- [x] Pegawai selalu menggunakan identitas `sub` dari JWT.
- [x] Abaikan atau tolak `pegawai_id` dari Pegawai.
- [x] Admin hanya dapat memilih pegawai dalam OPD-nya.
- [x] Pastikan jenis cuti valid.
- [x] Validasi tanggal awal dan tanggal akhir.
- [x] Hitung jumlah hari di Backend.
- [x] Cek jumlah hari tidak boleh nol.
- [x] Cek kuota CT, CB, atau CM sesuai jenis cuti.
- [x] Implementasi overlap sebagai nilai plus jika memungkinkan.
- [x] Untuk anti-overlap, cek status PENGAJUAN atau DISETUJUI milik pegawai yang sama.
- [x] Return `422` untuk pelanggaran aturan bisnis.

## 12. Upload Lampiran PDF

- [x] Buat endpoint create/update menerima `multipart/form-data`.
- [x] Lampiran wajib untuk kode jenis `CS`.
- [x] Lampiran tidak diwajibkan untuk jenis lain.
- [x] Abaikan atau hapus lampiran bila dikirim untuk jenis selain CS.
- [x] Validasi ukuran maksimum 2 MB.
- [x] Validasi ekstensi file `.pdf`.
- [x] Validasi MIME type PDF.
- [x] Validasi magic bytes diawali `%PDF`.
- [x] Return `422` untuk PDF tidak valid.
- [x] Buat nama file acak, misalnya menggunakan UUID.
- [x] Simpan metadata nama asli, ukuran, dan path lampiran.
- [x] Simpan lampiran pada volume atau direktori upload.
- [x] Pastikan nama file tidak berasal dari input pengguna.
- [ ] Pastikan file dapat dibaca dari proses Docker.

## 13. Endpoint Pengajuan dan Laporan Cuti

### 13.1 Membuat Pengajuan

- [x] Buat `POST /api/cuti`.
- [x] Untuk Pegawai, paksa `pegawai_id` menjadi `sub` dari JWT.
- [x] Untuk Admin, validasi pegawai target berada dalam OPD Admin.
- [x] Simpan `kode_opd` sebagai snapshot OPD pegawai.
- [x] Simpan `dibuat_oleh` dari identitas pengguna.
- [x] Simpan status awal `1`.
- [x] Simpan lampiran setelah semua validasi berhasil.
- [x] Return `201` beserta data pengajuan.

### 13.2 Mengubah Pengajuan

- [x] Buat `PUT /api/cuti/{id}`.
- [x] Pastikan data pengajuan berada dalam scope pengguna.
- [x] Pastikan status pengajuan adalah `1`.
- [x] Return `422` jika status bukan `1`.
- [x] Validasi ulang tanggal, jumlah hari, kuota, dan lampiran.
- [x] Ubah lampiran lama hanya jika lampiran baru diterima dan valid.
- [x] Pastikan pengajuan berstatus `2` bersifat final.

### 13.3 Mengambil Pengajuan

- [x] Buat `GET /api/cuti`.
- [x] Filter berdasarkan `tanggal_dari`.
- [x] Filter berdasarkan `tanggal_sampai`.
- [x] Filter berdasarkan `kode_jenis`.
- [x] Filter berdasarkan `status`.
- [x] Tambahkan filter `pegawai_id` khusus Admin.
- [x] Implementasi irisan rentang tanggal.
- [x] Untuk Admin, filter seluruh query berdasarkan `kode_opd`.
- [x] Untuk Pegawai, filter seluruh query berdasarkan `pegawai_id` miliknya.
- [x] Buat `GET /api/cuti/{id}`.
- [x] Return `404` atau `403` untuk data lintas OPD atau lintas pemilik.

### 13.4 Menghapus Pengajuan

- [x] Buat `DELETE /api/cuti/{id}` hanya untuk Admin.
- [x] Pastikan pengajuan berada dalam OPD Admin.
- [x] Return `422` jika status pengajuan adalah `2`.
- [x] Izinkan hapus hanya status `1` atau `3`.
- [x] Hapus file lampiran saat pengajuan dihapus.
- [x] Pastikan penghapusan data lampiran dan pengajuan konsisten.

## 14. Lampiran Cuti

- [x] Buat `GET /api/cuti/{id}/lampiran`.
- [x] Validasi scope OPD atau pemilik.
- [x] Pastikan lampiran tersedia.
- [x] Return `404` jika lampiran tidak ada.
- [x] Set `Content-Type: application/pdf`.
- [x] Set `Content-Disposition: inline`.
- [x] Tambahkan `?download=1` sebagai download bila diperlukan.
- [x] Lindungi akses lintas OPD dan lintas pemilik.

## 15. Endpoint Verifikasi

- [x] Buat `PATCH /api/cuti/{id}/verifikasi`.
- [x] Batasi endpoint pada Admin OPD.
- [x] Pastikan pengajuan berada dalam OPD Admin.
- [x] Validasi body berisi status `2` atau `3`.
- [x] Pastikan pengajuan masih berstatus `1`.
- [x] Return `422` jika pengajuan sudah diverifikasi.
- [x] Untuk penolakan, update status menjadi `3`.
- [x] Untuk penolakan, jangan mengubah kuota.
- [x] Isi `diverifikasi_oleh` dengan ID Admin.
- [x] Isi `diverifikasi_at` dengan waktu verifikasi.

### 15.1 Persetujuan dengan Transaksi

- [x] Mulai transaksi database.
- [x] Ambil baris pegawai dengan `SELECT ... FOR UPDATE`.
- [x] Ambil ulang jenis cuti.
- [x] Hitung ulang jumlah hari dari tanggal.
- [x] Hitung ulang sisa kuota.
- [x] Terapkan aturan CB menonaktifkan CT.
- [x] Return `422` jika kuota tidak cukup.
- [x] Pastikan transaksi rollback jika validasi gagal.
- [x] Update status pengajuan menjadi `2`.
- [x] Isi verifier dan waktu verifikasi.
- [x] Commit transaksi jika valid.
- [x] Pastikan kuota tidak dipotong dua kali.

## 16. Scoping OPD dan Keamanan

- [x] Ambil `kode_opd` dari claims JWT.
- [x] Tambahkan filter OPD pada seluruh daftar Admin.
- [x] Tambahkan filter `pegawai_id` pada seluruh daftar Pegawai.
- [x] Jangan menerima `kode_opd` dari body sebagai sumber kebenaran.
- [x] Tambahkan pengecekan akses pada endpoint detail.
- [x] Gunakan `404` atau `403` secara konsisten untuk lintas scope.
- [x] Batasi CRUD pegawai pada Admin OPD.
- [x] Batasi verifikasi pada Admin OPD.
- [x] Batasi penghapusan pada Admin OPD.
- [x] Gunakan CORS terbatas pada origin Frontend.
- [ ] Pisahkan JWT secret dari kode sumber.
- [x] Batasi ukuran multipart upload.
- [ ] Tambahkan timeout atau time limit bila perlu.

## 17. Dokumentasi API

- [x] Pilih OpenAPI.
- [x] Dokumentasikan seluruh endpoint autentikasi.
- [x] Dokumentasikan seluruh endpoint master pegawai.
- [x] Dokumentasikan seluruh endpoint cuti.
- [x] Dokumentasikan endpoint lampiran.
- [x] Dokumentasikan endpoint verifikasi.
- [x] Tambahkan contoh request login.
- [x] Tambahkan contoh request multipart.
- [x] Tambahkan skema Bearer JWT.
- [x] Tambahkan contoh respons sukses.
- [x] Tambahkan contoh respons gagal `400`, `401`, `403`, `404`, `409`, dan `422`.
- [x] Letakkan dokumentasi pada `backend/docs/openapi.yaml`.

## 18. Docker dan Konfigurasi

- [x] Buat `backend/Dockerfile`.
- [x] Buat file compose service Backend.
- [x] Buat file compose service database.
- [x] Tambahkan migration pada startup atau service terpisah.
- [x] Tambahkan seeder pada startup atau service terpisah.
- [x] Tambahkan volume upload.
- [x] Tambahkan health check database.
- [x] Pastikan Backend menunggu database siap.
- [ ] Uji startup dengan database kosong.
- [x] Pastikan seluruh kredensial berasal dari environment.
- [x] Pastikan Backend dapat diakses dari Frontend.
- [x] Batasi CORS pada `CORS_ORIGIN`.

## 19. Unit Test dan Pengujian API

### 19.1 Unit Test

- [x] Test perhitungan hari CS 12–13 Desember.
- [x] Test perhitungan hari CT 14–18 Desember.
- [x] Test CT Sabtu–Minggu menghasilkan nol.
- [x] Test tanggal akhir lebih kecil dari tanggal awal.
- [x] Test sisa kuota CT awal.
- [x] Test aturan Cuti Besar menonaktifkan CT.
- [x] Test CT kembali normal pada tahun berikutnya.
- [x] Test CS dan CAP tidak memotong kuota.

### 19.2 Pengujian Skenario

- [x] Joko Anwar login sebagai Admin OPD 145.
- [x] Roby Darwis login sebagai Pegawai.
- [x] Admin melihat hanya pegawai dalam OPD-nya.
- [x] Roby mengajukan CT 14–18 Desember dan mendapat status 1.
- [x] Kuota Roby belum berubah saat pengajuan dibuat.
- [x] Roby mengajukan CT akhir pekan dan mendapat `422`.
- [x] Roby mengajukan CS tanpa PDF dan mendapat `422`.
- [x] Roby mengajukan CS dengan file `.jpg` dan mendapat `422`.
- [x] Roby mengajukan CS dengan PDF 3 MB dan mendapat `422`.
- [x] Roby mengajukan CS dengan PDF 1 MB dan mendapat jumlah hari 2.
- [x] Mahmud dengan sisa CT 0 tidak dapat mengajukan CT.
- [x] Tika hanya dapat memiliki satu dari dua pengajuan CT disetujui bila kuota tidak cukup.
- [x] Cuti Besar Rina menonaktifkan CT tahun 2026.
- [x] Rina dapat mengajukan CT tahun 2027.
- [x] Penolakan tidak mengubah kuota.
- [x] Pengajuan berstatus 2 tidak dapat diedit.
- [x] Pengajuan berstatus 2 tidak dapat dihapus.
- [x] Pegawai tidak dapat mengakses endpoint pegawai.
- [x] Pegawai tidak dapat menghapus pengajuan milik orang lain.
- [x] Admin OPD 145 tidak dapat membuka pengajuan OPD 147.

## 20. Validasi Akhir

- [x] Jalankan migration dari database kosong.
- [x] Jalankan seeder dari database kosong.
- [ ] Jalankan backend dari Docker Compose.
- [x] Uji login dengan seluruh role.
- [ ] Uji seluruh endpoint wajib.
- [x] Uji format respons API.
- [ ] Uji semua aturan kuota.
- [ ] Uji semua aturan status.
- [x] Uji upload dan preview PDF.
- [x] Uji pembatasan role dan OPD.
- [x] Uji transaksi verifikasi.
- [ ] Pastikan tidak ada credential dalam source code.
- [ ] Pastikan README berisi akun uji dan catatan asumsi.
