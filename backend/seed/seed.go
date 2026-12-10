package seed

import (
	"context"
	"database/sql"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type employee struct {
	nip       string
	name      string
	opdCode   int
	role      int
	usedLeave int
}

var employees = []employee{
	{nip: "199401302019021001", name: "JOKO ANWAR", opdCode: 145, role: 1, usedLeave: 5},
	{nip: "199110312019021003", name: "ROBY DARWIS", opdCode: 145, role: 2, usedLeave: 0},
	{nip: "199309062011011001", name: "ROCKY PUTIRAY", opdCode: 145, role: 2, usedLeave: 2},
	{nip: "199011192019021002", name: "SAMSUL BAHRI", opdCode: 145, role: 2, usedLeave: 10},
	{nip: "199704122015032001", name: "TIKA PUTRI", opdCode: 145, role: 2, usedLeave: 8},
	{nip: "199201182016041006", name: "DINA LARASATI", opdCode: 145, role: 2, usedLeave: 5},
	{nip: "199405212019021005", name: "BRAHIM RABAJ", opdCode: 145, role: 2, usedLeave: 1},
	{nip: "199410282010011003", name: "SUTIKNO", opdCode: 147, role: 1, usedLeave: 1},
	{nip: "199710042019021001", name: "CANDRA AJI", opdCode: 147, role: 2, usedLeave: 5},
	{nip: "199905272019032011", name: "SITI ROHANA", opdCode: 164, role: 1, usedLeave: 8},
	{nip: "199202062020122017", name: "MAHMUD", opdCode: 164, role: 2, usedLeave: 12},
	{nip: "199508172020121001", name: "AGUS SANTOSO", opdCode: 159, role: 1, usedLeave: 3},
	{nip: "199603122021012002", name: "RINA WIJAYA", opdCode: 159, role: 2, usedLeave: 0},
}

func Run(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}
	defer tx.Rollback()

	opds := []struct {
		code int
		name string
	}{
		{code: 145, name: "Dinas Komunikasi Informatika dan Persandian"},
		{code: 147, name: "Dinas Kesehatan"},
		{code: 164, name: "Dinas Pendidikan Pemuda dan Olahraga"},
		{code: 159, name: "Dinas Pemadam Kebakaran dan Penyelamatan"},
	}
	for _, opd := range opds {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO opd (kode, nama) VALUES ($1, $2)
			ON CONFLICT (kode) DO UPDATE SET nama = EXCLUDED.nama
		`, opd.code, opd.name); err != nil {
			return fmt.Errorf("seed OPD %d: %w", opd.code, err)
		}
	}

	leaveTypes := []struct {
		code        string
		name        string
		quota       sql.NullInt64
		deductQuota bool
		dayCount    string
		attachment  bool
	}{
		{code: "CT", name: "Cuti Tahunan", quota: sql.NullInt64{Int64: 12, Valid: true}, deductQuota: true, dayCount: "KERJA"},
		{code: "CS", name: "Cuti Sakit", quota: sql.NullInt64{}, dayCount: "KALENDER", attachment: true},
		{code: "CAP", name: "Cuti Alasan Penting", quota: sql.NullInt64{}, dayCount: "KERJA"},
		{code: "CB", name: "Cuti Besar", quota: sql.NullInt64{Int64: 40, Valid: true}, deductQuota: true, dayCount: "KERJA"},
		{code: "CM", name: "Cuti Melahirkan", quota: sql.NullInt64{Int64: 90, Valid: true}, deductQuota: true, dayCount: "KALENDER"},
	}
	for _, leaveType := range leaveTypes {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO jenis_cuti (kode, nama, kuota_tahunan, potong_kuota, hitung_hari, wajib_lampiran)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (kode) DO UPDATE SET
				nama = EXCLUDED.nama,
				kuota_tahunan = EXCLUDED.kuota_tahunan,
				potong_kuota = EXCLUDED.potong_kuota,
				hitung_hari = EXCLUDED.hitung_hari,
				wajib_lampiran = EXCLUDED.wajib_lampiran
		`, leaveType.code, leaveType.name, leaveType.quota, leaveType.deductQuota, leaveType.dayCount, leaveType.attachment); err != nil {
			return fmt.Errorf("seed leave type %s: %w", leaveType.code, err)
		}
	}

	for _, person := range employees {
		hash, err := bcrypt.GenerateFromPassword([]byte(person.nip), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash initial password for NIP %s: %w", person.nip, err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO pegawai (nip, nama, password_hash, kode_opd, role, ct_terpakai_awal)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (nip) DO NOTHING
		`, person.nip, person.name, string(hash), person.opdCode, person.role, person.usedLeave); err != nil {
			return fmt.Errorf("seed employee NIP %s: %w", person.nip, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}
	return nil
}
