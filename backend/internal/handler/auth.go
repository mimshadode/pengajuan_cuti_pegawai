package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"pengajuan-cuti/backend/internal/auth"
	"pengajuan-cuti/backend/internal/dto"
	"pengajuan-cuti/backend/internal/httpapi"
	"pengajuan-cuti/backend/internal/middleware"
	"pengajuan-cuti/backend/internal/model"
	"pengajuan-cuti/backend/internal/service"
)

const (
	defaultTokenTTL = 24 * time.Hour
	maxLoginBody    = 1 << 20
)

type EmployeeAuthRepository interface {
	GetByNIP(ctx context.Context, nip string) (model.Employee, error)
	GetByIDInOPD(ctx context.Context, id int64, opdCode int) (model.Employee, error)
}

type OPDReader interface {
	GetOPDByCode(ctx context.Context, code int) (model.OPD, error)
}

type QuotaProvider interface {
	ForEmployee(ctx context.Context, employee model.Employee, year int) (service.QuotaSnapshot, error)
}

type AuthHandler struct {
	employees EmployeeAuthRepository
	opds      OPDReader
	quotas    QuotaProvider
	jwtSecret []byte
	tokenTTL  time.Duration
}

func NewAuthHandler(employees EmployeeAuthRepository, opds OPDReader, quotas QuotaProvider, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		employees: employees,
		opds:      opds,
		quotas:    quotas,
		jwtSecret: []byte(jwtSecret),
		tokenTTL:  defaultTokenTTL,
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var request dto.LoginRequest
	if err := decodeLoginRequest(w, r, &request); err != nil {
		writeResponse(w, http.StatusBadRequest, "Format request tidak valid", nil, map[string]string{"request": "NIP dan password wajib dikirim dalam JSON yang valid"})
		return
	}
	request.NIP = strings.TrimSpace(request.NIP)
	if request.NIP == "" || request.Password == "" {
		writeResponse(w, http.StatusBadRequest, "NIP dan password wajib diisi", nil, nil)
		return
	}

	employee, err := h.employees.GetByNIP(r.Context(), request.NIP)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusUnauthorized, "NIP atau password salah", nil, nil)
		return
	}
	if err != nil {
		log.Printf("load employee for login: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(employee.PasswordHash), []byte(request.Password)); err != nil {
		writeResponse(w, http.StatusUnauthorized, "NIP atau password salah", nil, nil)
		return
	}

	principal := auth.Principal{
		EmployeeID: employee.ID,
		NIP:        employee.NIP,
		Role:       employee.Role,
		OPDCode:    employee.OPDCode,
	}
	token, err := auth.IssueToken(h.jwtSecret, principal, time.Now().Add(h.tokenTTL))
	if err != nil {
		log.Printf("issue login token: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	opd, err := h.opds.GetOPDByCode(r.Context(), employee.OPDCode)
	if err != nil {
		log.Printf("load employee OPD for login: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}

	user := dto.User{
		ID:   employee.ID,
		NIP:  employee.NIP,
		Name: employee.Name,
		Role: employee.Role,
		OPD:  opd,
	}
	writeResponse(w, http.StatusOK, "Login berhasil", dto.LoginResponse{Token: token, User: user}, nil)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		writeResponse(w, http.StatusUnauthorized, "Autentikasi diperlukan", nil, nil)
		return
	}

	employee, err := h.employees.GetByIDInOPD(r.Context(), principal.EmployeeID, principal.OPDCode)
	if errors.Is(err, sql.ErrNoRows) {
		writeResponse(w, http.StatusUnauthorized, "Sesi pengguna tidak valid", nil, nil)
		return
	}
	if err != nil {
		log.Printf("load profile employee: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	opd, err := h.opds.GetOPDByCode(r.Context(), employee.OPDCode)
	if err != nil {
		log.Printf("load profile OPD: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	year, err := service.CurrentJakartaYear(time.Now())
	if err != nil {
		log.Printf("determine Jakarta quota year: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	quota, err := h.quotas.ForEmployee(r.Context(), employee, year)
	if err != nil {
		log.Printf("calculate profile quota: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}

	writeResponse(w, http.StatusOK, "OK", dto.ProfileResponse{
		ID:         employee.ID,
		NIP:        employee.NIP,
		Name:       employee.Name,
		Role:       employee.Role,
		OPD:        opd,
		LeaveQuota: quota.Remaining,
		CTInactive: quota.CTInactive,
	}, nil)
}

func decodeLoginRequest(w http.ResponseWriter, r *http.Request, request *dto.LoginRequest) error {
	return decodeJSONRequest(w, r, request, maxLoginBody)
}

func decodeJSONRequest(w http.ResponseWriter, r *http.Request, target any, maxBody int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("request must contain one JSON object")
	}
	return nil
}

func writeResponse(w http.ResponseWriter, status int, message string, data, responseErrors any) {
	if err := httpapi.WriteJSON(w, status, message, data, responseErrors); err != nil {
		log.Printf("write API response: %v", err)
	}
}
