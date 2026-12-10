package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"pengajuan-cuti/backend/internal/model"
)

func TestIssueAndParseToken(t *testing.T) {
	secret := []byte("test-secret-key")
	want := Principal{
		EmployeeID: 17,
		NIP:        "199401302019021001",
		Role:       model.RoleAdminKepegawaian,
		OPDCode:    145,
	}
	token, err := IssueToken(secret, want, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("IssueToken() error = %v", err)
	}

	got, err := ParseToken(token, secret)
	if err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
	if got != want {
		t.Fatalf("ParseToken() = %+v, want %+v", got, want)
	}
}

func TestParseTokenRejectsExpiredAndWrongSecret(t *testing.T) {
	secret := []byte("test-secret-key")
	principal := Principal{
		EmployeeID: 17,
		NIP:        "199401302019021001",
		Role:       model.RolePegawai,
		OPDCode:    145,
	}
	_, err := IssueToken(secret, principal, time.Now().Add(-time.Minute))
	if err == nil {
		t.Fatal("IssueToken() accepted an expired expiration time")
	}

	claims := tokenClaims{
		NIP:     principal.NIP,
		Role:    principal.Role,
		OPDCode: principal.OPDCode,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "17",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		},
	}
	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if err != nil {
		t.Fatalf("sign expired token: %v", err)
	}
	if _, err := ParseToken(expiredToken, secret); err == nil {
		t.Fatal("ParseToken() accepted an expired token")
	}
	if _, err := ParseToken(expiredToken, []byte("wrong-secret")); err == nil {
		t.Fatal("ParseToken() accepted a token signed with another secret")
	}
}

func TestParseTokenRejectsInvalidClaims(t *testing.T) {
	claims := tokenClaims{
		NIP:     "199401302019021001",
		Role:    model.Role(99),
		OPDCode: 145,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "17",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("test-secret-key"))
	if err != nil {
		t.Fatalf("sign invalid-claims token: %v", err)
	}
	if _, err := ParseToken(token, []byte("test-secret-key")); err == nil {
		t.Fatal("ParseToken() accepted invalid role claim")
	}
}
