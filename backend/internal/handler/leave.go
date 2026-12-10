package handler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"pengajuan-cuti/backend/internal/auth"
	"pengajuan-cuti/backend/internal/middleware"
	"pengajuan-cuti/backend/internal/model"
	"pengajuan-cuti/backend/internal/repository"
	"pengajuan-cuti/backend/internal/service"
)

const (
	maxMultipartMemory = 32 << 10
	maxMultipartBody   = service.MaxPDFSize + 64<<10
)

var (
	ErrAttachmentRequired    = errors.New("lampiran PDF wajib diunggah")
	ErrInvalidEmployeeTarget = errors.New("pegawai_id tidak valid")
	ErrUnknownLeaveType      = errors.New("jenis cuti tidak ditemukan")
	ErrLeaveOverlap          = errors.New("tanggal cuti beririsan dengan pengajuan lain")
)

type LeaveHandler struct {
	db         *sql.DB
	leaves     *repository.LeaveRepository
	employees  *repository.EmployeeRepository
	references *repository.ReferenceRepository
	quotas     *service.QuotaService
	uploadDir  string
}

func NewLeaveHandler(
	db *sql.DB,
	leaves *repository.LeaveRepository,
	employees *repository.EmployeeRepository,
	references *repository.ReferenceRepository,
	quotas *service.QuotaService,
	uploadDir string,
) *LeaveHandler {
	return &LeaveHandler{
		db:         db,
		leaves:     leaves,
		employees:  employees,
		references: references,
		quotas:     quotas,
		uploadDir:  uploadDir,
	}
}

func (h *LeaveHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := parseLeaveMultipart(w, r); err != nil {
		writeMultipartError(w, err)
		return
	}
	defer cleanupMultipart(r)

	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	employee, err := h.resolveTargetEmployee(r.Context(), r, principal)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pegawai tidak ditemukan", nil, nil)
		return
	}
	if errors.Is(err, ErrInvalidEmployeeTarget) {
		writeResponse(w, http.StatusUnprocessableEntity, "Pegawai target tidak valid", nil, map[string]string{"pegawai_id": err.Error()})
		return
	}
	if err != nil {
		log.Printf("resolve leave target employee: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}

	prepared, err := h.prepareApplication(r, employee, nil, 0)
	if err != nil {
		h.writePreparationError(w, err)
		return
	}
	stored, err := h.storeRequestAttachment(r, prepared.leaveType, nil)
	if err != nil {
		h.writeAttachmentError(w, err)
		return
	}

	application := model.LeaveApplication{
		EmployeeID:    employee.ID,
		OPDCode:       employee.OPDCode,
		LeaveTypeCode: prepared.leaveType.Code,
		StartDate:     prepared.startDate,
		EndDate:       prepared.endDate,
		DayCount:      prepared.dayCount,
		CreatedBy:     principal.EmployeeID,
	}
	applyStoredAttachment(&application, stored)
	created, err := h.leaves.Create(r.Context(), application)
	if err != nil {
		if stored != nil {
			removeNewAttachment(stored.Path)
		}
		log.Printf("create leave application: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	writeResponse(w, http.StatusCreated, "Pengajuan cuti berhasil dibuat", created, nil)
}

func (h *LeaveHandler) Update(w http.ResponseWriter, r *http.Request) {
	if err := parseLeaveMultipart(w, r); err != nil {
		writeMultipartError(w, err)
		return
	}
	defer cleanupMultipart(r)

	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	id, err := parseEmployeeID(r)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "ID pengajuan tidak valid", nil, nil)
		return
	}
	existing, err := h.getScopedApplication(r.Context(), principal, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pengajuan tidak ditemukan", nil, nil)
		return
	}
	if err != nil {
		log.Printf("load leave application for update: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	if existing.Status != model.LeaveStatusPengajuan {
		writeResponse(w, http.StatusUnprocessableEntity, "Pengajuan yang sudah diverifikasi tidak dapat diubah", nil, nil)
		return
	}
	employee, err := h.employees.GetByIDInOPD(r.Context(), existing.EmployeeID, principal.OPDCode)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pegawai tidak ditemukan", nil, nil)
		return
	}
	if err != nil {
		log.Printf("load employee for leave update: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}

	prepared, err := h.prepareApplication(r, employee, &existing, id)
	if err != nil {
		h.writePreparationError(w, err)
		return
	}
	stored, err := h.storeRequestAttachment(r, prepared.leaveType, &existing)
	if err != nil {
		h.writeAttachmentError(w, err)
		return
	}

	application := existing
	application.LeaveTypeCode = prepared.leaveType.Code
	application.StartDate = prepared.startDate
	application.EndDate = prepared.endDate
	application.DayCount = prepared.dayCount
	if prepared.leaveType.AttachmentRequired {
		if stored != nil {
			applyStoredAttachment(&application, stored)
		}
	} else {
		application.AttachmentPath = nil
		application.AttachmentName = nil
		application.AttachmentSize = nil
	}

	scopeColumn, scopeValue := leaveScope(principal)
	updated, err := h.leaves.UpdatePending(r.Context(), application, scopeColumn, scopeValue)
	if err != nil {
		if stored != nil {
			removeNewAttachment(stored.Path)
		}
		if errors.Is(err, sql.ErrNoRows) {
			writeResponse(w, http.StatusUnprocessableEntity, "Pengajuan tidak lagi berstatus PENGAJUAN", nil, nil)
			return
		}
		log.Printf("update leave application: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	if existing.AttachmentPath != nil && (updated.AttachmentPath == nil || *existing.AttachmentPath != *updated.AttachmentPath) {
		if err := service.RemoveAttachment(*existing.AttachmentPath); err != nil {
			log.Printf("remove replaced leave attachment: %v", err)
			writeResponse(w, http.StatusInternalServerError, "Pengajuan diperbarui, tetapi lampiran lama gagal dihapus", updated, nil)
			return
		}
	}
	writeResponse(w, http.StatusOK, "Pengajuan cuti berhasil diperbarui", updated, nil)
}

func (h *LeaveHandler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	filter, err := parseLeaveFilter(r, principal)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "Filter pengajuan tidak valid", nil, map[string]string{"filter": err.Error()})
		return
	}
	page, err := queryInteger(r, "page", 1)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "Parameter page tidak valid", nil, nil)
		return
	}
	limit, err := queryInteger(r, "limit", 20)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "Parameter limit tidak valid", nil, nil)
		return
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var applications []model.LeaveApplication
	var total int64
	if principal.Role == model.RoleAdminKepegawaian {
		applications, total, err = h.leaves.ListForOPD(r.Context(), principal.OPDCode, filter, page, limit)
	} else {
		applications, total, err = h.leaves.ListForEmployee(r.Context(), principal.EmployeeID, filter, page, limit)
	}
	if err != nil {
		log.Printf("list leave applications: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	writeResponse(w, http.StatusOK, "OK", leaveListResponse{
		Items: applications,
		Pagination: paginationResponse{
			Page:  page,
			Limit: limit,
			Total: total,
		},
	}, nil)
}

func (h *LeaveHandler) Get(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	id, err := parseEmployeeID(r)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "ID pengajuan tidak valid", nil, nil)
		return
	}
	application, err := h.getScopedApplication(r.Context(), principal, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pengajuan tidak ditemukan", nil, nil)
		return
	}
	if err != nil {
		log.Printf("get leave application: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	writeResponse(w, http.StatusOK, "OK", application, nil)
}

func (h *LeaveHandler) Delete(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	id, err := parseEmployeeID(r)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "ID pengajuan tidak valid", nil, nil)
		return
	}
	application, err := h.leaves.DeleteIfAllowed(r.Context(), id, principal.OPDCode)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pengajuan tidak ditemukan", nil, nil)
		return
	}
	if errors.Is(err, repository.ErrLeaveNotDeletable) {
		writeResponse(w, http.StatusUnprocessableEntity, "Pengajuan yang disetujui bersifat final", nil, nil)
		return
	}
	if err != nil {
		log.Printf("delete leave application: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	if application.AttachmentPath != nil {
		if err := service.RemoveAttachment(*application.AttachmentPath); err != nil {
			log.Printf("remove deleted leave attachment: %v", err)
			writeResponse(w, http.StatusInternalServerError, "Pengajuan dihapus, tetapi lampiran gagal dihapus", nil, nil)
			return
		}
	}
	writeResponse(w, http.StatusOK, "Pengajuan cuti berhasil dihapus", nil, nil)
}

func (h *LeaveHandler) Attachment(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	id, err := parseEmployeeID(r)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "ID pengajuan tidak valid", nil, nil)
		return
	}
	application, err := h.getScopedApplication(r.Context(), principal, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pengajuan tidak ditemukan", nil, nil)
		return
	}
	if err != nil {
		log.Printf("load leave attachment record: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	if application.AttachmentPath == nil || application.AttachmentName == nil {
		writeResponse(w, http.StatusNotFound, "Lampiran tidak ditemukan", nil, nil)
		return
	}
	file, err := os.Open(*application.AttachmentPath)
	if os.IsNotExist(err) {
		writeResponse(w, http.StatusNotFound, "Lampiran tidak ditemukan", nil, nil)
		return
	}
	if err != nil {
		log.Printf("open leave attachment: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Lampiran gagal dibuka", nil, nil)
		return
	}
	defer file.Close()

	disposition := "inline"
	if r.URL.Query().Get("download") == "1" {
		disposition = "attachment"
	}
	header := mime.FormatMediaType(disposition, map[string]string{"filename": *application.AttachmentName})
	if header == "" {
		header = disposition
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", header)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	info, err := file.Stat()
	if err != nil {
		log.Printf("stat leave attachment: %v", err)
		http.Error(w, "Lampiran gagal dibaca", http.StatusInternalServerError)
		return
	}
	http.ServeContent(w, r, *application.AttachmentName, info.ModTime(), file)
}

func (h *LeaveHandler) Verify(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	id, err := parseEmployeeID(r)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "ID pengajuan tidak valid", nil, nil)
		return
	}
	var request struct {
		Status model.LeaveStatus `json:"status"`
	}
	if err := decodeJSONRequest(w, r, &request, maxEmployeeRequestBody); err != nil {
		writeResponse(w, http.StatusBadRequest, "Format request tidak valid", nil, nil)
		return
	}
	if request.Status != model.LeaveStatusDisetujui && request.Status != model.LeaveStatusDitolak {
		writeResponse(w, http.StatusUnprocessableEntity, "Status verifikasi harus 2 atau 3", nil, nil)
		return
	}

	current, err := h.leaves.GetByIDForOPD(r.Context(), id, principal.OPDCode)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pengajuan tidak ditemukan", nil, nil)
		return
	}
	if err != nil {
		log.Printf("load leave application for verification: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("begin leave verification: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	defer tx.Rollback()

	employee, err := h.employees.LockByIDInOPD(r.Context(), tx, current.EmployeeID, principal.OPDCode)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pegawai tidak ditemukan", nil, nil)
		return
	}
	if err != nil {
		log.Printf("lock employee for verification: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	application, err := h.leaves.GetByIDForUpdate(r.Context(), tx, id, principal.OPDCode)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pengajuan tidak ditemukan", nil, nil)
		return
	}
	if err != nil {
		log.Printf("lock leave application for verification: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	if application.Status != model.LeaveStatusPengajuan {
		writeResponse(w, http.StatusUnprocessableEntity, "Pengajuan sudah diverifikasi", nil, nil)
		return
	}
	verifiedDayCount := application.DayCount
	if request.Status == model.LeaveStatusDisetujui {
		leaveType, err := h.references.GetLeaveTypeByCode(r.Context(), application.LeaveTypeCode)
		if err != nil {
			log.Printf("load leave type for verification: %v", err)
			writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
			return
		}
		dayCount, err := service.CountLeaveDays(application.StartDate, application.EndDate, leaveType.DayCount)
		if err != nil {
			writeResponse(w, http.StatusUnprocessableEntity, err.Error(), nil, nil)
			return
		}
		year := application.StartDate.Year()
		quota, err := h.quotas.ForEmployee(r.Context(), employee, year)
		if err != nil {
			log.Printf("calculate quota during verification: %v", err)
			writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
			return
		}
		if err := service.ValidateLeaveQuota(quota, application.LeaveTypeCode, dayCount); err != nil {
			writeResponse(w, http.StatusUnprocessableEntity, err.Error(), nil, nil)
			return
		}
		verifiedDayCount = dayCount
	}

	if err := h.leaves.SetStatus(r.Context(), tx, id, principal.OPDCode, request.Status, principal.EmployeeID, verifiedDayCount); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeResponse(w, http.StatusUnprocessableEntity, "Pengajuan sudah diverifikasi", nil, nil)
			return
		}
		log.Printf("save leave verification: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("commit leave verification: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	application.Status = request.Status
	application.DayCount = verifiedDayCount
	application.VerifiedBy = &principal.EmployeeID
	verifiedAt := time.Now()
	application.VerifiedAt = &verifiedAt
	writeResponse(w, http.StatusOK, "Verifikasi pengajuan berhasil", application, nil)
}

func (h *LeaveHandler) prepareApplication(r *http.Request, employee model.Employee, existing *model.LeaveApplication, excludeID int64) (preparedApplication, error) {
	leaveTypeCode := strings.ToUpper(strings.TrimSpace(r.FormValue("kode_jenis")))
	if leaveTypeCode == "" {
		return preparedApplication{}, errors.New("kode jenis cuti wajib diisi")
	}
	leaveType, err := h.references.GetLeaveTypeByCode(r.Context(), leaveTypeCode)
	if errors.Is(err, sql.ErrNoRows) {
		return preparedApplication{}, ErrUnknownLeaveType
	}
	if err != nil {
		return preparedApplication{}, err
	}
	startDate, err := service.ParseLeaveDate(strings.TrimSpace(r.FormValue("tanggal_awal")))
	if err != nil {
		return preparedApplication{}, fmt.Errorf("tanggal_awal: %w", err)
	}
	endDate, err := service.ParseLeaveDate(strings.TrimSpace(r.FormValue("tanggal_akhir")))
	if err != nil {
		return preparedApplication{}, fmt.Errorf("tanggal_akhir: %w", err)
	}
	dayCount, err := service.CountLeaveDays(startDate, endDate, leaveType.DayCount)
	if err != nil {
		return preparedApplication{}, err
	}
	year := startDate.Year()
	quota, err := h.quotas.ForEmployee(r.Context(), employee, year)
	if err != nil {
		return preparedApplication{}, err
	}
	if err := service.ValidateLeaveQuota(quota, leaveType.Code, dayCount); err != nil {
		return preparedApplication{}, err
	}
	if exists, err := h.leaves.HasOverlappingActive(r.Context(), employee.ID, startDate, endDate, excludeID); err != nil {
		return preparedApplication{}, err
	} else if exists {
		return preparedApplication{}, ErrLeaveOverlap
	}
	return preparedApplication{leaveType: leaveType, startDate: startDate, endDate: endDate, dayCount: dayCount}, nil
}

func (h *LeaveHandler) resolveTargetEmployee(ctx context.Context, r *http.Request, principal auth.Principal) (model.Employee, error) {
	employeeID := principal.EmployeeID
	if principal.Role == model.RoleAdminKepegawaian {
		value := strings.TrimSpace(r.FormValue("pegawai_id"))
		if value == "" {
			return model.Employee{}, ErrInvalidEmployeeTarget
		}
		parsedID, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsedID < 1 {
			return model.Employee{}, ErrInvalidEmployeeTarget
		}
		employeeID = parsedID
	} else if principal.Role != model.RolePegawai {
		return model.Employee{}, ErrInvalidEmployeeTarget
	}
	return h.employees.GetByIDInOPD(ctx, employeeID, principal.OPDCode)
}

func (h *LeaveHandler) getScopedApplication(ctx context.Context, principal auth.Principal, id int64) (model.LeaveApplication, error) {
	if principal.Role == model.RoleAdminKepegawaian {
		return h.leaves.GetByIDForOPD(ctx, id, principal.OPDCode)
	}
	return h.leaves.GetByIDForEmployee(ctx, id, principal.EmployeeID)
}

func (h *LeaveHandler) writePreparationError(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrInvalidLeaveDateFormat) {
		writeResponse(w, http.StatusBadRequest, "Format tanggal harus YYYY-MM-DD", nil, nil)
		return
	}
	if errors.Is(err, ErrUnknownLeaveType) || errors.Is(err, ErrLeaveOverlap) ||
		errors.Is(err, service.ErrInvalidLeaveDate) ||
		errors.Is(err, service.ErrZeroLeaveDays) || errors.Is(err, service.ErrInvalidDayMode) ||
		errors.Is(err, service.ErrInsufficientQuota) || errors.Is(err, service.ErrCTInactive) ||
		errors.Is(err, service.ErrUnknownQuotaType) {
		writeResponse(w, http.StatusUnprocessableEntity, err.Error(), nil, nil)
		return
	}
	log.Printf("prepare leave application: %v", err)
	writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
}

func (h *LeaveHandler) storeRequestAttachment(r *http.Request, leaveType model.LeaveType, existing *model.LeaveApplication) (*service.StoredAttachment, error) {
	if !leaveType.AttachmentRequired {
		return nil, nil
	}
	file, header, err := r.FormFile("lampiran")
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			if existing != nil && existing.AttachmentPath != nil && existing.AttachmentName != nil {
				return nil, nil
			}
			return nil, ErrAttachmentRequired
		}
		return nil, service.ErrInvalidPDF
	}
	defer file.Close()
	if header.Size > service.MaxPDFSize {
		return nil, service.ErrInvalidPDF
	}
	content, err := io.ReadAll(io.LimitReader(file, service.MaxPDFSize+1))
	if err != nil {
		return nil, fmt.Errorf("read PDF attachment: %w", err)
	}
	if err := service.ValidatePDF(header.Filename, content); err != nil {
		return nil, err
	}
	stored, err := service.StorePDF(h.uploadDir, header.Filename, content)
	if err != nil {
		return nil, err
	}
	return &stored, nil
}

func (h *LeaveHandler) writeAttachmentError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrAttachmentRequired) || errors.Is(err, service.ErrInvalidPDF) {
		writeResponse(w, http.StatusUnprocessableEntity, err.Error(), nil, nil)
		return
	}
	log.Printf("store leave attachment: %v", err)
	writeResponse(w, http.StatusInternalServerError, "Lampiran gagal disimpan", nil, nil)
}

func applyStoredAttachment(application *model.LeaveApplication, stored *service.StoredAttachment) {
	if stored == nil {
		return
	}
	application.AttachmentPath = &stored.Path
	application.AttachmentName = &stored.Name
	application.AttachmentSize = &stored.Size
}

func parseLeaveMultipart(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxMultipartBody)
	return r.ParseMultipartForm(maxMultipartMemory)
}

func cleanupMultipart(r *http.Request) {
	if r.MultipartForm != nil {
		if err := r.MultipartForm.RemoveAll(); err != nil {
			log.Printf("remove temporary multipart files: %v", err)
		}
	}
}

func removeNewAttachment(path string) {
	if err := service.RemoveAttachment(path); err != nil {
		log.Printf("remove unused leave attachment: %v", err)
	}
}

func writeMultipartError(w http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		writeResponse(w, http.StatusUnprocessableEntity, "Ukuran request terlalu besar", nil, nil)
		return
	}
	writeResponse(w, http.StatusBadRequest, "Form multipart tidak valid", nil, nil)
}

func parseLeaveFilter(r *http.Request, principal auth.Principal) (repository.LeaveFilter, error) {
	filter := repository.LeaveFilter{}
	if value := strings.TrimSpace(r.URL.Query().Get("tanggal_dari")); value != "" {
		date, err := service.ParseLeaveDate(value)
		if err != nil {
			return filter, err
		}
		filter.StartDate = &date
	}
	if value := strings.TrimSpace(r.URL.Query().Get("tanggal_sampai")); value != "" {
		date, err := service.ParseLeaveDate(value)
		if err != nil {
			return filter, err
		}
		filter.EndDate = &date
	}
	filter.LeaveType = strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("kode_jenis")))
	if value := strings.TrimSpace(r.URL.Query().Get("status")); value != "" {
		status, err := strconv.Atoi(value)
		if err != nil || status < int(model.LeaveStatusPengajuan) || status > int(model.LeaveStatusDitolak) {
			return filter, errors.New("status harus 1, 2, atau 3")
		}
		parsedStatus := model.LeaveStatus(status)
		filter.Status = &parsedStatus
	}
	if principal.Role == model.RoleAdminKepegawaian {
		if value := strings.TrimSpace(r.URL.Query().Get("pegawai_id")); value != "" {
			employeeID, err := strconv.ParseInt(value, 10, 64)
			if err != nil || employeeID < 1 {
				return filter, errors.New("pegawai_id tidak valid")
			}
			filter.EmployeeID = &employeeID
		}
	}
	return filter, nil
}

func leaveScope(principal auth.Principal) (string, any) {
	if principal.Role == model.RoleAdminKepegawaian {
		return "kode_opd", principal.OPDCode
	}
	return "pegawai_id", principal.EmployeeID
}

type preparedApplication struct {
	leaveType model.LeaveType
	startDate time.Time
	endDate   time.Time
	dayCount  int
}

type leaveListResponse struct {
	Items      []model.LeaveApplication `json:"items"`
	Pagination paginationResponse       `json:"pagination"`
}
