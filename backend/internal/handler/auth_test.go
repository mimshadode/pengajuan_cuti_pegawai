package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"pengajuan-cuti/backend/internal/auth"
	"pengajuan-cuti/backend/internal/dto"
	"pengajuan-cuti/backend/internal/middleware"
	"pengajuan-cuti/backend/internal/model"
	"pengajuan-cuti/backend/internal/service"
)

type fakeEmployeeAuthRepository struct {
	employee model.Employee
	err      error
}

func (f fakeEmployeeAuthRepository) GetByNIP(context.Context, string) (model.Employee, error) {
	return f.employee, f.err
}

func (f fakeEmployeeAuthRepository) GetByIDInOPD(context.Context, int64, int) (model.Employee, error) {
	return f.employee, f.err
}

type fakeOPDReader struct {
	opd model.OPD
	err error
}

func (f fakeOPDReader) GetOPDByCode(context.Context, int) (model.OPD, error) {
	return f.opd, f.err
}

type fakeQuotaProvider struct {
	snapshot service.QuotaSnapshot
	err      error
}

func (f fakeQuotaProvider) ForEmployee(context.Context, model.Employee, int) (service.QuotaSnapshot, error) {
	return f.snapshot, f.err
}

func TestLoginReturnsTokenAndUser(t *testing.T) {
	employee := testEmployee(t)
	handler := NewAuthHandler(
		fakeEmployeeAuthRepository{employee: employee},
		fakeOPDReader{opd: model.OPD{Code: 145, Name: "OPD Test"}},
		fakeQuotaProvider{},
		"test-secret",
	)
	request := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(
		`{"nip":"199401302019021001","password":"password"}`,
	))
	recorder := httptest.NewRecorder()

	handler.Login(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var response struct {
		Success bool              `json:"success"`
		Data    dto.LoginResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !response.Success || response.Data.Token == "" {
		t.Fatalf("unexpected login response: %+v", response)
	}
	principal, err := auth.ParseToken(response.Data.Token, []byte("test-secret"))
	if err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
	if principal.EmployeeID != employee.ID || principal.Role != employee.Role || principal.OPDCode != employee.OPDCode {
		t.Fatalf("token principal = %+v", principal)
	}
	if response.Data.User.OPD.Code != 145 || response.Data.User.Name != employee.Name {
		t.Fatalf("user response = %+v", response.Data.User)
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	employee := testEmployee(t)
	handler := NewAuthHandler(
		fakeEmployeeAuthRepository{employee: employee},
		fakeOPDReader{},
		fakeQuotaProvider{},
		"test-secret",
	)
	request := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(
		`{"nip":"199401302019021001","password":"incorrect"}`,
	))
	recorder := httptest.NewRecorder()

	handler.Login(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestLoginRejectsMalformedJSON(t *testing.T) {
	handler := NewAuthHandler(fakeEmployeeAuthRepository{}, fakeOPDReader{}, fakeQuotaProvider{}, "test-secret")
	request := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"nip":`))
	recorder := httptest.NewRecorder()

	handler.Login(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestMeReturnsProfileAndQuota(t *testing.T) {
	employee := testEmployee(t)
	ctRemaining := 7
	handler := NewAuthHandler(
		fakeEmployeeAuthRepository{employee: employee},
		fakeOPDReader{opd: model.OPD{Code: 145, Name: "OPD Test"}},
		fakeQuotaProvider{snapshot: service.QuotaSnapshot{
			Remaining: map[string]*int{"CT": &ctRemaining, "CS": nil},
		}},
		"test-secret",
	)
	token, err := auth.IssueToken([]byte("test-secret"), auth.Principal{
		EmployeeID: employee.ID,
		NIP:        employee.NIP,
		Role:       employee.Role,
		OPDCode:    employee.OPDCode,
	}, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("IssueToken() error = %v", err)
	}
	protected := middleware.AuthRequired("test-secret")(http.HandlerFunc(handler.Me))
	request := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()

	protected.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			ID         int64           `json:"id"`
			Quota      map[string]*int `json:"sisa_kuota"`
			CTInactive bool            `json:"ct_nonaktif"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !response.Success || response.Data.ID != employee.ID || response.Data.Quota["CT"] == nil || *response.Data.Quota["CT"] != 7 {
		t.Fatalf("unexpected profile response: %+v", response)
	}
}

func testEmployee(t *testing.T) model.Employee {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	return model.Employee{
		ID:           17,
		NIP:          "199401302019021001",
		Name:         "JOKO ANWAR",
		PasswordHash: string(hash),
		OPDCode:      145,
		Role:         model.RoleAdminKepegawaian,
	}
}
