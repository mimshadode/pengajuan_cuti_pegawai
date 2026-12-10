package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"pengajuan-cuti/backend/internal/model"
)

var (
	ErrEmployeeNIPConflict = errors.New("employee NIP already exists")
	ErrEmployeeHasHistory  = errors.New("employee has leave history")
)

type EmployeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) *EmployeeRepository {
	return &EmployeeRepository{db: db}
}

func (r *EmployeeRepository) GetByNIP(ctx context.Context, nip string) (model.Employee, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, nip, nama, password_hash, kode_opd, role, ct_terpakai_awal, created_at, updated_at
		FROM pegawai
		WHERE nip = $1
	`, nip)
	return scanEmployee(row)
}

func (r *EmployeeRepository) GetByIDInOPD(ctx context.Context, id int64, opdCode int) (model.Employee, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, nip, nama, password_hash, kode_opd, role, ct_terpakai_awal, created_at, updated_at
		FROM pegawai
		WHERE id = $1 AND kode_opd = $2
	`, id, opdCode)
	return scanEmployee(row)
}

func (r *EmployeeRepository) LockByIDInOPD(ctx context.Context, tx *sql.Tx, id int64, opdCode int) (model.Employee, error) {
	row := tx.QueryRowContext(ctx, `
		SELECT id, nip, nama, password_hash, kode_opd, role, ct_terpakai_awal, created_at, updated_at
		FROM pegawai
		WHERE id = $1 AND kode_opd = $2
		FOR UPDATE
	`, id, opdCode)
	return scanEmployee(row)
}

func (r *EmployeeRepository) Create(ctx context.Context, employee model.Employee) (model.Employee, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO pegawai (nip, nama, password_hash, kode_opd, role, ct_terpakai_awal)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, nip, nama, password_hash, kode_opd, role, ct_terpakai_awal, created_at, updated_at
	`, employee.NIP, employee.Name, employee.PasswordHash, employee.OPDCode, employee.Role, employee.CTUsedInitial)
	created, err := scanEmployee(row)
	if err != nil {
		return model.Employee{}, mapEmployeeWriteError(err)
	}
	return created, nil
}

func (r *EmployeeRepository) UpdateInOPD(ctx context.Context, id int64, opdCode int, employee model.Employee) (model.Employee, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE pegawai
		SET nip = $1, nama = $2, role = $3, ct_terpakai_awal = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $5 AND kode_opd = $6
		RETURNING id, nip, nama, password_hash, kode_opd, role, ct_terpakai_awal, created_at, updated_at
	`, employee.NIP, employee.Name, employee.Role, employee.CTUsedInitial, id, opdCode)
	updated, err := scanEmployee(row)
	if err != nil {
		return model.Employee{}, mapEmployeeWriteError(err)
	}
	return updated, nil
}

func (r *EmployeeRepository) DeleteInOPD(ctx context.Context, id int64, opdCode int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin employee deletion: %w", err)
	}
	defer tx.Rollback()

	var lockedID int64
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM pegawai WHERE id = $1 AND kode_opd = $2 FOR UPDATE
	`, id, opdCode).Scan(&lockedID); err != nil {
		return err
	}

	var hasHistory bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM pengajuan_cuti WHERE pegawai_id = $1)
	`, id).Scan(&hasHistory); err != nil {
		return fmt.Errorf("check employee leave history: %w", err)
	}
	if hasHistory {
		return ErrEmployeeHasHistory
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM pegawai WHERE id = $1 AND kode_opd = $2", id, opdCode); err != nil {
		return fmt.Errorf("delete employee: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit employee deletion: %w", err)
	}
	return nil
}

func (r *EmployeeRepository) ListByOPD(ctx context.Context, opdCode int, search string, page, limit, year int) ([]model.Employee, int64, error) {
	_, limit, offset := normalizePagination(page, limit)
	whereArgs := []any{opdCode}
	where := "p.kode_opd = $1"
	if search != "" {
		whereArgs = append(whereArgs, "%"+search+"%")
		placeholder := "$" + strconv.Itoa(len(whereArgs))
		where += " AND (p.nip ILIKE " + placeholder + " OR p.nama ILIKE " + placeholder + ")"
	}

	var total int64
	countQuery := "SELECT COUNT(*) FROM pegawai p WHERE " + where
	if err := r.db.QueryRowContext(ctx, countQuery, whereArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count employees: %w", err)
	}

	listWhere := shiftPlaceholders(where, 1)
	listArgs := append([]any{year}, whereArgs...)
	listArgs = append(listArgs, limit, offset)
	query := `
		SELECT p.id, p.nip, p.nama, p.password_hash, p.kode_opd, p.role, p.ct_terpakai_awal,
			p.created_at, p.updated_at,
			CASE
				WHEN EXISTS (
					SELECT 1 FROM pengajuan_cuti cb
					WHERE cb.pegawai_id = p.id AND cb.kode_jenis = 'CB' AND cb.status = 2
						AND EXTRACT(YEAR FROM cb.tanggal_awal) = $1
				) THEN 0
				ELSE GREATEST(
					COALESCE((SELECT kuota_tahunan FROM jenis_cuti WHERE kode = 'CT'), 0)
					- CASE WHEN $1 = 2026 THEN p.ct_terpakai_awal ELSE 0 END
					- COALESCE((
						SELECT SUM(ct.jumlah_hari) FROM pengajuan_cuti ct
						WHERE ct.pegawai_id = p.id AND ct.kode_jenis = 'CT' AND ct.status = 2
							AND EXTRACT(YEAR FROM ct.tanggal_awal) = $1
					), 0),
					0
				)
			END AS sisa_kuota_ct
		FROM pegawai p
		WHERE ` + listWhere + `
		ORDER BY p.nama, p.id
		LIMIT $` + strconv.Itoa(len(listArgs)-1) + ` OFFSET $` + strconv.Itoa(len(listArgs))
	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list employees: %w", err)
	}
	defer rows.Close()

	employees := make([]model.Employee, 0)
	for rows.Next() {
		employee, err := scanEmployeeWithQuota(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan employee: %w", err)
		}
		employees = append(employees, employee)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate employees: %w", err)
	}
	return employees, total, nil
}

func mapEmployeeWriteError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" {
		return fmt.Errorf("%w: %v", ErrEmployeeNIPConflict, err)
	}
	return err
}

func shiftPlaceholders(query string, offset int) string {
	for i := 99; i >= 1; i-- {
		query = strings.ReplaceAll(query, "$"+strconv.Itoa(i), "$"+strconv.Itoa(i+offset))
	}
	return query
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEmployee(row rowScanner) (model.Employee, error) {
	var employee model.Employee
	if err := row.Scan(
		&employee.ID,
		&employee.NIP,
		&employee.Name,
		&employee.PasswordHash,
		&employee.OPDCode,
		&employee.Role,
		&employee.CTUsedInitial,
		&employee.CreatedAt,
		&employee.UpdatedAt,
	); err != nil {
		return model.Employee{}, err
	}
	return employee, nil
}

func scanEmployeeWithQuota(row rowScanner) (model.Employee, error) {
	var employee model.Employee
	var remainingCT int
	if err := row.Scan(
		&employee.ID,
		&employee.NIP,
		&employee.Name,
		&employee.PasswordHash,
		&employee.OPDCode,
		&employee.Role,
		&employee.CTUsedInitial,
		&employee.CreatedAt,
		&employee.UpdatedAt,
		&remainingCT,
	); err != nil {
		return model.Employee{}, err
	}
	employee.RemainingCT = &remainingCT
	return employee, nil
}
