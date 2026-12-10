package repository

import (
	"reflect"
	"testing"
	"time"

	"pengajuan-cuti/backend/internal/model"
)

func TestBuildLeaveWhereKeepsOPDScopeAndFilters(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	status := model.LeaveStatusPengajuan
	employeeID := int64(42)

	where, args := buildLeaveWhere("c.kode_opd", 145, LeaveFilter{
		StartDate:  &start,
		EndDate:    &end,
		LeaveType:  "CT",
		Status:     &status,
		EmployeeID: &employeeID,
	})

	wantWhere := "c.kode_opd = $1 AND c.tanggal_akhir >= $2 AND c.tanggal_awal <= $3 AND c.kode_jenis = $4 AND c.status = $5 AND c.pegawai_id = $6"
	wantArgs := []any{145, start, end, "CT", status, employeeID}
	if where != wantWhere {
		t.Fatalf("where = %q, want %q", where, wantWhere)
	}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", args, wantArgs)
	}
}

func TestBuildLeaveWhereDoesNotApplyEmployeeFilterToSelfScope(t *testing.T) {
	employeeID := int64(42)
	where, args := buildLeaveWhere("c.pegawai_id", employeeID, LeaveFilter{EmployeeID: &employeeID})
	if where != "c.pegawai_id = $1" {
		t.Fatalf("where = %q, want employee scope only", where)
	}
	if !reflect.DeepEqual(args, []any{employeeID}) {
		t.Fatalf("args = %#v, want only employee scope", args)
	}
}
