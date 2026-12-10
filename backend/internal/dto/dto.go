package dto

import "pengajuan-cuti/backend/internal/model"

type LoginRequest struct {
	NIP      string `json:"nip"`
	Password string `json:"password"`
}

type User struct {
	ID   int64      `json:"id"`
	NIP  string     `json:"nip"`
	Name string     `json:"nama"`
	Role model.Role `json:"role"`
	OPD  model.OPD  `json:"opd"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type ProfileResponse struct {
	ID         int64           `json:"id"`
	NIP        string          `json:"nip"`
	Name       string          `json:"nama"`
	Role       model.Role      `json:"role"`
	OPD        model.OPD       `json:"opd"`
	LeaveQuota map[string]*int `json:"sisa_kuota"`
	CTInactive bool            `json:"ct_nonaktif"`
}

type EmployeeRequest struct {
	NIP           string     `json:"nip"`
	Name          string     `json:"nama"`
	Role          model.Role `json:"role"`
	CTUsedInitial int        `json:"ct_terpakai"`
}

type LeaveRequest struct {
	LeaveTypeCode string `json:"kode_jenis"`
	StartDate     string `json:"tanggal_awal"`
	EndDate       string `json:"tanggal_akhir"`
	EmployeeID    *int64 `json:"pegawai_id,omitempty"`
}

type VerifyRequest struct {
	Status model.LeaveStatus `json:"status"`
}
