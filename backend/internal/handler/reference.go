package handler

import (
	"context"
	"log"
	"net/http"

	"pengajuan-cuti/backend/internal/model"
)

type ReferenceReader interface {
	ListOPD(ctx context.Context) ([]model.OPD, error)
	ListLeaveTypes(ctx context.Context) ([]model.LeaveType, error)
}

type ReferenceHandler struct {
	references ReferenceReader
}

func NewReferenceHandler(references ReferenceReader) *ReferenceHandler {
	return &ReferenceHandler{references: references}
}

func (h *ReferenceHandler) ListOPD(w http.ResponseWriter, r *http.Request) {
	opds, err := h.references.ListOPD(r.Context())
	if err != nil {
		log.Printf("list OPDs: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	writeResponse(w, http.StatusOK, "OK", opds, nil)
}

func (h *ReferenceHandler) ListLeaveTypes(w http.ResponseWriter, r *http.Request) {
	leaveTypes, err := h.references.ListLeaveTypes(r.Context())
	if err != nil {
		log.Printf("list leave types: %v", err)
		writeResponse(w, http.StatusInternalServerError, "Terjadi kesalahan pada server", nil, nil)
		return
	}
	writeResponse(w, http.StatusOK, "OK", leaveTypes, nil)
}
