package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"pengajuan-cuti/backend/internal/auth"
	"pengajuan-cuti/backend/internal/config"
	"pengajuan-cuti/backend/internal/database"
	"pengajuan-cuti/backend/internal/middleware"
	"pengajuan-cuti/backend/internal/model"
	"pengajuan-cuti/backend/internal/repository"
	"pengajuan-cuti/backend/internal/service"
)

func TestLeaveWorkflowAgainstPostgres(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION=1 to test leave API against local PostgreSQL")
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
	admin, err := employees.GetByNIP(context.Background(), "199401302019021001")
	if err != nil {
		t.Fatal(err)
	}
	roby, err := employees.GetByNIP(context.Background(), "199110312019021003")
	if err != nil {
		t.Fatal(err)
	}
	getSeedEmployee := func(nip string) model.Employee {
		t.Helper()
		employee, err := employees.GetByNIP(context.Background(), nip)
		if err != nil {
			t.Fatalf("load seeded employee %s: %v", nip, err)
		}
		return employee
	}
	mahmud := getSeedEmployee("199202062020122017")
	tika := getSeedEmployee("199704122015032001")
	admin147 := getSeedEmployee("199410282010011003")
	candra := getSeedEmployee("199710042019021001")
	admin159 := getSeedEmployee("199508172020121001")
	rina := getSeedEmployee("199603122021012002")
	adminToken := issueIntegrationToken(t, cfg.JWTSecret, admin)
	robyToken := issueIntegrationToken(t, cfg.JWTSecret, roby)
	mahmudToken := issueIntegrationToken(t, cfg.JWTSecret, mahmud)
	admin147Token := issueIntegrationToken(t, cfg.JWTSecret, admin147)
	admin159Token := issueIntegrationToken(t, cfg.JWTSecret, admin159)
	handler := NewLeaveHandler(db, leaves, employees, references, quotas, t.TempDir())

	withToken := func(token string, route http.Handler, request *http.Request) *httptest.ResponseRecorder {
		request.Header.Set("Authorization", "Bearer "+token)
		recorder := httptest.NewRecorder()
		middleware.AuthRequired(cfg.JWTSecret)(route).ServeHTTP(recorder, request)
		return recorder
	}
	createForm := func(token string, fields map[string]string, filename string, content []byte) *httptest.ResponseRecorder {
		request, contentType := multipartRequest(t, fields, filename, content)
		request.Header.Set("Content-Type", contentType)
		return withToken(token, http.HandlerFunc(handler.Create), request)
	}
	adminRoute := func(route http.Handler) http.Handler {
		return middleware.AuthRequired(cfg.JWTSecret)(
			middleware.RoleRequired(model.RoleAdminKepegawaian)(route),
		)
	}
	adminCallAs := func(token string, route http.Handler, method, path, body string, id int64) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Authorization", "Bearer "+token)
		request.SetPathValue("id", fmt.Sprint(id))
		recorder := httptest.NewRecorder()
		route.ServeHTTP(recorder, request)
		return recorder
	}
	adminCall := func(route http.Handler, method, path, body string, id int64) *httptest.ResponseRecorder {
		return adminCallAs(adminToken, route, method, path, body, id)
	}
	createdIDs := make([]int64, 0, 2)
	attachmentPaths := make([]string, 0, 1)
	defer func() {
		for _, id := range createdIDs {
			if _, err := db.ExecContext(context.Background(), "DELETE FROM pengajuan_cuti WHERE id = $1", id); err != nil {
				t.Errorf("cleanup test leave application %d: %v", id, err)
			}
		}
		for _, path := range attachmentPaths {
			if err := service.RemoveAttachment(path); err != nil {
				t.Errorf("cleanup test attachment: %v", err)
			}
		}
	}()

	employeeHandler := NewEmployeeHandler(employees, quotas)
	employeeListRoute := adminRoute(http.HandlerFunc(employeeHandler.List))
	employeeListRequest := httptest.NewRequest(http.MethodGet, "/api/pegawai?page=1&limit=100", nil)
	employeeListAsEmployee := withToken(robyToken, employeeListRoute, employeeListRequest)
	if employeeListAsEmployee.Code != http.StatusForbidden {
		t.Fatalf("Pegawai access to employee list status = %d, want %d", employeeListAsEmployee.Code, http.StatusForbidden)
	}
	for _, scopedAdmin := range []struct {
		token string
		opd   int
	}{
		{token: adminToken, opd: 145},
		{token: admin147Token, opd: 147},
	} {
		request := httptest.NewRequest(http.MethodGet, "/api/pegawai?page=1&limit=100", nil)
		response := withToken(scopedAdmin.token, employeeListRoute, request)
		if response.Code != http.StatusOK {
			t.Fatalf("employee list for OPD %d status = %d, want %d", scopedAdmin.opd, response.Code, http.StatusOK)
		}
		var body struct {
			Data struct {
				Items []model.Employee `json:"items"`
			} `json:"data"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		for _, employee := range body.Data.Items {
			if employee.OPDCode != scopedAdmin.opd {
				t.Fatalf("OPD %d list includes employee from OPD %d", scopedAdmin.opd, employee.OPDCode)
			}
		}
	}

	missingTargetRequest, missingTargetType := multipartRequest(t, map[string]string{
		"kode_jenis":    "CT",
		"tanggal_awal":  "2026-12-14",
		"tanggal_akhir": "2026-12-18",
	}, "", nil)
	missingTargetRequest.Header.Set("Content-Type", missingTargetType)
	missingTargetRoute := middleware.RoleRequired(model.RoleAdminKepegawaian)(http.HandlerFunc(handler.Create))
	missingTargetResponse := withToken(adminToken, missingTargetRoute, missingTargetRequest)
	if missingTargetResponse.Code != http.StatusUnprocessableEntity {
		t.Fatalf("admin create without pegawai_id status = %d, want %d", missingTargetResponse.Code, http.StatusUnprocessableEntity)
	}

	ctRequest, ctContentType := multipartRequest(t, map[string]string{
		"kode_jenis":    "CT",
		"tanggal_awal":  "2026-12-14",
		"tanggal_akhir": "2026-12-18",
		"pegawai_id":    fmt.Sprint(mahmud.ID),
	}, "", nil)
	ctRequest.Header.Set("Content-Type", ctContentType)
	ctResponse := withToken(robyToken, http.HandlerFunc(handler.Create), ctRequest)
	if ctResponse.Code != http.StatusCreated {
		t.Fatalf("CT create status = %d, want %d; body: %s", ctResponse.Code, http.StatusCreated, ctResponse.Body.String())
	}
	var ctBody struct {
		Data model.LeaveApplication `json:"data"`
	}
	if err := json.Unmarshal(ctResponse.Body.Bytes(), &ctBody); err != nil {
		t.Fatal(err)
	}
	createdIDs = append(createdIDs, ctBody.Data.ID)
	if ctBody.Data.EmployeeID != roby.ID || ctBody.Data.DayCount != 5 || ctBody.Data.Status != model.LeaveStatusPengajuan {
		t.Fatalf("unexpected CT application: %+v", ctBody.Data)
	}

	quota, err := quotas.ForEmployee(context.Background(), roby, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if quota.Remaining["CT"] == nil || *quota.Remaining["CT"] != 12 {
		t.Fatalf("pending CT changed quota: %+v", quota.Remaining)
	}

	weekendRequest, weekendType := multipartRequest(t, map[string]string{
		"kode_jenis":    "CT",
		"tanggal_awal":  "2026-12-12",
		"tanggal_akhir": "2026-12-13",
	}, "", nil)
	weekendRequest.Header.Set("Content-Type", weekendType)
	weekendResponse := withToken(robyToken, http.HandlerFunc(handler.Create), weekendRequest)
	if weekendResponse.Code != http.StatusUnprocessableEntity {
		t.Fatalf("weekend CT status = %d, want %d", weekendResponse.Code, http.StatusUnprocessableEntity)
	}

	mahmudCT := createForm(mahmudToken, map[string]string{
		"kode_jenis":    "CT",
		"tanggal_awal":  "2026-12-07",
		"tanggal_akhir": "2026-12-08",
	}, "", nil)
	if mahmudCT.Code != http.StatusUnprocessableEntity {
		t.Fatalf("Mahmud CT with exhausted quota status = %d, want %d", mahmudCT.Code, http.StatusUnprocessableEntity)
	}

	missingCSRequest, missingCSType := multipartRequest(t, map[string]string{
		"kode_jenis":    "CS",
		"tanggal_awal":  "2026-12-12",
		"tanggal_akhir": "2026-12-13",
	}, "", nil)
	missingCSRequest.Header.Set("Content-Type", missingCSType)
	missingCSResponse := withToken(robyToken, http.HandlerFunc(handler.Create), missingCSRequest)
	if missingCSResponse.Code != http.StatusUnprocessableEntity {
		t.Fatalf("CS without PDF status = %d, want %d", missingCSResponse.Code, http.StatusUnprocessableEntity)
	}

	invalidCS := createForm(robyToken, map[string]string{
		"kode_jenis":    "CS",
		"tanggal_awal":  "2026-12-22",
		"tanggal_akhir": "2026-12-23",
	}, "medical.jpg", []byte("%PDF-1.7\nexample"))
	if invalidCS.Code != http.StatusUnprocessableEntity {
		t.Fatalf("CS with .jpg attachment status = %d, want %d", invalidCS.Code, http.StatusUnprocessableEntity)
	}
	oversizedCS := createForm(robyToken, map[string]string{
		"kode_jenis":    "CS",
		"tanggal_awal":  "2026-12-22",
		"tanggal_akhir": "2026-12-23",
	}, "medical.pdf", append([]byte("%PDF-1.7\n"), make([]byte, 3*1024*1024)...))
	if oversizedCS.Code != http.StatusUnprocessableEntity {
		t.Fatalf("CS with 3 MB attachment status = %d, want %d", oversizedCS.Code, http.StatusUnprocessableEntity)
	}

	verifyRoute := adminRoute(http.HandlerFunc(handler.Verify))
	verifyRequest := httptest.NewRequest(http.MethodPatch, "/api/cuti/{id}/verifikasi", strings.NewReader(`{"status":2}`))
	verifyRequest.Header.Set("Authorization", "Bearer "+adminToken)
	verifyRequest.SetPathValue("id", fmt.Sprint(ctBody.Data.ID))
	verifyResponse := httptest.NewRecorder()
	verifyRoute.ServeHTTP(verifyResponse, verifyRequest)
	if verifyResponse.Code != http.StatusOK {
		t.Fatalf("approval status = %d, want %d; body: %s", verifyResponse.Code, http.StatusOK, verifyResponse.Body.String())
	}
	quota, err = quotas.ForEmployee(context.Background(), roby, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if quota.Remaining["CT"] == nil || *quota.Remaining["CT"] != 7 {
		t.Fatalf("approved CT remaining quota = %v, want 7", quota.Remaining["CT"])
	}
	approvedUpdate, approvedUpdateType := multipartRequest(t, map[string]string{
		"kode_jenis":    "CT",
		"tanggal_awal":  "2026-12-21",
		"tanggal_akhir": "2026-12-25",
	}, "", nil)
	approvedUpdate.Method = http.MethodPut
	approvedUpdate.Header.Set("Content-Type", approvedUpdateType)
	approvedUpdate.SetPathValue("id", fmt.Sprint(ctBody.Data.ID))
	approvedUpdateResponse := withToken(robyToken, http.HandlerFunc(handler.Update), approvedUpdate)
	if approvedUpdateResponse.Code != http.StatusUnprocessableEntity {
		t.Fatalf("edit approved application status = %d, want %d", approvedUpdateResponse.Code, http.StatusUnprocessableEntity)
	}

	deleteApproved := adminCall(adminRoute(http.HandlerFunc(handler.Delete)), http.MethodDelete, "/api/cuti/{id}", "", ctBody.Data.ID)
	if deleteApproved.Code != http.StatusUnprocessableEntity {
		t.Fatalf("delete approved status = %d, want %d", deleteApproved.Code, http.StatusUnprocessableEntity)
	}
	overlapRequest, overlapType := multipartRequest(t, map[string]string{
		"kode_jenis":    "CT",
		"tanggal_awal":  "2026-12-14",
		"tanggal_akhir": "2026-12-18",
	}, "", nil)
	overlapRequest.Header.Set("Content-Type", overlapType)
	overlapResponse := withToken(robyToken, http.HandlerFunc(handler.Create), overlapRequest)
	if overlapResponse.Code != http.StatusUnprocessableEntity {
		t.Fatalf("overlap CT status = %d, want %d", overlapResponse.Code, http.StatusUnprocessableEntity)
	}

	rejectedRequest := createForm(robyToken, map[string]string{
		"kode_jenis":    "CAP",
		"tanggal_awal":  "2026-12-07",
		"tanggal_akhir": "2026-12-08",
	}, "", nil)
	if rejectedRequest.Code != http.StatusCreated {
		t.Fatalf("CAP create for rejection test status = %d, want %d; body: %s", rejectedRequest.Code, http.StatusCreated, rejectedRequest.Body.String())
	}
	var rejectedBody struct {
		Data model.LeaveApplication `json:"data"`
	}
	if err := json.Unmarshal(rejectedRequest.Body.Bytes(), &rejectedBody); err != nil {
		t.Fatal(err)
	}
	createdIDs = append(createdIDs, rejectedBody.Data.ID)
	rejectResponse := adminCall(adminRoute(http.HandlerFunc(handler.Verify)), http.MethodPatch, "/api/cuti/{id}/verifikasi", `{"status":3}`, rejectedBody.Data.ID)
	if rejectResponse.Code != http.StatusOK {
		t.Fatalf("reject leave status = %d, want %d; body: %s", rejectResponse.Code, http.StatusOK, rejectResponse.Body.String())
	}
	quota, err = quotas.ForEmployee(context.Background(), roby, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if quota.Remaining["CT"] == nil || *quota.Remaining["CT"] != 7 {
		t.Fatalf("rejection changed CT quota: %+v", quota.Remaining)
	}
	deleteRejected := adminCall(adminRoute(http.HandlerFunc(handler.Delete)), http.MethodDelete, "/api/cuti/{id}", "", rejectedBody.Data.ID)
	if deleteRejected.Code != http.StatusOK {
		t.Fatalf("delete rejected application status = %d, want %d", deleteRejected.Code, http.StatusOK)
	}

	validPDF := append([]byte("%PDF-1.7\n"), make([]byte, 1024*1024-9)...)
	csRequest, csType := multipartRequest(t, map[string]string{
		"kode_jenis":    "CS",
		"tanggal_awal":  "2026-12-12",
		"tanggal_akhir": "2026-12-13",
	}, "surat.pdf", validPDF)
	csRequest.Header.Set("Content-Type", csType)
	csResponse := withToken(robyToken, http.HandlerFunc(handler.Create), csRequest)
	if csResponse.Code != http.StatusCreated {
		t.Fatalf("CS create status = %d, want %d; body: %s", csResponse.Code, http.StatusCreated, csResponse.Body.String())
	}
	var csBody struct {
		Data model.LeaveApplication `json:"data"`
	}
	if err := json.Unmarshal(csResponse.Body.Bytes(), &csBody); err != nil {
		t.Fatal(err)
	}
	createdIDs = append(createdIDs, csBody.Data.ID)
	if csBody.Data.DayCount != 2 || csBody.Data.AttachmentName == nil ||
		csBody.Data.AttachmentSize == nil || *csBody.Data.AttachmentSize != int64(len(validPDF)) {
		t.Fatalf("unexpected CS application: %+v", csBody.Data)
	}
	csRecord, err := leaves.GetByIDForEmployee(context.Background(), csBody.Data.ID, roby.ID)
	if err != nil {
		t.Fatal(err)
	}
	if csRecord.AttachmentPath == nil {
		t.Fatal("CS attachment path was not saved")
	}
	attachmentPaths = append(attachmentPaths, *csRecord.AttachmentPath)

	attachmentRequest := httptest.NewRequest(http.MethodGet, "/api/cuti/{id}/lampiran", nil)
	attachmentRequest.SetPathValue("id", fmt.Sprint(csBody.Data.ID))
	attachmentResponse := withToken(robyToken, http.HandlerFunc(handler.Attachment), attachmentRequest)
	if attachmentResponse.Code != http.StatusOK || !bytes.Equal(attachmentResponse.Body.Bytes(), validPDF) {
		t.Fatalf("attachment response status/body incorrect: status=%d body=%q", attachmentResponse.Code, attachmentResponse.Body.Bytes())
	}
	if got := attachmentResponse.Header().Get("Content-Type"); got != "application/pdf" {
		t.Fatalf("attachment Content-Type = %q", got)
	}

	deletePending := adminCall(adminRoute(http.HandlerFunc(handler.Delete)), http.MethodDelete, "/api/cuti/{id}", "", csBody.Data.ID)
	if deletePending.Code != http.StatusOK {
		t.Fatalf("delete pending CS status = %d, want %d; body: %s", deletePending.Code, http.StatusOK, deletePending.Body.String())
	}

	tikaApplications := make([]int64, 0, 2)
	for _, dates := range [][2]string{{"2026-03-02", "2026-03-04"}, {"2026-03-09", "2026-03-11"}} {
		response := createForm(adminToken, map[string]string{
			"pegawai_id":    fmt.Sprint(tika.ID),
			"kode_jenis":    "CT",
			"tanggal_awal":  dates[0],
			"tanggal_akhir": dates[1],
		}, "", nil)
		if response.Code != http.StatusCreated {
			t.Fatalf("Tika CT create status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body.String())
		}
		var body struct {
			Data model.LeaveApplication `json:"data"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		tikaApplications = append(tikaApplications, body.Data.ID)
		createdIDs = append(createdIDs, body.Data.ID)
	}
	firstTikaApproval := adminCall(adminRoute(http.HandlerFunc(handler.Verify)), http.MethodPatch, "/api/cuti/{id}/verifikasi", `{"status":2}`, tikaApplications[0])
	if firstTikaApproval.Code != http.StatusOK {
		t.Fatalf("first Tika CT approval status = %d, want %d; body: %s", firstTikaApproval.Code, http.StatusOK, firstTikaApproval.Body.String())
	}
	secondTikaApproval := adminCall(adminRoute(http.HandlerFunc(handler.Verify)), http.MethodPatch, "/api/cuti/{id}/verifikasi", `{"status":2}`, tikaApplications[1])
	if secondTikaApproval.Code != http.StatusUnprocessableEntity {
		t.Fatalf("second Tika CT approval status = %d, want %d; body: %s", secondTikaApproval.Code, http.StatusUnprocessableEntity, secondTikaApproval.Body.String())
	}
	tikaQuota, err := quotas.ForEmployee(context.Background(), tika, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if tikaQuota.Remaining["CT"] == nil || *tikaQuota.Remaining["CT"] != 1 {
		t.Fatalf("Tika CT quota after approvals = %v, want 1", tikaQuota.Remaining["CT"])
	}

	rinaCB := createForm(admin159Token, map[string]string{
		"pegawai_id":    fmt.Sprint(rina.ID),
		"kode_jenis":    "CB",
		"tanggal_awal":  "2026-01-05",
		"tanggal_akhir": "2026-01-09",
	}, "", nil)
	if rinaCB.Code != http.StatusCreated {
		t.Fatalf("Rina CB create status = %d, want %d; body: %s", rinaCB.Code, http.StatusCreated, rinaCB.Body.String())
	}
	var rinaCBBody struct {
		Data model.LeaveApplication `json:"data"`
	}
	if err := json.Unmarshal(rinaCB.Body.Bytes(), &rinaCBBody); err != nil {
		t.Fatal(err)
	}
	createdIDs = append(createdIDs, rinaCBBody.Data.ID)
	rinaCBApproval := adminCallAs(admin159Token, adminRoute(http.HandlerFunc(handler.Verify)), http.MethodPatch, "/api/cuti/{id}/verifikasi", `{"status":2}`, rinaCBBody.Data.ID)
	if rinaCBApproval.Code != http.StatusOK {
		t.Fatalf("Rina CB approval status = %d, want %d; body: %s", rinaCBApproval.Code, http.StatusOK, rinaCBApproval.Body.String())
	}
	inactiveCT := createForm(admin159Token, map[string]string{
		"pegawai_id":    fmt.Sprint(rina.ID),
		"kode_jenis":    "CT",
		"tanggal_awal":  "2026-01-12",
		"tanggal_akhir": "2026-01-16",
	}, "", nil)
	if inactiveCT.Code != http.StatusUnprocessableEntity {
		t.Fatalf("Rina CT after approved CB status = %d, want %d", inactiveCT.Code, http.StatusUnprocessableEntity)
	}
	nextYearCT := createForm(admin159Token, map[string]string{
		"pegawai_id":    fmt.Sprint(rina.ID),
		"kode_jenis":    "CT",
		"tanggal_awal":  "2027-01-04",
		"tanggal_akhir": "2027-01-08",
	}, "", nil)
	if nextYearCT.Code != http.StatusCreated {
		t.Fatalf("Rina CT in 2027 status = %d, want %d; body: %s", nextYearCT.Code, http.StatusCreated, nextYearCT.Body.String())
	}
	var nextYearCTBody struct {
		Data model.LeaveApplication `json:"data"`
	}
	if err := json.Unmarshal(nextYearCT.Body.Bytes(), &nextYearCTBody); err != nil {
		t.Fatal(err)
	}
	createdIDs = append(createdIDs, nextYearCTBody.Data.ID)

	opd147Application := createForm(admin147Token, map[string]string{
		"pegawai_id":    fmt.Sprint(candra.ID),
		"kode_jenis":    "CAP",
		"tanggal_awal":  "2026-12-01",
		"tanggal_akhir": "2026-12-02",
	}, "", nil)
	if opd147Application.Code != http.StatusCreated {
		t.Fatalf("OPD 147 application create status = %d, want %d; body: %s", opd147Application.Code, http.StatusCreated, opd147Application.Body.String())
	}
	var opd147Body struct {
		Data model.LeaveApplication `json:"data"`
	}
	if err := json.Unmarshal(opd147Application.Body.Bytes(), &opd147Body); err != nil {
		t.Fatal(err)
	}
	createdIDs = append(createdIDs, opd147Body.Data.ID)
	crossOPDRequest := httptest.NewRequest(http.MethodGet, "/api/cuti/{id}", nil)
	crossOPDRequest.SetPathValue("id", fmt.Sprint(opd147Body.Data.ID))
	crossOPDResponse := withToken(adminToken, http.HandlerFunc(handler.Get), crossOPDRequest)
	if crossOPDResponse.Code != http.StatusNotFound {
		t.Fatalf("OPD 145 accessing OPD 147 application status = %d, want %d", crossOPDResponse.Code, http.StatusNotFound)
	}
	crossOwnerRequest := httptest.NewRequest(http.MethodGet, "/api/cuti/{id}", nil)
	crossOwnerRequest.SetPathValue("id", fmt.Sprint(opd147Body.Data.ID))
	crossOwnerResponse := withToken(robyToken, http.HandlerFunc(handler.Get), crossOwnerRequest)
	if crossOwnerResponse.Code != http.StatusNotFound {
		t.Fatalf("Roby accessing another employee's application status = %d, want %d", crossOwnerResponse.Code, http.StatusNotFound)
	}
	crossDeleteRequest := httptest.NewRequest(http.MethodDelete, "/api/cuti/{id}", nil)
	crossDeleteRequest.SetPathValue("id", fmt.Sprint(opd147Body.Data.ID))
	crossDeleteResponse := withToken(robyToken, adminRoute(http.HandlerFunc(handler.Delete)), crossDeleteRequest)
	if crossDeleteResponse.Code != http.StatusForbidden {
		t.Fatalf("Pegawai deleting another employee's application status = %d, want %d", crossDeleteResponse.Code, http.StatusForbidden)
	}
}

func issueIntegrationToken(t *testing.T, secret string, employee model.Employee) string {
	t.Helper()
	token, err := auth.IssueToken([]byte(secret), auth.Principal{
		EmployeeID: employee.ID,
		NIP:        employee.NIP,
		Role:       employee.Role,
		OPDCode:    employee.OPDCode,
	}, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func multipartRequest(t *testing.T, fields map[string]string, filename string, content []byte) (*http.Request, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	if filename != "" {
		part, err := writer.CreateFormFile("lampiran", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/cuti", &body)
	return request, writer.FormDataContentType()
}
