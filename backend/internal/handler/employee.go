package handler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"pengajuan-cuti/backend/internal/dto"
	"pengajuan-cuti/backend/internal/middleware"
	"pengajuan-cuti/backend/internal/model"
	"pengajuan-cuti/backend/internal/repository"
	"pengajuan-cuti/backend/internal/service"
)

const maxEmployeeRequestBody = 1 << 20

type EmployeeManagementRepository interface {
	ListByOPD(ctx context.Context, opdCode int, search string, page, limit, year int) ([]model.Employee, int64, error)
	GetByIDInOPD(ctx context.Context, id int64, opdCode int) (model.Employee, error)
	Create(ctx context.Context, employee model.Employee) (model.Employee, error)
	UpdateInOPD(ctx context.Context, id int64, opdCode int, employee model.Employee) (model.Employee, error)
	DeleteInOPD(ctx context.Context, id int64, opdCode int) error
}

type EmployeeHandler struct {
	employees EmployeeManagementRepository
	quotas    QuotaProvider
}

func NewEmployeeHandler(employees EmployeeManagementRepository, quotas QuotaProvider) *EmployeeHandler {
	return &EmployeeHandler{employees: employees, quotas: quotas}
}

func (h *EmployeeHandler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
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
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if len(search) > 100 {
		writeResponse(w, http.StatusUnprocessableEntity, "Pencarian maksimal 100 karakter", nil, nil)
		return
	}

	year, err := service.CurrentJakartaYear(time.Now())
	if err != nil {
		log.Printf("determine Jakarta employee quota year: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	employees, total, err := h.employees.ListByOPD(r.Context(), principal.OPDCode, search, page, limit, year)
	if err != nil {
		log.Printf("list employees: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	writeResponse(w, http.StatusOK, "OK", employeeListResponse{
		Items: employees,
		Pagination: paginationResponse{
			Page:  page,
			Limit: limit,
			Total: total,
		},
	}, nil)
}

func (h *EmployeeHandler) Get(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	id, err := parseEmployeeID(r)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "ID pegawai tidak valid", nil, nil)
		return
	}
	employee, err := h.employees.GetByIDInOPD(r.Context(), id, principal.OPDCode)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pegawai tidak ditemukan", nil, nil)
		return
	}
	if err != nil {
		log.Printf("get employee: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	employee, err = h.attachRemainingCT(r.Context(), employee)
	if err != nil {
		log.Printf("calculate employee CT quota: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	writeResponse(w, http.StatusOK, "OK", employee, nil)
}

func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	var request dto.EmployeeRequest
	if err := decodeJSONRequest(w, r, &request, maxEmployeeRequestBody); err != nil {
		writeResponse(w, http.StatusBadRequest, "Format request tidak valid", nil, nil)
		return
	}
	if validationErrors := validateEmployeeRequest(request); len(validationErrors) > 0 {
		writeResponse(w, http.StatusUnprocessableEntity, "Validasi pegawai gagal", nil, validationErrors)
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	year, err := service.CurrentJakartaYear(time.Now())
	if err != nil {
		log.Printf("determine Jakarta employee quota year: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	quota, err := h.quotas.ForEmployee(r.Context(), model.Employee{
		CTUsedInitial: request.CTUsedInitial,
	}, year)
	if err != nil {
		log.Printf("calculate new employee CT quota: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.NIP), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("hash initial employee password: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	employee, err := h.employees.Create(r.Context(), model.Employee{
		NIP:           request.NIP,
		Name:          request.Name,
		PasswordHash:  string(passwordHash),
		OPDCode:       principal.OPDCode,
		Role:          request.Role,
		CTUsedInitial: request.CTUsedInitial,
	})
	if errors.Is(err, repository.ErrEmployeeNIPConflict) {
		writeResponse(w, http.StatusConflict, "NIP sudah terdaftar", nil, nil)
		return
	}
	if err != nil {
		log.Printf("create employee: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	employee.RemainingCT = quota.Remaining["CT"]
	writeResponse(w, http.StatusCreated, "Pegawai berhasil ditambahkan", employee, nil)
}

func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	id, err := parseEmployeeID(r)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "ID pegawai tidak valid", nil, nil)
		return
	}
	var request dto.EmployeeRequest
	if err := decodeJSONRequest(w, r, &request, maxEmployeeRequestBody); err != nil {
		writeResponse(w, http.StatusBadRequest, "Format request tidak valid", nil, nil)
		return
	}
	if validationErrors := validateEmployeeRequest(request); len(validationErrors) > 0 {
		writeResponse(w, http.StatusUnprocessableEntity, "Validasi pegawai gagal", nil, validationErrors)
		return
	}

	employee, err := h.employees.UpdateInOPD(r.Context(), id, principal.OPDCode, model.Employee{
		NIP:           request.NIP,
		Name:          strings.TrimSpace(request.Name),
		Role:          request.Role,
		CTUsedInitial: request.CTUsedInitial,
	})
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pegawai tidak ditemukan", nil, nil)
		return
	}
	if errors.Is(err, repository.ErrEmployeeNIPConflict) {
		writeResponse(w, http.StatusConflict, "NIP sudah terdaftar", nil, nil)
		return
	}
	if err != nil {
		log.Printf("update employee: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	writeResponse(w, http.StatusOK, "Pegawai berhasil diperbarui", employee, nil)
}

func (h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}
	id, err := parseEmployeeID(r)
	if err != nil {
		writeResponse(w, http.StatusBadRequest, "ID pegawai tidak valid", nil, nil)
		return
	}
	if id == principal.EmployeeID {
		writeResponse(w, http.StatusUnprocessableEntity, "Admin tidak dapat menghapus akunnya sendiri", nil, nil)
		return
	}
	if err := h.employees.DeleteInOPD(r.Context(), id, principal.OPDCode); errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusNotFound, "Pegawai tidak ditemukan", nil, nil)
		return
	} else if errors.Is(err, repository.ErrEmployeeHasHistory) {
		writeResponse(w, http.StatusConflict, "Pegawai masih memiliki riwayat cuti", nil, nil)
		return
	} else if err != nil {
		log.Printf("delete employee: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	writeResponse(w, http.StatusOK, "Pegawai berhasil dihapus", nil, nil)
}

func (h *EmployeeHandler) attachRemainingCT(ctx context.Context, employee model.Employee) (model.Employee, error) {
	year, err := service.CurrentJakartaYear(time.Now())
	if err != nil {
		return model.Employee{}, err
	}
	return h.attachRemainingCTForYear(ctx, employee, year)
}

func (h *EmployeeHandler) attachRemainingCTForYear(ctx context.Context, employee model.Employee, year int) (model.Employee, error) {
	quota, err := h.quotas.ForEmployee(ctx, employee, year)
	if err != nil {
		return model.Employee{}, err
	}
	employee.RemainingCT = quota.Remaining["CT"]
	return employee, nil
}

func parseEmployeeID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("invalid employee id")
	}
	return id, nil
}

func queryInteger(r *http.Request, key string, fallback int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}

func validateEmployeeRequest(request dto.EmployeeRequest) map[string]string {
	validationErrors := make(map[string]string)
	if len(request.NIP) != 18 || !isASCIIDigits(request.NIP) {
		validationErrors["nip"] = "NIP harus terdiri dari 18 digit angka"
	}
	if strings.TrimSpace(request.Name) == "" {
		validationErrors["nama"] = "Nama wajib diisi"
	}
	if request.Role != model.RoleAdminKepegawaian && request.Role != model.RolePegawai {
		validationErrors["role"] = "Role harus bernilai 1 atau 2"
	}
	if request.CTUsedInitial < 0 || request.CTUsedInitial > 12 {
		validationErrors["ct_terpakai"] = "CT terpakai harus bernilai 0 sampai 12"
	}
	if len(validationErrors) == 0 {
		return nil
	}
	return validationErrors
}

func isASCIIDigits(value string) bool {
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

type employeeListResponse struct {
	Items      []model.Employee   `json:"items"`
	Pagination paginationResponse `json:"pagination"`
}

type paginationResponse struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}
