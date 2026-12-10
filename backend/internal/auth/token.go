package auth

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"pengajuan-cuti/backend/internal/model"
)

var ErrInvalidToken = errors.New("invalid or expired token")

type Principal struct {
	EmployeeID int64
	NIP        string
	Role       model.Role
	OPDCode    int
}

type tokenClaims struct {
	NIP     string     `json:"nip"`
	Role    model.Role `json:"role"`
	OPDCode int        `json:"kode_opd"`
	jwt.RegisteredClaims
}

func IssueToken(secret []byte, principal Principal, expiresAt time.Time) (string, error) {
	if len(secret) == 0 || !validPrincipal(principal) || !expiresAt.After(time.Now()) {
		return "", errors.New("cannot issue token with invalid secret, principal, or expiration")
	}

	claims := tokenClaims{
		NIP:     principal.NIP,
		Role:    principal.Role,
		OPDCode: principal.OPDCode,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(principal.EmployeeID, 10),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(secret)
	if err != nil {
		return "", fmt.Errorf("sign JWT: %w", err)
	}
	return signed, nil
}

func ParseToken(tokenString string, secret []byte) (Principal, error) {
	if tokenString == "" || len(secret) == 0 {
		return Principal{}, ErrInvalidToken
	}

	claims := &tokenClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || token == nil || !token.Valid || claims.ExpiresAt == nil {
		return Principal{}, ErrInvalidToken
	}

	employeeID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return Principal{}, ErrInvalidToken
	}
	principal := Principal{
		EmployeeID: employeeID,
		NIP:        claims.NIP,
		Role:       claims.Role,
		OPDCode:    claims.OPDCode,
	}
	if !validPrincipal(principal) {
		return Principal{}, ErrInvalidToken
	}
	return principal, nil
}

func validPrincipal(principal Principal) bool {
	return principal.EmployeeID > 0 &&
		principal.NIP != "" &&
		(principal.Role == model.RoleAdminKepegawaian || principal.Role == model.RolePegawai) &&
		principal.OPDCode > 0
}
