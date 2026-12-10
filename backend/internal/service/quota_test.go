package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"pengajuan-cuti/backend/internal/model"
)

type fakeQuotaRepository struct {
	approvedDays  map[string]int
	approvedTypes map[string]bool
}

func (f fakeQuotaRepository) SumApprovedDays(_ context.Context, _ int64, leaveType string, _ int) (int, error) {
	return f.approvedDays[leaveType], nil
}

func (f fakeQuotaRepository) HasApprovedType(_ context.Context, _ int64, leaveType string, _ int) (bool, error) {
	return f.approvedTypes[leaveType], nil
}

type fakeLeaveTypeRepository struct {
	leaveTypes []model.LeaveType
}

func (f fakeLeaveTypeRepository) ListLeaveTypes(context.Context) ([]model.LeaveType, error) {
	return f.leaveTypes, nil
}

func TestQuotaForEmployeeAppliesInitialCTUsageOnlyIn2026(t *testing.T) {
	service := NewQuotaService(
		fakeQuotaRepository{approvedDays: map[string]int{"CT": 2, "CB": 4, "CM": 10}},
		fakeLeaveTypeRepository{leaveTypes: testLeaveTypes()},
	)
	employee := model.Employee{ID: 1, CTUsedInitial: 5}

	quota2026, err := service.ForEmployee(context.Background(), employee, 2026)
	if err != nil {
		t.Fatalf("ForEmployee(2026) error = %v", err)
	}
	if got := *quota2026.Remaining["CT"]; got != 5 {
		t.Errorf("2026 CT remaining = %d, want 5", got)
	}
	if got := *quota2026.Remaining["CB"]; got != 36 {
		t.Errorf("CB remaining = %d, want 36", got)
	}
	if got := *quota2026.Remaining["CM"]; got != 80 {
		t.Errorf("CM remaining = %d, want 80", got)
	}
	if quota2026.Remaining["CS"] != nil || quota2026.Remaining["CAP"] != nil {
		t.Errorf("unlimited quotas should be null: %+v", quota2026.Remaining)
	}

	quota2027, err := service.ForEmployee(context.Background(), employee, 2027)
	if err != nil {
		t.Fatalf("ForEmployee(2027) error = %v", err)
	}
	if got := *quota2027.Remaining["CT"]; got != 10 {
		t.Errorf("2027 CT remaining = %d, want 10", got)
	}
}

func TestQuotaForEmployeeDisablesCTAfterApprovedCB(t *testing.T) {
	service := NewQuotaService(
		fakeQuotaRepository{approvedTypes: map[string]bool{"CB": true}},
		fakeLeaveTypeRepository{leaveTypes: testLeaveTypes()},
	)
	quota, err := service.ForEmployee(context.Background(), model.Employee{ID: 2, CTUsedInitial: 8}, 2026)
	if err != nil {
		t.Fatalf("ForEmployee() error = %v", err)
	}
	if !quota.CTInactive || quota.Remaining["CT"] == nil || *quota.Remaining["CT"] != 0 {
		t.Fatalf("Cuti Tahunan should be inactive with zero quota: %+v", quota)
	}
}

func TestCurrentJakartaYear(t *testing.T) {
	now := time.Date(2026, time.December, 31, 18, 0, 0, 0, time.UTC)
	year, err := CurrentJakartaYear(now)
	if err != nil {
		t.Fatalf("CurrentJakartaYear() error = %v", err)
	}
	if year != 2027 {
		t.Fatalf("CurrentJakartaYear() = %d, want 2027", year)
	}
}

func TestValidateLeaveQuota(t *testing.T) {
	remaining := 2
	tests := []struct {
		name      string
		snapshot  QuotaSnapshot
		leaveType string
		days      int
		wantErr   error
	}{
		{
			name:      "within quota",
			snapshot:  QuotaSnapshot{Remaining: map[string]*int{"CT": &remaining}},
			leaveType: "CT",
			days:      2,
		},
		{
			name:      "unlimited leave",
			snapshot:  QuotaSnapshot{Remaining: map[string]*int{"CS": nil}},
			leaveType: "CS",
			days:      10,
		},
		{
			name:      "insufficient quota",
			snapshot:  QuotaSnapshot{Remaining: map[string]*int{"CT": &remaining}},
			leaveType: "CT",
			days:      3,
			wantErr:   ErrInsufficientQuota,
		},
		{
			name:      "CT disabled by approved CB",
			snapshot:  QuotaSnapshot{Remaining: map[string]*int{"CT": &remaining}, CTInactive: true},
			leaveType: "CT",
			days:      1,
			wantErr:   ErrCTInactive,
		},
		{
			name:      "zero days",
			snapshot:  QuotaSnapshot{Remaining: map[string]*int{"CS": nil}},
			leaveType: "CS",
			days:      0,
			wantErr:   ErrZeroLeaveDays,
		},
		{
			name:      "unknown leave type",
			snapshot:  QuotaSnapshot{Remaining: map[string]*int{}},
			leaveType: "UNKNOWN",
			days:      1,
			wantErr:   ErrUnknownQuotaType,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateLeaveQuota(tt.snapshot, tt.leaveType, tt.days)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateLeaveQuota() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func testLeaveTypes() []model.LeaveType {
	ctQuota, cbQuota, cmQuota := 12, 40, 90
	return []model.LeaveType{
		{Code: "CT", AnnualQuota: &ctQuota, DeductsQuota: true},
		{Code: "CS"},
		{Code: "CAP"},
		{Code: "CB", AnnualQuota: &cbQuota, DeductsQuota: true},
		{Code: "CM", AnnualQuota: &cmQuota, DeductsQuota: true},
	}
}
