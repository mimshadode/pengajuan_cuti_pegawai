package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"pengajuan-cuti/backend/internal/model"
)

type LeaveRepository struct {
	db *sql.DB
}

var ErrLeaveNotDeletable = errors.New("leave application cannot be deleted in its current status")

type LeaveFilter struct {
	StartDate  *time.Time
	EndDate    *time.Time
	LeaveType  string
	Status     *model.LeaveStatus
	EmployeeID *int64
}

func NewLeaveRepository(db *sql.DB) *LeaveRepository {
	return &LeaveRepository{db: db}
}

func (r *LeaveRepository) ListForOPD(ctx context.Context, opdCode int, filter LeaveFilter, page, limit int) ([]model.LeaveApplication, int64, error) {
	return r.list(ctx, "c.kode_opd", opdCode, filter, page, limit)
}

func (r *LeaveRepository) ListForEmployee(ctx context.Context, employeeID int64, filter LeaveFilter, page, limit int) ([]model.LeaveApplication, int64, error) {
	return r.list(ctx, "c.pegawai_id", employeeID, filter, page, limit)
}

func (r *LeaveRepository) GetByIDForOPD(ctx context.Context, id int64, opdCode int) (model.LeaveApplication, error) {
	return r.getOne(ctx, "c.id = $1 AND c.kode_opd = $2", id, opdCode)
}

func (r *LeaveRepository) GetByIDForEmployee(ctx context.Context, id, employeeID int64) (model.LeaveApplication, error) {
	return r.getOne(ctx, "c.id = $1 AND c.pegawai_id = $2", id, employeeID)
}

func (r *LeaveRepository) GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id int64, opdCode int) (model.LeaveApplication, error) {
	return scanLeaveApplication(tx.QueryRowContext(ctx, leaveSelect+`
		WHERE c.id = $1 AND c.kode_opd = $2
		FOR UPDATE OF c
	`, id, opdCode))
}

func (r *LeaveRepository) Create(ctx context.Context, application model.LeaveApplication) (model.LeaveApplication, error) {
	row := r.db.QueryRowContext(ctx, `
		WITH inserted AS (
			INSERT INTO pengajuan_cuti (
				pegawai_id, kode_opd, kode_jenis, tanggal_awal, tanggal_akhir, jumlah_hari,
				lampiran_path, lampiran_nama, lampiran_size, status, dibuat_oleh
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 1, $10)
			RETURNING *
		)
	`+leaveSelectFrom("inserted"), application.EmployeeID, application.OPDCode,
		application.LeaveTypeCode, application.StartDate, application.EndDate, application.DayCount,
		application.AttachmentPath, application.AttachmentName, application.AttachmentSize, application.CreatedBy)
	return scanLeaveApplication(row)
}

func (r *LeaveRepository) UpdatePending(ctx context.Context, application model.LeaveApplication, scopeColumn string, scopeValue any) (model.LeaveApplication, error) {
	if scopeColumn != "pegawai_id" && scopeColumn != "kode_opd" {
		return model.LeaveApplication{}, errors.New("invalid leave scope")
	}
	row := r.db.QueryRowContext(ctx, `
		WITH updated AS (
			UPDATE pengajuan_cuti c
			SET kode_jenis = $1, tanggal_awal = $2, tanggal_akhir = $3, jumlah_hari = $4,
				lampiran_path = $5, lampiran_nama = $6, lampiran_size = $7, updated_at = CURRENT_TIMESTAMP
			WHERE c.id = $8 AND c.`+scopeColumn+` = $9 AND c.status = 1
			RETURNING c.*
		)
	`+leaveSelectFrom("updated"), application.LeaveTypeCode, application.StartDate, application.EndDate,
		application.DayCount, application.AttachmentPath, application.AttachmentName, application.AttachmentSize,
		application.ID, scopeValue)
	return scanLeaveApplication(row)
}

func (r *LeaveRepository) SetStatus(ctx context.Context, tx *sql.Tx, id int64, opdCode int, status model.LeaveStatus, verifierID int64, dayCount int) error {
	result, err := tx.ExecContext(ctx, `
		UPDATE pengajuan_cuti
		SET status = $1, diverifikasi_oleh = $2, diverifikasi_at = CURRENT_TIMESTAMP,
			jumlah_hari = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4 AND kode_opd = $5 AND status = 1
	`, status, verifierID, dayCount, id, opdCode)
	if err != nil {
		return fmt.Errorf("update leave verification status: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read leave verification update count: %w", err)
	}
	if rowsAffected != 1 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *LeaveRepository) DeleteIfAllowed(ctx context.Context, id int64, opdCode int) (model.LeaveApplication, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.LeaveApplication{}, fmt.Errorf("begin leave deletion: %w", err)
	}
	defer tx.Rollback()

	application, err := r.GetByIDForUpdate(ctx, tx, id, opdCode)
	if err != nil {
		return model.LeaveApplication{}, err
	}
	if application.Status != model.LeaveStatusPengajuan && application.Status != model.LeaveStatusDitolak {
		return model.LeaveApplication{}, ErrLeaveNotDeletable
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM pengajuan_cuti WHERE id = $1 AND kode_opd = $2", id, opdCode); err != nil {
		return model.LeaveApplication{}, fmt.Errorf("delete leave application: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return model.LeaveApplication{}, fmt.Errorf("commit leave deletion: %w", err)
	}
	return application, nil
}

func (r *LeaveRepository) HasOverlappingActive(ctx context.Context, employeeID int64, startDate, endDate time.Time, excludeID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pengajuan_cuti
			WHERE pegawai_id = $1 AND status IN (1, 2)
				AND tanggal_awal <= $2 AND tanggal_akhir >= $3
				AND id <> $4
		)
	`, employeeID, endDate, startDate, excludeID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check overlapping leave applications: %w", err)
	}
	return exists, nil
}

func (r *LeaveRepository) SumApprovedDays(ctx context.Context, employeeID int64, leaveType string, year int) (int, error) {
	var total int
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(jumlah_hari), 0)
		FROM pengajuan_cuti
		WHERE pegawai_id = $1 AND kode_jenis = $2 AND status = $3
			AND EXTRACT(YEAR FROM tanggal_awal) = $4
	`, employeeID, leaveType, model.LeaveStatusDisetujui, year).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("sum approved leave days: %w", err)
	}
	return total, nil
}

func (r *LeaveRepository) HasApprovedType(ctx context.Context, employeeID int64, leaveType string, year int) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM pengajuan_cuti
			WHERE pegawai_id = $1 AND kode_jenis = $2 AND status = $3
				AND EXTRACT(YEAR FROM tanggal_awal) = $4
		)
	`, employeeID, leaveType, model.LeaveStatusDisetujui, year).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check approved leave type: %w", err)
	}
	return exists, nil
}

func (r *LeaveRepository) list(ctx context.Context, scopeColumn string, scopeValue any, filter LeaveFilter, page, limit int) ([]model.LeaveApplication, int64, error) {
	_, limit, offset := normalizePagination(page, limit)
	where, args := buildLeaveWhere(scopeColumn, scopeValue, filter)
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM pengajuan_cuti c WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count leave applications: %w", err)
	}

	listArgs := append(append([]any(nil), args...), limit, offset)
	query := leaveSelect + " WHERE " + where +
		" ORDER BY c.tanggal_awal DESC, c.id DESC LIMIT $" + strconv.Itoa(len(args)+1) +
		" OFFSET $" + strconv.Itoa(len(args)+2)
	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list leave applications: %w", err)
	}
	defer rows.Close()

	applications := make([]model.LeaveApplication, 0)
	for rows.Next() {
		application, err := scanLeaveApplication(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan leave application: %w", err)
		}
		applications = append(applications, application)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate leave applications: %w", err)
	}
	return applications, total, nil
}

func (r *LeaveRepository) getOne(ctx context.Context, where string, id, scope any) (model.LeaveApplication, error) {
	return scanLeaveApplication(r.db.QueryRowContext(ctx, leaveSelect+" WHERE "+where, id, scope))
}

func buildLeaveWhere(scopeColumn string, scopeValue any, filter LeaveFilter) (string, []any) {
	conditions := []string{scopeColumn + " = $1"}
	args := []any{scopeValue}
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, "$"+strconv.Itoa(len(args))))
	}

	if filter.StartDate != nil {
		add("c.tanggal_akhir >= %s", *filter.StartDate)
	}
	if filter.EndDate != nil {
		add("c.tanggal_awal <= %s", *filter.EndDate)
	}
	if filter.LeaveType != "" {
		add("c.kode_jenis = %s", filter.LeaveType)
	}
	if filter.Status != nil {
		add("c.status = %s", *filter.Status)
	}
	if filter.EmployeeID != nil && scopeColumn == "c.kode_opd" {
		add("c.pegawai_id = %s", *filter.EmployeeID)
	}
	where := conditions[0]
	for _, condition := range conditions[1:] {
		where += " AND " + condition
	}
	return where, args
}

const leaveSelect = `
	SELECT c.id, c.pegawai_id, c.kode_opd, c.kode_jenis, c.tanggal_awal, c.tanggal_akhir,
		c.jumlah_hari, c.lampiran_path, c.lampiran_nama, c.lampiran_size, c.status,
		c.dibuat_oleh, c.diverifikasi_oleh, c.diverifikasi_at, c.created_at, c.updated_at,
		p.nip, p.nama, j.nama, o.nama
	FROM pengajuan_cuti c
	JOIN pegawai p ON p.id = c.pegawai_id
	JOIN jenis_cuti j ON j.kode = c.kode_jenis
	JOIN opd o ON o.kode = c.kode_opd
`

func leaveSelectFrom(source string) string {
	return `
		SELECT c.id, c.pegawai_id, c.kode_opd, c.kode_jenis, c.tanggal_awal, c.tanggal_akhir,
			c.jumlah_hari, c.lampiran_path, c.lampiran_nama, c.lampiran_size, c.status,
			c.dibuat_oleh, c.diverifikasi_oleh, c.diverifikasi_at, c.created_at, c.updated_at,
			p.nip, p.nama, j.nama, o.nama
		FROM ` + source + ` c
		JOIN pegawai p ON p.id = c.pegawai_id
		JOIN jenis_cuti j ON j.kode = c.kode_jenis
		JOIN opd o ON o.kode = c.kode_opd
	`
}

func scanLeaveApplication(row rowScanner) (model.LeaveApplication, error) {
	var application model.LeaveApplication
	var attachmentPath, attachmentName sql.NullString
	var attachmentSize sql.NullInt64
	var verifiedBy sql.NullInt64
	var verifiedAt sql.NullTime
	if err := row.Scan(
		&application.ID,
		&application.EmployeeID,
		&application.OPDCode,
		&application.LeaveTypeCode,
		&application.StartDate,
		&application.EndDate,
		&application.DayCount,
		&attachmentPath,
		&attachmentName,
		&attachmentSize,
		&application.Status,
		&application.CreatedBy,
		&verifiedBy,
		&verifiedAt,
		&application.CreatedAt,
		&application.UpdatedAt,
		&application.EmployeeNIP,
		&application.EmployeeName,
		&application.LeaveTypeName,
		&application.OPDName,
	); err != nil {
		return model.LeaveApplication{}, err
	}
	if attachmentPath.Valid {
		application.AttachmentPath = &attachmentPath.String
	}
	if attachmentName.Valid {
		application.AttachmentName = &attachmentName.String
	}
	if attachmentSize.Valid {
		application.AttachmentSize = &attachmentSize.Int64
	}
	if verifiedBy.Valid {
		application.VerifiedBy = &verifiedBy.Int64
	}
	if verifiedAt.Valid {
		application.VerifiedAt = &verifiedAt.Time
	}
	return application, nil
}
