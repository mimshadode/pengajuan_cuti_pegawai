package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"pengajuan-cuti/backend/internal/model"
)

type fakeReferenceReader struct {
	opds       []model.OPD
	leaveTypes []model.LeaveType
	err        error
}

func (f fakeReferenceReader) ListOPD(context.Context) ([]model.OPD, error) {
	return f.opds, f.err
}

func (f fakeReferenceReader) ListLeaveTypes(context.Context) ([]model.LeaveType, error) {
	return f.leaveTypes, f.err
}

func TestReferenceEndpointsReturnData(t *testing.T) {
	quota := 12
	handler := NewReferenceHandler(fakeReferenceReader{
		opds: []model.OPD{{Code: 145, Name: "OPD Test"}},
		leaveTypes: []model.LeaveType{
			{Code: "CT", Name: "Cuti Tahunan", AnnualQuota: &quota, DeductsQuota: true, DayCount: model.DayCountKerja},
		},
	})

	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{name: "OPD", handler: handler.ListOPD},
		{name: "leave types", handler: handler.ListLeaveTypes},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			tt.handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
			var body struct {
				Success bool            `json:"success"`
				Data    json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if !body.Success || string(body.Data) == "null" {
				t.Fatalf("unexpected response: %s", recorder.Body.String())
			}
		})
	}
}

func TestReferenceEndpointsReturnInternalErrorOnRepositoryFailure(t *testing.T) {
	handler := NewReferenceHandler(fakeReferenceReader{err: errors.New("database failure")})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)

	handler.ListOPD(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}
