package model

import "time"

type Role int16

const (
	RoleAdminKepegawaian Role = 1
	RolePegawai          Role = 2
)

type LeaveStatus int16

const (
	LeaveStatusPengajuan LeaveStatus = 1
	LeaveStatusDisetujui LeaveStatus = 2
	LeaveStatusDitolak   LeaveStatus = 3
)

type DayCountMode string

const (
	DayCountKerja    DayCountMode = "KERJA"
	DayCountKalender DayCountMode = "KALENDER"
)

type OPD struct {
	Code int    `json:"kode"`
	Name string `json:"nama"`
}

type LeaveType struct {
	Code               string       `json:"kode"`
	Name               string       `json:"nama"`
	AnnualQuota        *int         `json:"kuota_tahunan"`
	DeductsQuota       bool         `json:"potong_kuota"`
	DayCount           DayCountMode `json:"hitung_hari"`
	AttachmentRequired bool         `json:"wajib_lampiran"`
}

type Employee struct {
	ID            int64     `json:"id"`
	NIP           string    `json:"nip"`
	Name          string    `json:"nama"`
	PasswordHash  string    `json:"-"`
	OPDCode       int       `json:"kode_opd"`
	Role          Role      `json:"role"`
	CTUsedInitial int       `json:"ct_terpakai_awal"`
	RemainingCT   *int      `json:"sisa_kuota_ct,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type LeaveApplication struct {
	ID             int64       `json:"id"`
	EmployeeID     int64       `json:"pegawai_id"`
	OPDCode        int         `json:"kode_opd"`
	LeaveTypeCode  string      `json:"kode_jenis"`
	StartDate      time.Time   `json:"tanggal_awal"`
	EndDate        time.Time   `json:"tanggal_akhir"`
	DayCount       int         `json:"jumlah_hari"`
	AttachmentPath *string     `json:"-"`
	AttachmentName *string     `json:"lampiran_nama"`
	AttachmentSize *int64      `json:"lampiran_size"`
	Status         LeaveStatus `json:"status"`
	CreatedBy      int64       `json:"dibuat_oleh"`
	VerifiedBy     *int64      `json:"diverifikasi_oleh"`
	VerifiedAt     *time.Time  `json:"diverifikasi_at"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
	EmployeeNIP    string      `json:"nip,omitempty"`
	EmployeeName   string      `json:"nama_pegawai,omitempty"`
	LeaveTypeName  string      `json:"nama_jenis,omitempty"`
	OPDName        string      `json:"nama_opd,omitempty"`
}
