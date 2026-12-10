package service

import (
	"context"
	"errors"
	"fmt"
	"time"
	_ "time/tzdata"

	"pengajuan-cuti/backend/internal/model"
)

type QuotaRepository interface {
	SumApprovedDays(ctx context.Context, employeeID int64, leaveType string, year int) (int, error)
	HasApprovedType(ctx context.Context, employeeID int64, leaveType string, year int) (bool, error)
}

type LeaveTypeRepository interface {
	ListLeaveTypes(ctx context.Context) ([]model.LeaveType, error)
}

type QuotaSnapshot struct {
	Remaining  map[string]*int
	CTInactive bool
}

var (
	ErrInsufficientQuota = errors.New("sisa kuota cuti tidak mencukupi")
	ErrCTInactive        = errors.New("cuti tahunan nonaktif pada tahun berjalan")
	ErrUnknownQuotaType  = errors.New("kuota jenis cuti tidak ditemukan")
)

type QuotaService struct {
	leaves     QuotaRepository
	leaveTypes LeaveTypeRepository
}

func NewQuotaService(leaves QuotaRepository, leaveTypes LeaveTypeRepository) *QuotaService {
	return &QuotaService{leaves: leaves, leaveTypes: leaveTypes}
}

func (s *QuotaService) ForEmployee(ctx context.Context, employee model.Employee, year int) (QuotaSnapshot, error) {
	if year < 1 {
		return QuotaSnapshot{}, ErrInvalidQuotaYear
	}
	leaveTypes, err := s.leaveTypes.ListLeaveTypes(ctx)
	if err != nil {
		return QuotaSnapshot{}, fmt.Errorf("load leave types for quota: %w", err)
	}

	snapshot := QuotaSnapshot{Remaining: make(map[string]*int, len(leaveTypes))}
	for _, leaveType := range leaveTypes {
		if !leaveType.DeductsQuota {
			snapshot.Remaining[leaveType.Code] = nil
			continue
		}
		if leaveType.AnnualQuota == nil {
			return QuotaSnapshot{}, fmt.Errorf("leave type %s deducts quota but has no annual quota", leaveType.Code)
		}

		if leaveType.Code == "CT" {
			hasApprovedCB, err := s.leaves.HasApprovedType(ctx, employee.ID, "CB", year)
			if err != nil {
				return QuotaSnapshot{}, err
			}
			if hasApprovedCB {
				zero := 0
				snapshot.Remaining[leaveType.Code] = &zero
				snapshot.CTInactive = true
				continue
			}
		}

		used, err := s.leaves.SumApprovedDays(ctx, employee.ID, leaveType.Code, year)
		if err != nil {
			return QuotaSnapshot{}, err
		}
		if leaveType.Code == "CT" && year == 2026 {
			used += employee.CTUsedInitial
		}
		remaining := *leaveType.AnnualQuota - used
		if remaining < 0 {
			remaining = 0
		}
		snapshot.Remaining[leaveType.Code] = &remaining
	}
	return snapshot, nil
}

func ValidateLeaveQuota(snapshot QuotaSnapshot, leaveType string, requestedDays int) error {
	if requestedDays <= 0 {
		return ErrZeroLeaveDays
	}
	remaining, ok := snapshot.Remaining[leaveType]
	if !ok {
		return ErrUnknownQuotaType
	}
	if leaveType == "CT" && snapshot.CTInactive {
		return ErrCTInactive
	}
	if remaining != nil && requestedDays > *remaining {
		return ErrInsufficientQuota
	}
	return nil
}

func CurrentJakartaYear(now time.Time) (int, error) {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return 0, fmt.Errorf("load Asia/Jakarta timezone: %w", err)
	}
	return now.In(location).Year(), nil
}

var ErrInvalidQuotaYear = errors.New("quota year must be positive")
