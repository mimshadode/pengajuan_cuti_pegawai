package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"pengajuan-cuti/backend/internal/auth"
	"pengajuan-cuti/backend/internal/config"
	"pengajuan-cuti/backend/internal/database"
	"pengajuan-cuti/backend/internal/dto"
	"pengajuan-cuti/backend/internal/middleware"
	"pengajuan-cuti/backend/internal/model"
	"pengajuan-cuti/backend/internal/repository"
	"pengajuan-cuti/backend/internal/service"
)

func TestSeededAdminCanLoginAndReadProfile(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION=1 to test auth against local PostgreSQL")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	employees := repository.NewEmployeeRepository(db)
	references := repository.NewReferenceRepository(db)
	leaves := repository.NewLeaveRepository(db)
	quotas := service.NewQuotaService(leaves, references)
	authHandler := NewAuthHandler(employees, references, quotas, cfg.JWTSecret)

	loginRequest := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(
		`{"nip":"199401302019021001","password":"199401302019021001"}`,
	))
	loginResponse := httptest.NewRecorder()
	authHandler.Login(loginResponse, loginRequest)
	if loginResponse.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d; body: %s", loginResponse.Code, http.StatusOK, loginResponse.Body.String())
	}

	var loginBody struct {
		Success bool              `json:"success"`
		Data    dto.LoginResponse `json:"data"`
	}
	if err := json.Unmarshal(loginResponse.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if !loginBody.Success || loginBody.Data.User.Role != model.RoleAdminKepegawaian || loginBody.Data.User.OPD.Code != 145 {
		t.Fatalf("unexpected seeded admin login response: %+v", loginBody)
	}

	me := middleware.AuthRequired(cfg.JWTSecret)(http.HandlerFunc(authHandler.Me))
	profileRequest := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	profileRequest.Header.Set("Authorization", "Bearer "+loginBody.Data.Token)
	profileResponse := httptest.NewRecorder()
	me.ServeHTTP(profileResponse, profileRequest)
	if profileResponse.Code != http.StatusOK {
		t.Fatalf("profile status = %d, want %d; body: %s", profileResponse.Code, http.StatusOK, profileResponse.Body.String())
	}

	var profileBody struct {
		Success bool `json:"success"`
		Data    struct {
			ID         int64           `json:"id"`
			Quota      map[string]*int `json:"sisa_kuota"`
			CTInactive bool            `json:"ct_nonaktif"`
		} `json:"data"`
	}
	if err := json.Unmarshal(profileResponse.Body.Bytes(), &profileBody); err != nil {
		t.Fatalf("decode profile response: %v", err)
	}
	if !profileBody.Success || profileBody.Data.ID == 0 || profileBody.Data.Quota["CT"] == nil || *profileBody.Data.Quota["CT"] != 7 {
		t.Fatalf("unexpected seeded admin profile: %+v", profileBody)
	}
	if profileBody.Data.Quota["CS"] != nil || profileBody.Data.Quota["CAP"] != nil {
		t.Fatalf("unlimited quotas should be null: %+v", profileBody.Data.Quota)
	}

	employeeLoginRequest := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(
		`{"nip":"199110312019021003","password":"199110312019021003"}`,
	))
	employeeLoginResponse := httptest.NewRecorder()
	authHandler.Login(employeeLoginResponse, employeeLoginRequest)
	if employeeLoginResponse.Code != http.StatusOK {
		t.Fatalf("employee login status = %d, want %d; body: %s", employeeLoginResponse.Code, http.StatusOK, employeeLoginResponse.Body.String())
	}
	var employeeLoginBody struct {
		Data dto.LoginResponse `json:"data"`
	}
	if err := json.Unmarshal(employeeLoginResponse.Body.Bytes(), &employeeLoginBody); err != nil {
		t.Fatalf("decode employee login response: %v", err)
	}
	if employeeLoginBody.Data.User.Role != model.RolePegawai || employeeLoginBody.Data.User.OPD.Code != 145 {
		t.Fatalf("unexpected seeded employee login response: %+v", employeeLoginBody)
	}
}

func TestReferenceEndpointsReturnSeededData(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION=1 to test reference endpoints against local PostgreSQL")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	token, err := auth.IssueToken([]byte(cfg.JWTSecret), auth.Principal{
		EmployeeID: 1,
		NIP:        "199401302019021001",
		Role:       model.RoleAdminKepegawaian,
		OPDCode:    145,
	}, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("IssueToken() error = %v", err)
	}
	handler := NewReferenceHandler(repository.NewReferenceRepository(db))
	protectedOPD := middleware.AuthRequired(cfg.JWTSecret)(http.HandlerFunc(handler.ListOPD))
	protectedLeaveTypes := middleware.AuthRequired(cfg.JWTSecret)(http.HandlerFunc(handler.ListLeaveTypes))

	opdRequest := httptest.NewRequest(http.MethodGet, "/api/opd", nil)
	opdRequest.Header.Set("Authorization", "Bearer "+token)
	opdResponse := httptest.NewRecorder()
	protectedOPD.ServeHTTP(opdResponse, opdRequest)
	if opdResponse.Code != http.StatusOK {
		t.Fatalf("OPD status = %d, want %d", opdResponse.Code, http.StatusOK)
	}
	var opdBody struct {
		Data []model.OPD `json:"data"`
	}
	if err := json.Unmarshal(opdResponse.Body.Bytes(), &opdBody); err != nil {
		t.Fatalf("decode OPD response: %v", err)
	}
	if len(opdBody.Data) != 4 {
		t.Fatalf("OPD count = %d, want 4", len(opdBody.Data))
	}

	leaveTypeRequest := httptest.NewRequest(http.MethodGet, "/api/jenis-cuti", nil)
	leaveTypeRequest.Header.Set("Authorization", "Bearer "+token)
	leaveTypeResponse := httptest.NewRecorder()
	protectedLeaveTypes.ServeHTTP(leaveTypeResponse, leaveTypeRequest)
	if leaveTypeResponse.Code != http.StatusOK {
		t.Fatalf("leave type status = %d, want %d", leaveTypeResponse.Code, http.StatusOK)
	}
	var leaveTypeBody struct {
		Data []model.LeaveType `json:"data"`
	}
	if err := json.Unmarshal(leaveTypeResponse.Body.Bytes(), &leaveTypeBody); err != nil {
		t.Fatalf("decode leave type response: %v", err)
	}
	if len(leaveTypeBody.Data) != 5 {
		t.Fatalf("leave type count = %d, want 5", len(leaveTypeBody.Data))
	}
}

func TestAdminEmployeeListIsScopedAndIncludesRemainingCT(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION=1 to test employee listing against local PostgreSQL")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	employees, total, err := repository.NewEmployeeRepository(db).ListByOPD(context.Background(), 145, "", 1, 20, 2026)
	if err != nil {
		t.Fatalf("ListByOPD() error = %v", err)
	}
	if total != 7 || len(employees) != 7 {
		t.Fatalf("OPD 145 employees = %d rows, total %d; want 7", len(employees), total)
	}
	var joko *model.Employee
	for i := range employees {
		if employees[i].NIP == "199401302019021001" {
			joko = &employees[i]
			break
		}
	}
	if joko == nil || joko.RemainingCT == nil || *joko.RemainingCT != 7 {
		t.Fatalf("Joko's remaining CT = %+v, want 7", joko)
	}
}

func TestAdminEmployeeCRUDIntegration(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION=1 to test employee CRUD against local PostgreSQL")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	employeeRepo := repository.NewEmployeeRepository(db)
	admin, err := employeeRepo.GetByNIP(context.Background(), "199401302019021001")
	if err != nil {
		t.Fatal(err)
	}
	token, err := auth.IssueToken([]byte(cfg.JWTSecret), auth.Principal{
		EmployeeID: admin.ID,
		NIP:        admin.NIP,
		Role:       admin.Role,
		OPDCode:    admin.OPDCode,
	}, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	references := repository.NewReferenceRepository(db)
	quotas := service.NewQuotaService(repository.NewLeaveRepository(db), references)
	employeeHandler := NewEmployeeHandler(employeeRepo, quotas)
	adminRoute := func(route http.Handler) http.Handler {
		return middleware.AuthRequired(cfg.JWTSecret)(
			middleware.RoleRequired(model.RoleAdminKepegawaian)(route),
		)
	}
	createRoute := adminRoute(http.HandlerFunc(employeeHandler.Create))
	getRoute := adminRoute(http.HandlerFunc(employeeHandler.Get))
	updateRoute := adminRoute(http.HandlerFunc(employeeHandler.Update))
	deleteRoute := adminRoute(http.HandlerFunc(employeeHandler.Delete))
	call := func(route http.Handler, method, path, body string, id int64) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Authorization", "Bearer "+token)
		if id > 0 {
			request.SetPathValue("id", strconv.FormatInt(id, 10))
		}
		recorder := httptest.NewRecorder()
		route.ServeHTTP(recorder, request)
		return recorder
	}

	nip := fmt.Sprintf("999999%012d", time.Now().UnixNano()%1_000_000_000_000)
	createBody := fmt.Sprintf(`{"nip":%q,"nama":"TEST EMPLOYEE","role":2,"ct_terpakai":0}`, nip)
	createdResponse := call(createRoute, http.MethodPost, "/api/pegawai", createBody, 0)
	if createdResponse.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d; body: %s", createdResponse.Code, http.StatusCreated, createdResponse.Body.String())
	}
	var created struct {
		Data model.Employee `json:"data"`
	}
	if err := json.Unmarshal(createdResponse.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	createdID := created.Data.ID
	if createdID == 0 || created.Data.OPDCode != 145 || created.Data.RemainingCT == nil || *created.Data.RemainingCT != 12 {
		t.Fatalf("unexpected created employee: %+v", created.Data)
	}
	defer func() {
		if createdID != 0 {
			_, _ = db.ExecContext(context.Background(), "DELETE FROM pengajuan_cuti WHERE pegawai_id = $1", createdID)
			if _, err := db.ExecContext(context.Background(), "DELETE FROM pegawai WHERE id = $1", createdID); err != nil {
				t.Errorf("cleanup test employee: %v", err)
			}
		}
	}()

	duplicateResponse := call(createRoute, http.MethodPost, "/api/pegawai",
		fmt.Sprintf(`{"nip":"199401302019021001","nama":"Duplicate","role":2,"ct_terpakai":0}`), 0)
	if duplicateResponse.Code != http.StatusConflict {
		t.Fatalf("duplicate NIP status = %d, want %d", duplicateResponse.Code, http.StatusConflict)
	}

	updateResponse := call(updateRoute, http.MethodPut, "/api/pegawai/{id}",
		fmt.Sprintf(`{"nip":%q,"nama":"UPDATED EMPLOYEE","role":2,"ct_terpakai":1}`, nip), createdID)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("update status = %d, want %d; body: %s", updateResponse.Code, http.StatusOK, updateResponse.Body.String())
	}

	getResponse := call(getRoute, http.MethodGet, "/api/pegawai/{id}", "", createdID)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("get status = %d, want %d; body: %s", getResponse.Code, http.StatusOK, getResponse.Body.String())
	}
	var fetched struct {
		Data model.Employee `json:"data"`
	}
	if err := json.Unmarshal(getResponse.Body.Bytes(), &fetched); err != nil {
		t.Fatal(err)
	}
	if fetched.Data.Name != "UPDATED EMPLOYEE" || fetched.Data.RemainingCT == nil || *fetched.Data.RemainingCT != 11 {
		t.Fatalf("unexpected fetched employee: %+v", fetched.Data)
	}

	selfDeleteResponse := call(deleteRoute, http.MethodDelete, "/api/pegawai/{id}", "", admin.ID)
	if selfDeleteResponse.Code != http.StatusUnprocessableEntity {
		t.Fatalf("self-delete status = %d, want %d", selfDeleteResponse.Code, http.StatusUnprocessableEntity)
	}

	today := time.Now().Format("2006-01-02")
	if _, err := db.ExecContext(context.Background(), `
		INSERT INTO pengajuan_cuti (pegawai_id, kode_opd, kode_jenis, tanggal_awal, tanggal_akhir, jumlah_hari, status, dibuat_oleh)
		VALUES ($1, 145, 'CT', $2, $2, 1, 3, $3)
	`, createdID, today, admin.ID); err != nil {
		t.Fatalf("create test leave history: %v", err)
	}
	historyDeleteResponse := call(deleteRoute, http.MethodDelete, "/api/pegawai/{id}", "", createdID)
	if historyDeleteResponse.Code != http.StatusConflict {
		t.Fatalf("delete with history status = %d, want %d", historyDeleteResponse.Code, http.StatusConflict)
	}
	if _, err := db.ExecContext(context.Background(), "DELETE FROM pengajuan_cuti WHERE pegawai_id = $1", createdID); err != nil {
		t.Fatalf("remove test leave history: %v", err)
	}

	deleteResponse := call(deleteRoute, http.MethodDelete, "/api/pegawai/{id}", "", createdID)
	if deleteResponse.Code != http.StatusOK {
		t.Fatalf("delete status = %d, want %d; body: %s", deleteResponse.Code, http.StatusOK, deleteResponse.Body.String())
	}
	createdID = 0
}
