package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"pengajuan-cuti/backend/internal/auth"
	"pengajuan-cuti/backend/internal/model"
)

func TestAuthRequiredAndRoleRequired(t *testing.T) {
	secret := "middleware-test-secret"
	handler := AuthRequired(secret)(RoleRequired(model.RoleAdminKepegawaian)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := PrincipalFromContext(r.Context())
		if !ok {
			t.Error("principal missing from request context")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if principal.EmployeeID != 17 || principal.OPDCode != 145 {
			t.Errorf("principal = %+v", principal)
		}
		w.WriteHeader(http.StatusNoContent)
	})))

	tests := []struct {
		name       string
		principal  auth.Principal
		withToken  bool
		wantStatus int
	}{
		{name: "missing token", wantStatus: http.StatusUnauthorized},
		{
			name: "wrong role",
			principal: auth.Principal{
				EmployeeID: 18,
				NIP:        "199110312019021003",
				Role:       model.RolePegawai,
				OPDCode:    145,
			},
			withToken:  true,
			wantStatus: http.StatusForbidden,
		},
		{
			name: "admin allowed",
			principal: auth.Principal{
				EmployeeID: 17,
				NIP:        "199401302019021001",
				Role:       model.RoleAdminKepegawaian,
				OPDCode:    145,
			},
			withToken:  true,
			wantStatus: http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/admin", nil)
			if tt.withToken {
				token, err := auth.IssueToken([]byte(secret), tt.principal, time.Now().Add(time.Hour))
				if err != nil {
					t.Fatalf("IssueToken() error = %v", err)
				}
				request.Header.Set("Authorization", "Bearer "+token)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
		})
	}
}

func TestAuthRequiredRejectsInvalidAuthorizationScheme(t *testing.T) {
	handler := AuthRequired("test-secret")(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler ran without a Bearer token")
	}))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Basic abc")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}
