package handler

import (
	"testing"

	"pengajuan-cuti/backend/internal/dto"
	"pengajuan-cuti/backend/internal/model"
)

func TestValidateEmployeeRequest(t *testing.T) {
	tests := []struct {
		name        string
		request     dto.EmployeeRequest
		wantInvalid bool
	}{
		{
			name: "valid employee",
			request: dto.EmployeeRequest{
				NIP:           "199401302019021001",
				Name:          "JOKO ANWAR",
				Role:          model.RolePegawai,
				CTUsedInitial: 0,
			},
		},
		{
			name: "invalid NIP and role",
			request: dto.EmployeeRequest{
				NIP:           "123",
				Name:          "Pegawai",
				Role:          model.Role(3),
				CTUsedInitial: 0,
			},
			wantInvalid: true,
		},
		{
			name: "invalid name and CT usage",
			request: dto.EmployeeRequest{
				NIP:           "199401302019021001",
				Name:          "  ",
				Role:          model.RolePegawai,
				CTUsedInitial: 13,
			},
			wantInvalid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateEmployeeRequest(tt.request)
			if (len(got) > 0) != tt.wantInvalid {
				t.Fatalf("validation errors = %v, want invalid=%v", got, tt.wantInvalid)
			}
		})
	}
}
