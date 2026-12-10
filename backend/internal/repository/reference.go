package repository

import (
	"context"
	"database/sql"
	"fmt"

	"pengajuan-cuti/backend/internal/model"
)

type ReferenceRepository struct {
	db *sql.DB
}

func NewReferenceRepository(db *sql.DB) *ReferenceRepository {
	return &ReferenceRepository{db: db}
}

func (r *ReferenceRepository) GetOPDByCode(ctx context.Context, code int) (model.OPD, error) {
	var opd model.OPD
	err := r.db.QueryRowContext(ctx, "SELECT kode, nama FROM opd WHERE kode = $1", code).Scan(&opd.Code, &opd.Name)
	if err != nil {
		return model.OPD{}, fmt.Errorf("get OPD %d: %w", code, err)
	}
	return opd, nil
}

func (r *ReferenceRepository) GetLeaveTypeByCode(ctx context.Context, code string) (model.LeaveType, error) {
	var leaveType model.LeaveType
	var quota sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
		SELECT kode, nama, kuota_tahunan, potong_kuota, hitung_hari, wajib_lampiran
		FROM jenis_cuti
		WHERE kode = $1
	`, code).Scan(
		&leaveType.Code,
		&leaveType.Name,
		&quota,
		&leaveType.DeductsQuota,
		&leaveType.DayCount,
		&leaveType.AttachmentRequired,
	)
	if err != nil {
		return model.LeaveType{}, fmt.Errorf("get leave type %s: %w", code, err)
	}
	if quota.Valid {
		value := int(quota.Int64)
		leaveType.AnnualQuota = &value
	}
	return leaveType, nil
}

func (r *ReferenceRepository) ListOPD(ctx context.Context) ([]model.OPD, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT kode, nama FROM opd ORDER BY kode")
	if err != nil {
		return nil, fmt.Errorf("list OPDs: %w", err)
	}
	defer rows.Close()

	opds := make([]model.OPD, 0)
	for rows.Next() {
		var opd model.OPD
		if err := rows.Scan(&opd.Code, &opd.Name); err != nil {
			return nil, fmt.Errorf("scan OPD: %w", err)
		}
		opds = append(opds, opd)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate OPDs: %w", err)
	}
	return opds, nil
}

func (r *ReferenceRepository) ListLeaveTypes(ctx context.Context) ([]model.LeaveType, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT kode, nama, kuota_tahunan, potong_kuota, hitung_hari, wajib_lampiran
		FROM jenis_cuti
		ORDER BY kode
	`)
	if err != nil {
		return nil, fmt.Errorf("list leave types: %w", err)
	}
	defer rows.Close()

	leaveTypes := make([]model.LeaveType, 0)
	for rows.Next() {
		var leaveType model.LeaveType
		var quota sql.NullInt64
		if err := rows.Scan(
			&leaveType.Code,
			&leaveType.Name,
			&quota,
			&leaveType.DeductsQuota,
			&leaveType.DayCount,
			&leaveType.AttachmentRequired,
		); err != nil {
			return nil, fmt.Errorf("scan leave type: %w", err)
		}
		if quota.Valid {
			value := int(quota.Int64)
			leaveType.AnnualQuota = &value
		}
		leaveTypes = append(leaveTypes, leaveType)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate leave types: %w", err)
	}
	return leaveTypes, nil
}
